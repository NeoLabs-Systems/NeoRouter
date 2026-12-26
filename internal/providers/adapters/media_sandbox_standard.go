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

// standardSandboxEngine speaks a clean REST sandbox contract (/sandboxes,
// /{id}/exec, /{id}/files) with optional pathPrefix from SandboxSpec. It serves
// ComputeSDK-compatible routers, OpenSandbox / Microsandbox / custom endpoints,
// and standard HTTP sandbox providers.
type standardSandboxEngine struct{}

func (standardSandboxEngine) prefix(a *SandboxAdapter) string {
	if a.def.Sandbox != nil && strings.TrimSpace(a.def.Sandbox.PathPrefix) != "" {
		return strings.TrimRight(a.def.Sandbox.PathPrefix, "/")
	}
	return ""
}

func (e standardSandboxEngine) validate(ctx context.Context, a *SandboxAdapter) error {
	_, err := a.doGet(ctx, e.prefix(a)+"/sandboxes", providers.Call{Timeout: 20 * time.Second})
	return err
}

func (e standardSandboxEngine) create(ctx context.Context, a *SandboxAdapter, req providers.SandboxCreateRequest) (*providers.SandboxInstance, error) {
	payload := map[string]any{}
	if req.Image != "" {
		payload["image"] = req.Image
	}
	if req.VCPUs > 0 {
		payload["vcpus"] = req.VCPUs
	}
	if req.MemoryMiB > 0 {
		payload["memory_mib"] = req.MemoryMiB
	}
	if req.IdleTimeoutSec > 0 {
		payload["idle_timeout_seconds"] = req.IdleTimeoutSec
	}
	if len(req.Env) > 0 {
		payload["env"] = req.Env
	}
	resp, err := a.doPost(ctx, e.prefix(a)+"/sandboxes", payload, providers.Call{Timeout: 45 * time.Second})
	if err != nil {
		return nil, err
	}
	var parsed struct {
		ID         string  `json:"id"`
		SandboxID  string  `json:"sandboxId"`
		InstanceID string  `json:"instanceId"`
		Status     string  `json:"status"`
		State      string  `json:"state"`
		VCPUs      float64 `json:"vcpus"`
		MemoryMiB  int     `json:"memory_mib"`
		Image      string  `json:"image"`
	}
	if err := sandboxDecodeJSON(resp.Data, &parsed); err != nil {
		return nil, providers.NewError(providers.KindInvalidOutput, a.def.Label+" returned an unexpected sandbox response.", providers.ErrorOptions{})
	}
	id := firstNonEmptyStr(parsed.ID, parsed.SandboxID, parsed.InstanceID)
	if id == "" {
		return nil, providers.NewError(providers.KindInvalidOutput, a.def.Label+" returned no sandbox id.", providers.ErrorOptions{})
	}
	return &providers.SandboxInstance{
		UpstreamID: id,
		Status:     normalizeSandboxStatus(firstNonEmptyStr(parsed.Status, parsed.State, "running")),
		VCPUs:      parsed.VCPUs,
		MemoryMiB:  parsed.MemoryMiB,
		Image:      parsed.Image,
		Headers:    resp.Headers,
	}, nil
}

func (e standardSandboxEngine) get(ctx context.Context, a *SandboxAdapter, upstreamID string) (*providers.SandboxStatus, error) {
	resp, err := a.doGet(ctx, e.prefix(a)+"/sandboxes/"+url.PathEscape(upstreamID), providers.Call{Timeout: 20 * time.Second})
	if err != nil {
		return nil, err
	}
	var parsed struct {
		Status string `json:"status"`
		State  string `json:"state"`
		Error  string `json:"error"`
	}
	if err := sandboxDecodeJSON(resp.Data, &parsed); err != nil {
		return nil, providers.NewError(providers.KindInvalidOutput, a.def.Label+" returned an unexpected sandbox status.", providers.ErrorOptions{})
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

func (e standardSandboxEngine) exec(ctx context.Context, a *SandboxAdapter, upstreamID string, req providers.SandboxExecRequest) (*providers.SandboxExecResult, error) {
	started := time.Now()
	body := map[string]any{"command": req.Command}
	if req.Cwd != "" {
		body["cwd"] = req.Cwd
	}
	if len(req.Env) > 0 {
		body["env"] = req.Env
	}
	if req.Timeout > 0 {
		body["timeout_ms"] = req.Timeout.Milliseconds()
	}
	resp, err := a.doPost(ctx, e.prefix(a)+"/sandboxes/"+url.PathEscape(upstreamID)+"/exec", body, sandboxCallTimeout(req.Timeout+5*time.Second, 35*time.Second))
	if err != nil {
		return nil, err
	}
	var parsed struct {
		ExitCode int    `json:"exit_code"`
		ExitAlt  int    `json:"exitCode"`
		Stdout   string `json:"stdout"`
		Stderr   string `json:"stderr"`
	}
	if err := sandboxDecodeJSON(resp.Data, &parsed); err != nil {
		return nil, providers.NewError(providers.KindInvalidOutput, a.def.Label+" returned an unexpected exec response.", providers.ErrorOptions{})
	}
	code := parsed.ExitCode
	if code == 0 && parsed.ExitAlt != 0 {
		code = parsed.ExitAlt
	}
	return &providers.SandboxExecResult{
		ExitCode:   code,
		Stdout:     parsed.Stdout,
		Stderr:     parsed.Stderr,
		DurationMS: time.Since(started).Milliseconds(),
	}, nil
}

func (e standardSandboxEngine) readFile(ctx context.Context, a *SandboxAdapter, upstreamID, filePath string) ([]byte, error) {
	endpoint := e.prefix(a) + "/sandboxes/" + url.PathEscape(upstreamID) + "/files?path=" + url.QueryEscape(filePath)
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

func (e standardSandboxEngine) writeFile(ctx context.Context, a *SandboxAdapter, upstreamID, filePath string, data []byte) error {
	endpoint := e.prefix(a) + "/sandboxes/" + url.PathEscape(upstreamID) + "/files?path=" + url.QueryEscape(filePath)
	_, err := a.do(ctx, endpoint, providers.Request{
		Method: http.MethodPut,
		JSON: map[string]any{
			"path":     filePath,
			"content":  base64.StdEncoding.EncodeToString(data),
			"encoding": "base64",
		},
	}, providers.Call{Timeout: 30 * time.Second})
	return err
}

func (e standardSandboxEngine) delete(ctx context.Context, a *SandboxAdapter, upstreamID string) error {
	_, err := a.do(ctx, e.prefix(a)+"/sandboxes/"+url.PathEscape(upstreamID), providers.Request{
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
