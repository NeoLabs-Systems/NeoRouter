package adapters

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/NeoLabs-Systems/neorouter/internal/providers"
)

// freestyleSandboxEngine speaks Freestyle's v5 REST API (https://api.freestyle.sh)
// over plain HTTP with Bearer authentication.
type freestyleSandboxEngine struct{}

func (freestyleSandboxEngine) validate(ctx context.Context, a *SandboxAdapter) error {
	_, err := a.doGet(ctx, "/v5/vms?limit=1", providers.Call{Timeout: 20 * time.Second})
	return err
}

func (freestyleSandboxEngine) create(ctx context.Context, a *SandboxAdapter, req providers.SandboxCreateRequest) (*providers.SandboxInstance, error) {
	payload := map[string]any{}
	if req.VCPUs > 0 {
		payload["vcpus"] = req.VCPUs
	}
	if req.MemoryMiB > 0 {
		payload["memoryMib"] = req.MemoryMiB
	}
	if req.Image != "" {
		payload["image"] = req.Image
	}
	if len(req.Env) > 0 {
		payload["env"] = req.Env
	}
	resp, err := a.doPost(ctx, "/v5/vms", payload, providers.Call{Timeout: 45 * time.Second})
	if err != nil {
		return nil, err
	}
	var parsed struct {
		ID        string  `json:"id"`
		VMID      string  `json:"vmId"`
		Status    string  `json:"status"`
		State     string  `json:"state"`
		VCPUs     float64 `json:"vcpus"`
		MemoryMiB int     `json:"memoryMib"`
		Image     string  `json:"image"`
	}
	if err := sandboxDecodeJSON(resp.Data, &parsed); err != nil {
		return nil, providers.NewError(providers.KindInvalidOutput, "Freestyle returned an unexpected VM response.", providers.ErrorOptions{})
	}
	id := parsed.VMID
	if id == "" {
		id = parsed.ID
	}
	if id == "" {
		return nil, providers.NewError(providers.KindInvalidOutput, "Freestyle returned no VM id.", providers.ErrorOptions{})
	}
	status := firstNonEmptyStr(parsed.Status, parsed.State, "running")
	return &providers.SandboxInstance{
		UpstreamID: id,
		Status:     normalizeSandboxStatus(status),
		VCPUs:      parsed.VCPUs,
		MemoryMiB:  parsed.MemoryMiB,
		Image:      parsed.Image,
		Headers:    resp.Headers,
	}, nil
}

func (freestyleSandboxEngine) get(ctx context.Context, a *SandboxAdapter, upstreamID string) (*providers.SandboxStatus, error) {
	resp, err := a.doGet(ctx, "/v5/vms/"+url.PathEscape(upstreamID), providers.Call{Timeout: 20 * time.Second})
	if err != nil {
		return nil, err
	}
	var parsed struct {
		Status string `json:"status"`
		State  string `json:"state"`
		Error  string `json:"error"`
	}
	if err := sandboxDecodeJSON(resp.Data, &parsed); err != nil {
		return nil, providers.NewError(providers.KindInvalidOutput, "Freestyle returned an unexpected VM status.", providers.ErrorOptions{})
	}
	var errPtr *string
	if parsed.Error != "" {
		errPtr = &parsed.Error
	}
	return &providers.SandboxStatus{
		Status: normalizeSandboxStatus(firstNonEmptyStr(parsed.Status, parsed.State, "running")),
		Err:    errPtr,
	}, nil
}

func (freestyleSandboxEngine) exec(ctx context.Context, a *SandboxAdapter, upstreamID string, req providers.SandboxExecRequest) (*providers.SandboxExecResult, error) {
	started := time.Now()
	body := map[string]any{
		"command": req.Command,
	}
	if req.Cwd != "" {
		body["cwd"] = req.Cwd
	}
	if len(req.Env) > 0 {
		body["env"] = req.Env
	}
	if req.Timeout > 0 {
		body["timeoutMs"] = req.Timeout.Milliseconds()
	}

	call := sandboxCallTimeout(req.Timeout+5*time.Second, 35*time.Second)
	rawResp, err := a.doRaw(ctx, "/v5/vms/"+url.PathEscape(upstreamID)+"/exec-await", providers.Request{
		Method: http.MethodPost,
		JSON:   body,
	}, call)
	if err != nil {
		return nil, err
	}
	rawBody, err := io.ReadAll(io.LimitReader(rawResp.Body, 4<<20))
	rawResp.Body.Close()
	if err != nil {
		return nil, err
	}

	// Freestyle detaches long-running commands with 202 Accepted and a poll path/id.
	if rawResp.StatusCode == http.StatusAccepted {
		return pollFreestyleExec(ctx, a, upstreamID, rawBody, started)
	}
	return parseFreestyleExec(rawBody, started)
}

