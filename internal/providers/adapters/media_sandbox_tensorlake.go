package adapters

import (
	"bytes"
	"context"
	"encoding/json"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/NeoLabs-Systems/neorouter/internal/providers"
)

// tensorlakeSandboxEngine speaks Tensorlake's REST API and the API each
// sandbox serves at its own address, both with the same key.
type tensorlakeSandboxEngine struct{}

// tensorlakeHome is writable for the user commands run as, unlike the root
// directory they would start in.
const tensorlakeHome = "/home/tl-user"

type tensorlakeSandbox struct {
	SandboxID string `json:"sandbox_id"`
	Status    string `json:"status"`
	Ingress   string `json:"ingress_endpoint"`
	Error     string `json:"termination_reason"`
}

func (tensorlakeSandboxEngine) validate(ctx context.Context, a *SandboxAdapter) error {
	return a.send(ctx, http.MethodPost, "/platform/v1/keys/introspect", nil, nil, 20*time.Second)
}

func (tensorlakeSandboxEngine) read(ctx context.Context, a *SandboxAdapter, id string) (box tensorlakeSandbox, err error) {
	err = a.send(ctx, http.MethodGet, "/sandboxes/"+url.PathEscape(id), nil, &box, 20*time.Second)
	return box, err
}

func (e tensorlakeSandboxEngine) create(ctx context.Context, a *SandboxAdapter, req providers.SandboxCreateRequest) (*providers.SandboxInstance, error) {
	if err := sandboxRefuse(a, req, false, true); err != nil {
		return nil, err
	}
	payload := map[string]any{
		"name":      sandboxName(),
		"resources": map[string]any{"cpus": req.VCPUs, "memory_mb": req.MemoryMiB},
	}
	if req.Image != "" {
		payload["image"] = req.Image
	}
	var box tensorlakeSandbox
	if err := a.send(ctx, http.MethodPost, "/sandboxes", payload, &box, 2*time.Minute); err != nil {
		return nil, err
	}
	id := box.SandboxID
	if id == "" {
		return nil, sandboxBadAnswer(a, "sandbox")
	}
	err := sandboxWait(ctx, 2*time.Minute, func(ctx context.Context) (done bool, err error) {
		if box.Status == "pending" {
			box, err = e.read(ctx, a, id)
		}
		if box.Status == "terminated" {
			return false, providers.NewError(providers.KindServer, firstNonEmptyStr(box.Error, a.def.Label+" could not start the sandbox."), providers.ErrorOptions{})
		}
		return box.Status != "pending", err
	})
	if err != nil {
		sandboxDiscard(ctx, a, e, id)
		return nil, err
	}
	return &providers.SandboxInstance{UpstreamID: id, Status: "running", VCPUs: req.VCPUs, MemoryMiB: req.MemoryMiB, Image: req.Image}, nil
}

func (e tensorlakeSandboxEngine) get(ctx context.Context, a *SandboxAdapter, upstreamID string) (*providers.SandboxStatus, error) {
	box, err := e.read(ctx, a, upstreamID)
	if err != nil {
		return nil, err
	}
	return &providers.SandboxStatus{Status: normalizeSandboxStatus(box.Status)}, nil
}

func (e tensorlakeSandboxEngine) at(ctx context.Context, a *SandboxAdapter, id, suffix string) (string, error) {
	box, err := e.read(ctx, a, id)
	if err != nil {
		return "", err
	}
	if box.Ingress == "" {
		return "", sandboxBadAnswer(a, "sandbox")
	}
	return strings.TrimRight(box.Ingress, "/") + suffix, nil
}

