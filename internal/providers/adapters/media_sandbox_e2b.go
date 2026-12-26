package adapters

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"io"
	"math"
	"mime/multipart"
	"net/http"
	"net/url"
	"path"
	"time"

	"github.com/NeoLabs-Systems/neorouter/internal/providers"
)

// e2bSandboxEngine speaks E2B's REST API (https://api.e2b.app) and compatible
// self-hosted E2B gateways (e.g. agent-sandbox).
type e2bSandboxEngine struct{}

func (e2bSandboxEngine) validate(ctx context.Context, a *SandboxAdapter) error {
	_, err := a.doGet(ctx, "/sandboxes", providers.Call{Timeout: 20 * time.Second})
	return err
}

func (e2bSandboxEngine) create(ctx context.Context, a *SandboxAdapter, req providers.SandboxCreateRequest) (*providers.SandboxInstance, error) {
	payload := map[string]any{
		"templateID": firstNonEmptyStr(req.Image, "base"),
	}
	if req.IdleTimeoutSec > 0 {
		payload["timeout"] = req.IdleTimeoutSec
	}
	if len(req.Env) > 0 {
		payload["envVars"] = req.Env
	}
	resp, err := a.doPost(ctx, "/sandboxes", payload, providers.Call{Timeout: 45 * time.Second})
	if err != nil {
		return nil, err
	}
	var parsed struct {
		SandboxID string  `json:"sandboxID"`
		ID        string  `json:"id"`
		ClientID  string  `json:"clientID"`
		CPUCount  float64 `json:"cpuCount"`
		MemoryMB  int     `json:"memoryMB"`
		Template  string  `json:"templateID"`
	}
	if err := sandboxDecodeJSON(resp.Data, &parsed); err != nil {
		return nil, providers.NewError(providers.KindInvalidOutput, "E2B returned an unexpected sandbox response.", providers.ErrorOptions{})
	}
	id := firstNonEmptyStr(parsed.SandboxID, parsed.ID)
	if id == "" {
		return nil, providers.NewError(providers.KindInvalidOutput, "E2B returned no sandboxID.", providers.ErrorOptions{})
	}
	meta := map[string]any{}
	if parsed.ClientID != "" {
		meta["clientId"] = parsed.ClientID
	}
	return &providers.SandboxInstance{
		UpstreamID: id,
		Status:     "running",
		VCPUs:      parsed.CPUCount,
		MemoryMiB:  parsed.MemoryMB,
		Image:      parsed.Template,
		Meta:       meta,
		Headers:    resp.Headers,
	}, nil
}

func (e2bSandboxEngine) get(ctx context.Context, a *SandboxAdapter, upstreamID string) (*providers.SandboxStatus, error) {
	resp, err := a.doGet(ctx, "/sandboxes/"+url.PathEscape(upstreamID), providers.Call{Timeout: 20 * time.Second})
	if err != nil {
		return nil, err
	}
	var parsed struct {
		State  string `json:"state"`
		Status string `json:"status"`
	}
	if err := sandboxDecodeJSON(resp.Data, &parsed); err != nil {
		return nil, providers.NewError(providers.KindInvalidOutput, "E2B returned an unexpected sandbox status.", providers.ErrorOptions{})
	}
	return &providers.SandboxStatus{
		Status: normalizeSandboxStatus(firstNonEmptyStr(parsed.State, parsed.Status, "running")),
	}, nil
}

func (e2bSandboxEngine) exec(ctx context.Context, a *SandboxAdapter, upstreamID string, req providers.SandboxExecRequest) (*providers.SandboxExecResult, error) {
	started := time.Now()
	body := map[string]any{
		"cmd":     req.Command,
		"command": req.Command,
	}
	if req.Cwd != "" {
		body["cwd"] = req.Cwd
	}
	if len(req.Env) > 0 {
		body["envs"] = req.Env
	}
	if req.Timeout > 0 {
		body["timeout"] = int(math.Ceil(req.Timeout.Seconds()))
	}
	resp, err := a.doPost(ctx, "/sandboxes/"+url.PathEscape(upstreamID)+"/commands", body, sandboxCallTimeout(req.Timeout+5*time.Second, 35*time.Second))
	if err != nil {
		return nil, err
	}
	var parsed struct {
		ExitCode int    `json:"exitCode"`
		Exit     int    `json:"exit_code"`
		Stdout   string `json:"stdout"`
		Stderr   string `json:"stderr"`
	}
	if err := sandboxDecodeJSON(resp.Data, &parsed); err != nil {
		return nil, providers.NewError(providers.KindInvalidOutput, "E2B returned an unexpected exec response.", providers.ErrorOptions{})
	}
	code := parsed.ExitCode
	if code == 0 && parsed.Exit != 0 {
		code = parsed.Exit
	}
	return &providers.SandboxExecResult{
		ExitCode:   code,
		Stdout:     parsed.Stdout,
		Stderr:     parsed.Stderr,
		DurationMS: time.Since(started).Milliseconds(),
	}, nil
}

func (e2bSandboxEngine) readFile(ctx context.Context, a *SandboxAdapter, upstreamID, filePath string) ([]byte, error) {
	endpoint := "/sandboxes/" + url.PathEscape(upstreamID) + "/files?path=" + url.QueryEscape(filePath)
	rawResp, err := a.doRaw(ctx, endpoint, providers.Request{Method: http.MethodGet}, providers.Call{Timeout: 30 * time.Second})
	if err != nil {
		return nil, err
	}
	defer rawResp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(rawResp.Body, 11<<20))
	if err != nil {
		return nil, err
	}
	if json.Valid(data) {
		var wrapped struct {
			Content  string `json:"content"`
			Encoding string `json:"encoding"`
		}
		if json.Unmarshal(data, &wrapped) == nil && wrapped.Content != "" {
			if wrapped.Encoding == "base64" {
				return base64.StdEncoding.DecodeString(wrapped.Content)
			}
			return []byte(wrapped.Content), nil
		}
	}
	return data, nil
}

func (e2bSandboxEngine) writeFile(ctx context.Context, a *SandboxAdapter, upstreamID, filePath string, data []byte) error {
	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)
	part, err := writer.CreateFormFile("file", path.Base(filePath))
	if err != nil {
		return err
	}
	if _, err := part.Write(data); err != nil {
		return err
	}
	if err := writer.Close(); err != nil {
		return err
	}
	endpoint := "/sandboxes/" + url.PathEscape(upstreamID) + "/files?path=" + url.QueryEscape(filePath)
	headers := http.Header{"Content-Type": []string{writer.FormDataContentType()}}
	_, err = a.do(ctx, endpoint, providers.Request{
		Method:  http.MethodPost,
		Headers: headers,
		Body:    bytes.NewReader(buf.Bytes()),
	}, providers.Call{Timeout: 30 * time.Second})
	return err
}

func (e2bSandboxEngine) delete(ctx context.Context, a *SandboxAdapter, upstreamID string) error {
	_, err := a.do(ctx, "/sandboxes/"+url.PathEscape(upstreamID), providers.Request{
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