func pollFreestyleExec(ctx context.Context, a *SandboxAdapter, upstreamID string, initial []byte, started time.Time) (*providers.SandboxExecResult, error) {
	var pending struct {
		ID      string `json:"id"`
		ExecID  string `json:"execId"`
		PollURL string `json:"pollUrl"`
	}
	_ = json.Unmarshal(initial, &pending)
	pollPath := pending.PollURL
	if pollPath == "" {
		execID := firstNonEmptyStr(pending.ExecID, pending.ID)
		if execID == "" {
			return nil, providers.NewError(providers.KindInvalidOutput, "Freestyle accepted exec without a poll id.", providers.ErrorOptions{})
		}
		pollPath = "/v5/vms/" + url.PathEscape(upstreamID) + "/exec/" + url.PathEscape(execID)
	}

	ticker := time.NewTicker(300 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return &providers.SandboxExecResult{
				ExitCode:   -1,
				DurationMS: time.Since(started).Milliseconds(),
				TimedOut:   true,
			}, nil
		case <-ticker.C:
			rawResp, err := a.doRaw(ctx, pollPath, providers.Request{Method: http.MethodGet}, providers.Call{Timeout: 15 * time.Second})
			if err != nil {
				return nil, err
			}
			body, readErr := io.ReadAll(io.LimitReader(rawResp.Body, 4<<20))
			rawResp.Body.Close()
			if readErr != nil {
				return nil, readErr
			}
			if rawResp.StatusCode == http.StatusAccepted {
				continue
			}
			var state struct {
				Status string `json:"status"`
			}
			_ = json.Unmarshal(body, &state)
			if strings.EqualFold(state.Status, "running") || strings.EqualFold(state.Status, "pending") {
				continue
			}
			return parseFreestyleExec(body, started)
		}
	}
}

func parseFreestyleExec(raw []byte, started time.Time) (*providers.SandboxExecResult, error) {
	var parsed struct {
		ExitCode   int    `json:"exitCode"`
		StatusCode *int   `json:"statusCode"`
		Stdout     string `json:"stdout"`
		Stderr     string `json:"stderr"`
		TimedOut   bool   `json:"timedOut"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return nil, providers.NewError(providers.KindInvalidOutput, "Freestyle returned an unexpected exec response.", providers.ErrorOptions{})
	}
	code := parsed.ExitCode
	if code == 0 && parsed.StatusCode != nil {
		code = *parsed.StatusCode
	}
	return &providers.SandboxExecResult{
		ExitCode:   code,
		Stdout:     parsed.Stdout,
		Stderr:     parsed.Stderr,
		DurationMS: time.Since(started).Milliseconds(),
		TimedOut:   parsed.TimedOut,
	}, nil
}

func (freestyleSandboxEngine) readFile(ctx context.Context, a *SandboxAdapter, upstreamID, path string) ([]byte, error) {
	endpoint := "/v5/vms/" + url.PathEscape(upstreamID) + "/files?path=" + url.QueryEscape(path)
	rawResp, err := a.doRaw(ctx, endpoint, providers.Request{Method: http.MethodGet}, providers.Call{Timeout: 30 * time.Second})
	if err != nil {
		return nil, err
	}
	defer rawResp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(rawResp.Body, 11<<20))
	if err != nil {
		return nil, err
	}
	if strings.Contains(strings.ToLower(rawResp.Header.Get("Content-Type")), "application/json") {
		var wrapped struct {
			Content  string `json:"content"`
			Encoding string `json:"encoding"`
		}
		if json.Unmarshal(data, &wrapped) == nil {
			if strings.EqualFold(wrapped.Encoding, "base64") {
				return base64.StdEncoding.DecodeString(wrapped.Content)
			}
			return []byte(wrapped.Content), nil
		}
	}
	return data, nil
}

func (freestyleSandboxEngine) writeFile(ctx context.Context, a *SandboxAdapter, upstreamID, path string, data []byte) error {
	endpoint := "/v5/vms/" + url.PathEscape(upstreamID) + "/files?path=" + url.QueryEscape(path)
	payload := map[string]any{
		"path":     path,
		"content":  base64.StdEncoding.EncodeToString(data),
		"encoding": "base64",
	}
	_, err := a.do(ctx, endpoint, providers.Request{
		Method: http.MethodPut,
		JSON:   payload,
	}, providers.Call{Timeout: 30 * time.Second})
	return err
}

func (freestyleSandboxEngine) delete(ctx context.Context, a *SandboxAdapter, upstreamID string) error {
	_, err := a.do(ctx, "/v5/vms/"+url.PathEscape(upstreamID), providers.Request{
		Method: http.MethodDelete,
	}, providers.Call{Timeout: 20 * time.Second})
	if err != nil {
		if pe := providers.AsProviderError(err); pe != nil && pe.Kind == providers.KindNotFound {
			return nil
		}
		return err
	}
	return nil
}

func firstNonEmptyStr(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}

func normalizeSandboxStatus(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "started", "running", "ready", "active":
		return "running"
	case "creating", "starting", "provisioning", "pending":
		return "starting"
	case "stopping":
		return "stopping"
	case "stopped", "archived", "destroyed", "deleted":
		return "stopped"
	case "failed", "error":
		return "failed"
	default:
		return "running"
	}
}