func (e tensorlakeSandboxEngine) exec(ctx context.Context, a *SandboxAdapter, upstreamID string, req providers.SandboxExecRequest) (*providers.SandboxExecResult, error) {
	endpoint, err := e.at(ctx, a, upstreamID, "/api/v1/processes/run")
	if err != nil {
		return nil, err
	}
	command, err := sandboxShellCommand(firstNonEmptyStr(req.Cwd, tensorlakeHome), providers.SandboxExecRequest{Command: req.Command})
	if err != nil {
		return nil, err
	}
	body := map[string]any{"command": "/bin/sh", "args": []string{"-c", command}, "timeout": int(math.Ceil(req.Timeout.Seconds()))}
	if len(req.Env) > 0 {
		body["env"] = req.Env
	}
	stream, err := a.open(ctx, endpoint, providers.Request{
		Method: http.MethodPost, JSON: body, Streaming: true, Headers: http.Header{"Accept": {"text/event-stream"}},
	}, 0)
	if err != nil {
		return nil, err
	}
	defer stream.Close()
	var output sandboxOutput
	code := 0
	err = sandboxEvents(stream, func(raw []byte) (bool, error) {
		var event struct {
			Line     *string         `json:"line"`
			Stream   string          `json:"stream"`
			ExitCode *int            `json:"exit_code"`
			Signal   json.RawMessage `json:"signal"`
		}
		if err := json.Unmarshal(raw, &event); err != nil {
			return false, sandboxBadAnswer(a, "command")
		}
		switch {
		case event.Line != nil:
			output.add(event.Stream == "stderr", []byte(*event.Line+"\n"))
		case event.ExitCode != nil:
			code = *event.ExitCode
			return true, nil
		case len(event.Signal) > 0 && string(event.Signal) != "null":
			code = -1
			return true, nil
		}
		return false, nil
	})
	if err != nil {
		return nil, err
	}
	return output.result(code), nil
}

func (e tensorlakeSandboxEngine) files(ctx context.Context, a *SandboxAdapter, id, file string) (string, error) {
	return e.at(ctx, a, id, "/api/v1/files?path="+url.QueryEscape(sandboxAbsolute(tensorlakeHome, file)))
}

func (e tensorlakeSandboxEngine) readFile(ctx context.Context, a *SandboxAdapter, upstreamID, file string) ([]byte, error) {
	endpoint, err := e.files(ctx, a, upstreamID, file)
	if err != nil {
		return nil, err
	}
	return sandboxFile(a.open(ctx, endpoint, providers.Request{Method: http.MethodGet}, time.Minute))
}

func (e tensorlakeSandboxEngine) writeFile(ctx context.Context, a *SandboxAdapter, upstreamID, file string, data []byte) error {
	endpoint, err := e.files(ctx, a, upstreamID, file)
	if err != nil {
		return err
	}
	return sandboxDone(a.open(ctx, endpoint, providers.Request{
		Method: http.MethodPut, Body: bytes.NewReader(data), ContentType: "application/octet-stream",
	}, time.Minute))
}

func (tensorlakeSandboxEngine) delete(ctx context.Context, a *SandboxAdapter, upstreamID string) error {
	return sandboxRemove(ctx, a, "/sandboxes/"+url.PathEscape(upstreamID))
}

// usage reads the usage included in the plan for the current period.
func (tensorlakeSandboxEngine) usage(ctx context.Context, a *SandboxAdapter) (*providers.SandboxLiveUsage, error) {
	var key struct {
		OrganizationID string `json:"organizationId"`
	}
	if err := a.send(ctx, http.MethodPost, "/platform/v1/keys/introspect", nil, &key, 15*time.Second); err != nil || key.OrganizationID == "" {
		return nil, err
	}
	var usage struct {
		Included *struct {
			Currency string    `json:"currency"`
			Limit    string    `json:"includedAmountMinor"`
			Used     string    `json:"periodUsedAmountMinor"`
			End      time.Time `json:"periodEnd"`
		} `json:"includedUsage"`
	}
	err := a.send(ctx, http.MethodGet, "/platform/v1/organizations/"+url.PathEscape(key.OrganizationID)+"/sandbox-usage/breakdown?granularity=day", nil, &usage, 15*time.Second)
	if err != nil || usage.Included == nil || !strings.EqualFold(usage.Included.Currency, "usd") {
		return nil, err
	}
	limit, limitErr := strconv.ParseFloat(usage.Included.Limit, 64)
	used, usedErr := strconv.ParseFloat(usage.Included.Used, 64)
	if limitErr != nil || usedErr != nil {
		return nil, sandboxBadAnswer(a, "usage")
	}
	limit, used = limit/100, used/100
	live := &providers.SandboxLiveUsage{LimitUSD: &limit, UsedUSD: &used}
	if !usage.Included.End.IsZero() {
		reset := usage.Included.End.UnixMilli()
		live.ResetsAt = &reset
	}
	return live, nil
}
