package adapters

import (
	"context"
	"encoding/base64"
	"net/http"
	"net/url"
	"time"

	"github.com/NeoLabs-Systems/neorouter/internal/providers"
)

// runloopSandboxEngine speaks Runloop's Devboxes REST API
// (https://api.runloop.ai/v1) over plain HTTP with Bearer authentication.
type runloopSandboxEngine struct{}

func (runloopSandboxEngine) validate(ctx context.Context, a *SandboxAdapter) error {
	_, err := a.doGet(ctx, "/devboxes?limit=1", providers.Call{Timeout: 20 * time.Second})
	return err
}

func (runloopSandboxEngine) create(ctx context.Context, a *SandboxAdapter, req providers.SandboxCreateRequest) (*providers.SandboxInstance, error) {
	payload := map[string]any{}
	if req.Image != "" {
		payload["blueprint_name"] = req.Image
	}
	if len(req.Env) > 0 {
		payload["environment_variables"] = req.Env
	}
	if req.IdleTimeoutSec > 0 {
		payload["launch_parameters"] = map[string]any{
			"keep_alive_time_seconds": req.IdleTimeoutSec,
		}
	}
	resp, err := a.doPost(ctx, "/devboxes", payload, providers.Call{Timeout: 45 * time.Second})
	if err != nil {
		return nil, err
	}
	var parsed struct {
		ID     string `json:"id"`
		Status string `json:"status"`
	}
	if err := sandboxDecodeJSON(resp.Data, &parsed); err != nil {
		return nil, providers.NewError(providers.KindInvalidOutput, "Runloop returned an unexpected devbox response.", providers.ErrorOptions{})
	}
	if parsed.ID == "" {
		return nil, providers.NewError(providers.KindInvalidOutput, "Runloop returned no devbox id.", providers.ErrorOptions{})
	}
	return &providers.SandboxInstance{
		UpstreamID: parsed.ID,
		Status:     normalizeSandboxStatus(firstNonEmptyStr(parsed.Status, "running")),
		VCPUs:      req.VCPUs,
		MemoryMiB:  req.MemoryMiB,
		Image:      req.Image,
		Headers:    resp.Headers,
	}, nil
}

func (runloopSandboxEngine) get(ctx context.Context, a *SandboxAdapter, upstreamID string) (*providers.SandboxStatus, error) {
	resp, err := a.doGet(ctx, "/devboxes/"+url.PathEscape(upstreamID), providers.Call{Timeout: 20 * time.Second})
	if err != nil {
		return nil, err
	}
	var parsed struct {
		Status        string `json:"status"`
		FailureReason string `json:"failure_reason"`
	}
	if err := sandboxDecodeJSON(resp.Data, &parsed); err != nil {
		return nil, providers.NewError(providers.KindInvalidOutput, "Runloop returned an unexpected devbox status.", providers.ErrorOptions{})
	}
	var errPtr *string
	if parsed.FailureReason != "" {
		errPtr = &parsed.FailureReason
	}
	return &providers.SandboxStatus{
		Status: normalizeSandboxStatus(firstNonEmptyStr(parsed.Status, "running")),
		Err:    errPtr,
	}, nil
}

func (runloopSandboxEngine) exec(ctx context.Context, a *SandboxAdapter, upstreamID string, req providers.SandboxExecRequest) (*providers.SandboxExecResult, error) {
	started := time.Now()
	body := map[string]any{
		"command": req.Command,
	}
	resp, err := a.doPost(ctx, "/devboxes/"+url.PathEscape(upstreamID)+"/execute_sync", body, sandboxCallTimeout(req.Timeout+5*time.Second, 35*time.Second))
	if err != nil {
		return nil, err
	}
	var parsed struct {
		ExitStatus int    `json:"exit_status"`
		Stdout     string `json:"stdout"`
		Stderr     string `json:"stderr"`
	}
	if err := sandboxDecodeJSON(resp.Data, &parsed); err != nil {
		return nil, providers.NewError(providers.KindInvalidOutput, "Runloop returned an unexpected exec response.", providers.ErrorOptions{})
	}
	return &providers.SandboxExecResult{
		ExitCode:   parsed.ExitStatus,
		Stdout:     parsed.Stdout,
		Stderr:     parsed.Stderr,
		DurationMS: time.Since(started).Milliseconds(),
	}, nil
}

func (runloopSandboxEngine) readFile(ctx context.Context, a *SandboxAdapter, upstreamID, filePath string) ([]byte, error) {
	resp, err := a.doPost(ctx, "/devboxes/"+url.PathEscape(upstreamID)+"/read_file_contents", map[string]any{
		"file_path": filePath,
	}, providers.Call{Timeout: 30 * time.Second})
	if err != nil {
		return nil, err
	}
	var parsed struct {
		Contents string `json:"contents"`
		Content  string `json:"content"`
	}
	if err := sandboxDecodeJSON(resp.Data, &parsed); err != nil {
		return nil, providers.NewError(providers.KindInvalidOutput, "Runloop returned an unexpected file response.", providers.ErrorOptions{})
	}
	return []byte(firstNonEmptyStr(parsed.Contents, parsed.Content)), nil
}

func (runloopSandboxEngine) writeFile(ctx context.Context, a *SandboxAdapter, upstreamID, filePath string, data []byte) error {
	_, err := a.doPost(ctx, "/devboxes/"+url.PathEscape(upstreamID)+"/write_file_contents", map[string]any{
		"file_path": filePath,
		"contents":  base64.StdEncoding.EncodeToString(data),
		"encoding":  "base64",
	}, providers.Call{Timeout: 30 * time.Second})
	return err
}

func (runloopSandboxEngine) delete(ctx context.Context, a *SandboxAdapter, upstreamID string) error {
	_, err := a.do(ctx, "/devboxes/"+url.PathEscape(upstreamID)+"/shutdown", providers.Request{
		Method: http.MethodPost,
	}, providers.Call{Timeout: 20 * time.Second})
	if err != nil {
		if pe := providers.AsProviderError(err); pe != nil && pe.Kind == providers.KindNotFound {
			return nil
		}
		return err
	}
	return nil
}
