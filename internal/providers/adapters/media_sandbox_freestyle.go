package adapters

import (
	"bytes"
	"context"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/NeoLabs-Systems/neorouter/internal/providers"
)

// freestyleSandboxEngine speaks Freestyle's v5 REST API
// (https://api.freestyle.sh/openapi.json).
type freestyleSandboxEngine struct{}

// freestyleHome is where the default user's commands and files live.
const freestyleHome = "/home/ubuntu"

func freestylePath(id, suffix string) string { return "/v5/vms/" + url.PathEscape(id) + suffix }

func (freestyleSandboxEngine) validate(ctx context.Context, a *SandboxAdapter) error {
	return a.send(ctx, http.MethodGet, "/v5/vms?limit=1", nil, nil, 20*time.Second)
}

type freestyleVM struct {
	ID        string `json:"id"`
	State     string `json:"state"`
	Resources struct {
		CPU    float64 `json:"cpu"`
		Memory int     `json:"memory"`
	} `json:"resources"`
}

func (e freestyleSandboxEngine) create(ctx context.Context, a *SandboxAdapter, req providers.SandboxCreateRequest) (*providers.SandboxInstance, error) {
	if err := sandboxRefuse(a, req, true, true); err != nil {
		return nil, err
	}
	var vm freestyleVM
	err := a.send(ctx, http.MethodPost, "/v5/vms", map[string]any{
		"displayName": sandboxName(),
		// A VM reaches nothing it is not allowed to: this opens the internet
		// for it and nothing towards it.
		"firewall": map[string]any{"rules": []any{map[string]any{
			"action": "allow", "source": map[string]any{}, "destination": map[string]any{"public": true},
		}}},
	}, &vm, time.Minute)
	if err != nil {
		return nil, err
	}
	if vm.ID == "" {
		return nil, sandboxBadAnswer(a, "VM")
	}
	err = sandboxWait(ctx, time.Minute, func(ctx context.Context) (bool, error) {
		if vm.State == "starting" {
			return false, a.send(ctx, http.MethodGet, freestylePath(vm.ID, ""), nil, &vm, 20*time.Second)
		}
		return true, nil
	})
	if err != nil {
		sandboxDiscard(ctx, a, e, vm.ID)
		return nil, err
	}
	return &providers.SandboxInstance{UpstreamID: vm.ID, Status: "running", VCPUs: vm.Resources.CPU, MemoryMiB: vm.Resources.Memory}, nil
}

func (freestyleSandboxEngine) get(ctx context.Context, a *SandboxAdapter, upstreamID string) (*providers.SandboxStatus, error) {
	var vm freestyleVM
	if err := a.send(ctx, http.MethodGet, freestylePath(upstreamID, ""), nil, &vm, 20*time.Second); err != nil {
		return nil, err
	}
	return &providers.SandboxStatus{Status: normalizeSandboxStatus(vm.State)}, nil
}

func (freestyleSandboxEngine) exec(ctx context.Context, a *SandboxAdapter, upstreamID string, req providers.SandboxExecRequest) (*providers.SandboxExecResult, error) {
	command, err := sandboxShellCommand(firstNonEmptyStr(req.Cwd, freestyleHome), providers.SandboxExecRequest{Command: req.Command})
	if err != nil {
		return nil, err
	}
	var answer struct {
		RequestID  string `json:"requestId"`
		Status     string `json:"status"`
		StatusCode *int   `json:"statusCode"`
		Stdout     string `json:"stdout"`
		Stderr     string `json:"stderr"`
	}
	body := map[string]any{"command": command, "timeoutMs": req.Timeout.Milliseconds()}
	if len(req.Env) > 0 {
		body["env"] = req.Env
	}
	if err := a.send(ctx, http.MethodPost, freestylePath(upstreamID, "/exec-await"), body, &answer, req.Timeout+5*time.Second); err != nil {
		return nil, err
	}
	if answer.RequestID != "" && answer.StatusCode == nil {
		// The command outlived the call and goes on in the background.
		id := answer.RequestID
		err := sandboxWait(ctx, req.Timeout, func(ctx context.Context) (bool, error) {
			answer.Status = ""
			err := a.send(ctx, http.MethodGet, "/v5/background-requests/"+url.PathEscape(id), nil, &answer, 20*time.Second)
			return answer.Status != "pending", err
		})
		if err != nil {
			return nil, err
		}
	}
	if answer.StatusCode == nil {
		return &providers.SandboxExecResult{ExitCode: -1, Stdout: answer.Stdout, Stderr: answer.Stderr, TimedOut: true}, nil
	}
	return &providers.SandboxExecResult{ExitCode: *answer.StatusCode, Stdout: answer.Stdout, Stderr: answer.Stderr}, nil
}

func (freestyleSandboxEngine) readFile(ctx context.Context, a *SandboxAdapter, upstreamID, file string) ([]byte, error) {
	endpoint := freestylePath(upstreamID, "/fs/read?path="+url.QueryEscape(sandboxAbsolute(freestyleHome, file)))
	return sandboxFile(a.open(ctx, endpoint, providers.Request{Method: http.MethodGet}, time.Minute))
}

func (freestyleSandboxEngine) writeFile(ctx context.Context, a *SandboxAdapter, upstreamID, file string, data []byte) error {
	// mode is decimal: 420 is 0644. The default would hide the file from the
	// user commands run as.
	endpoint := freestylePath(upstreamID, "/fs/write?mode=420&path="+url.QueryEscape(sandboxAbsolute(freestyleHome, file)))
	return sandboxDone(a.open(ctx, endpoint, providers.Request{
		Method: http.MethodPut, Body: bytes.NewReader(data), ContentType: "application/octet-stream",
	}, time.Minute))
}

func (freestyleSandboxEngine) delete(ctx context.Context, a *SandboxAdapter, upstreamID string) error {
	return sandboxRemove(ctx, a, freestylePath(upstreamID, ""))
}

func firstNonEmptyStr(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}

// normalizeSandboxStatus maps a provider's state. A paused or idle sandbox
// wakes up on its next command, so it still counts as running.
func normalizeSandboxStatus(raw string) string {
	raw = strings.ToLower(strings.TrimSpace(raw))
	switch strings.TrimPrefix(raw, "sandbox_state_") {
	case "creating", "starting", "provisioning", "pending", "building", "uploading", "deploying",
		"queued", "init", "provisioned", "cloning", "scheduled":
		return "starting"
	case "stopping", "destroying", "deleting", "deactivating":
		return "stopping"
	case "stopped", "archived", "destroyed", "deleted", "terminated", "deactivated", "aborted", "cancelled", "ended", "shut_down", "expired":
		return "stopped"
	case "failed", "error", "build_failed":
		return "failed"
	default:
		return "running"
	}
}
