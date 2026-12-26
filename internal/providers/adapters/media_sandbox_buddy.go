package adapters

import (
	"context"
	"fmt"
	"math"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/NeoLabs-Systems/neorouter/internal/providers"
)

// buddySandboxEngine speaks Buddy's sandbox API. It needs an access token, a
// workspace and a project.
type buddySandboxEngine struct{}

// buddyLifetime stops a sandbox NeoRouter failed to stop, in seconds.
const buddyLifetime = 9 * 3600

func (buddySandboxEngine) base(a *SandboxAdapter) (string, error) {
	workspace, err := sandboxNeedField(a, "workspace")
	if err != nil {
		return "", err
	}
	return "/workspaces/" + url.PathEscape(workspace) + "/sandboxes", nil
}

func (e buddySandboxEngine) project(a *SandboxAdapter) (string, error) {
	base, err := e.base(a)
	if err != nil {
		return "", err
	}
	project, err := sandboxNeedField(a, "project")
	return base + "?project_name=" + url.QueryEscape(project), err
}

func (e buddySandboxEngine) validate(ctx context.Context, a *SandboxAdapter) error {
	endpoint, err := e.project(a)
	if err != nil {
		return err
	}
	return a.send(ctx, http.MethodGet, endpoint, nil, nil, 20*time.Second)
}

type buddySandbox struct {
	ID          string `json:"id"`
	Status      string `json:"status"`
	SetupStatus string `json:"setup_status"`
}

func (e buddySandboxEngine) at(a *SandboxAdapter, id, suffix string) (string, error) {
	base, err := e.base(a)
	return base + "/" + url.PathEscape(id) + suffix, err
}

func (e buddySandboxEngine) read(ctx context.Context, a *SandboxAdapter, id string) (box buddySandbox, err error) {
	endpoint, err := e.at(a, id, "")
	if err != nil {
		return box, err
	}
	err = a.send(ctx, http.MethodGet, endpoint, nil, &box, 20*time.Second)
	return box, err
}

// buddySizes are the sizes Buddy offers, as vCPUs; each has 2 GB per vCPU.
var buddySizes = []int{1, 2, 4, 8, 12}

func (e buddySandboxEngine) create(ctx context.Context, a *SandboxAdapter, req providers.SandboxCreateRequest) (*providers.SandboxInstance, error) {
	if err := sandboxRefuse(a, req, true, false); err != nil {
		return nil, err
	}
	endpoint, err := e.project(a)
	if err != nil {
		return nil, err
	}
	vcpus := buddySizes[len(buddySizes)-1]
	for _, size := range buddySizes {
		if req.VCPUs <= float64(size) && req.MemoryMiB <= size*2048 {
			vcpus = size
			break
		}
	}
	variables := make([]map[string]any, 0, len(req.Env))
	for key, value := range req.Env {
		variables = append(variables, map[string]any{"key": key, "value": value, "encrypted": true})
	}
	var box buddySandbox
	err = a.send(ctx, http.MethodPost, endpoint, map[string]any{
		"name": sandboxName(), "os": "ubuntu:24.04", "resources": fmt.Sprintf("%dx%d", vcpus, vcpus*2),
		"timeout": buddyLifetime, "variables": variables,
	}, &box, time.Minute)
	if err != nil {
		return nil, err
	}
	id := box.ID
	if id == "" {
		return nil, sandboxBadAnswer(a, "sandbox")
	}
	err = sandboxWait(ctx, 2*time.Minute, func(ctx context.Context) (done bool, err error) {
		if box.Status == "FAILED" || box.SetupStatus == "FAILED" {
			return false, providers.NewError(providers.KindServer, a.def.Label+" could not start the sandbox.", providers.ErrorOptions{})
		}
		if box.Status == "RUNNING" && box.SetupStatus != "INPROGRESS" {
			return true, nil
		}
		box, err = e.read(ctx, a, id)
		return false, err
	})
	if err != nil {
		sandboxDiscard(ctx, a, e, id)
		return nil, err
	}
	return &providers.SandboxInstance{UpstreamID: id, Status: "running", VCPUs: float64(vcpus), MemoryMiB: vcpus * 2048}, nil
}

func (e buddySandboxEngine) get(ctx context.Context, a *SandboxAdapter, upstreamID string) (*providers.SandboxStatus, error) {
	box, err := e.read(ctx, a, upstreamID)
	if err != nil {
		return nil, err
	}
	return &providers.SandboxStatus{Status: normalizeSandboxStatus(box.Status)}, nil
}

func (e buddySandboxEngine) exec(ctx context.Context, a *SandboxAdapter, upstreamID string, req providers.SandboxExecRequest) (*providers.SandboxExecResult, error) {
	command, err := sandboxShellCommand(req.Cwd, req)
	if err != nil {
		return nil, err
	}
	endpoint, err := e.at(a, upstreamID, "/exec")
	if err != nil {
		return nil, err
	}
	// The call itself has no timeout field, so the shell enforces it.
	command = fmt.Sprintf("timeout %d bash -c %s", int(math.Ceil(req.Timeout.Seconds())), sandboxQuote(command))
	var answer struct {
		ExitCode int    `json:"exit_code"`
		Stdout   string `json:"stdout"`
		Stderr   string `json:"stderr"`
	}
	if err := a.send(ctx, http.MethodPost, endpoint, map[string]any{"command": command, "runtime": "BASH"}, &answer, req.Timeout+5*time.Second); err != nil {
		return nil, err
	}
	return &providers.SandboxExecResult{ExitCode: answer.ExitCode, Stdout: answer.Stdout, Stderr: answer.Stderr, TimedOut: answer.ExitCode == 124}, nil
}

func buddyFile(file string) string {
	parts := strings.Split(strings.TrimLeft(file, "/"), "/")
	for i := range parts {
		parts[i] = url.PathEscape(parts[i])
	}
	return strings.Join(parts, "/")
}

func (e buddySandboxEngine) readFile(ctx context.Context, a *SandboxAdapter, upstreamID, file string) ([]byte, error) {
	endpoint, err := e.at(a, upstreamID, "/download/"+buddyFile(file))
	if err != nil {
		return nil, err
	}
	return sandboxFile(a.open(ctx, endpoint, providers.Request{Method: http.MethodGet}, time.Minute))
}

func (e buddySandboxEngine) writeFile(ctx context.Context, a *SandboxAdapter, upstreamID, file string, data []byte) error {
	endpoint, err := e.at(a, upstreamID, "/content/upload/"+buddyFile(file))
	if err != nil {
		return err
	}
	upload, err := sandboxForm(http.MethodPost, file, data)
	if err != nil {
		return err
	}
	return sandboxDone(a.open(ctx, endpoint, upload, time.Minute))
}

func (e buddySandboxEngine) delete(ctx context.Context, a *SandboxAdapter, upstreamID string) error {
	endpoint, err := e.at(a, upstreamID, "")
	if err != nil {
		return err
	}
	return sandboxRemove(ctx, a, endpoint)
}
