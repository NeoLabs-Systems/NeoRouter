package adapters

import (
	"bytes"
	"context"
	"io"
	"math"
	"mime/multipart"
	"net/http"
	"net/url"
	"path"
	"time"

	"github.com/NeoLabs-Systems/neorouter/internal/providers"
)

// daytonaSandboxEngine speaks Daytona's REST API (https://app.daytona.io/api)
// and in-sandbox Toolbox proxy over plain HTTP with Bearer authentication.
type daytonaSandboxEngine struct{}

func (daytonaSandboxEngine) validate(ctx context.Context, a *SandboxAdapter) error {
	_, err := a.doGet(ctx, "/sandbox", providers.Call{Timeout: 20 * time.Second})
	return err
}

func (daytonaSandboxEngine) create(ctx context.Context, a *SandboxAdapter, req providers.SandboxCreateRequest) (*providers.SandboxInstance, error) {
	payload := map[string]any{}
	if req.Image != "" {
		payload["image"] = req.Image
	}
	if req.VCPUs > 0 {
		payload["cpu"] = int(math.Ceil(req.VCPUs))
	}
	if req.MemoryMiB > 0 {
		memGiB := int(math.Ceil(float64(req.MemoryMiB) / 1024.0))
		if memGiB < 1 {
			memGiB = 1
		}
		payload["memory"] = memGiB
	}
	if req.IdleTimeoutSec > 0 {
		mins := int(math.Ceil(float64(req.IdleTimeoutSec) / 60.0))
		if mins < 1 {
			mins = 1
		}
		payload["autoStopInterval"] = mins
	}
	if len(req.Env) > 0 {
		payload["env"] = req.Env
	}

	resp, err := a.doPost(ctx, "/sandbox", payload, providers.Call{Timeout: 45 * time.Second})
	if err != nil {
		return nil, err
	}
	var parsed struct {
		ID     string  `json:"id"`
		State  string  `json:"state"`
		Status string  `json:"status"`
		CPU    float64 `json:"cpu"`
		Memory int     `json:"memory"` // GiB
		Image  string  `json:"image"`
	}
	if err := sandboxDecodeJSON(resp.Data, &parsed); err != nil {
		return nil, providers.NewError(providers.KindInvalidOutput, "Daytona returned an unexpected sandbox response.", providers.ErrorOptions{})
	}
	if parsed.ID == "" {
		return nil, providers.NewError(providers.KindInvalidOutput, "Daytona returned no sandbox id.", providers.ErrorOptions{})
	}
	memMiB := req.MemoryMiB
	if parsed.Memory > 0 {
		memMiB = parsed.Memory * 1024
	}
	return &providers.SandboxInstance{
		UpstreamID: parsed.ID,
		Status:     normalizeSandboxStatus(firstNonEmptyStr(parsed.State, parsed.Status, "running")),
		VCPUs:      parsed.CPU,
		MemoryMiB:  memMiB,
		Image:      parsed.Image,
		Headers:    resp.Headers,
	}, nil
}

func (daytonaSandboxEngine) get(ctx context.Context, a *SandboxAdapter, upstreamID string) (*providers.SandboxStatus, error) {
	resp, err := a.doGet(ctx, "/sandbox/"+url.PathEscape(upstreamID), providers.Call{Timeout: 20 * time.Second})
	if err != nil {
		return nil, err
	}
	var parsed struct {
		State       string `json:"state"`
		Status      string `json:"status"`
		ErrorReason string `json:"errorReason"`
	}
	if err := sandboxDecodeJSON(resp.Data, &parsed); err != nil {
		return nil, providers.NewError(providers.KindInvalidOutput, "Daytona returned an unexpected sandbox status.", providers.ErrorOptions{})
	}
	var errPtr *string
	if parsed.ErrorReason != "" {
		errPtr = &parsed.ErrorReason
	}
	return &providers.SandboxStatus{
		Status: normalizeSandboxStatus(firstNonEmptyStr(parsed.State, parsed.Status, "running")),
		Err:    errPtr,
	}, nil
}

func (daytonaSandboxEngine) exec(ctx context.Context, a *SandboxAdapter, upstreamID string, req providers.SandboxExecRequest) (*providers.SandboxExecResult, error) {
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
		body["timeout"] = int(math.Ceil(req.Timeout.Seconds()))
	}
	endpoint := "/toolbox/" + url.PathEscape(upstreamID) + "/toolbox/process/execute"
	resp, err := a.doPost(ctx, endpoint, body, sandboxCallTimeout(req.Timeout+5*time.Second, 35*time.Second))
	if err != nil {
		return nil, err
	}
	var parsed struct {
		ExitCode int    `json:"exitCode"`
		Result   string `json:"result"`
		Stdout   string `json:"stdout"`
		Stderr   string `json:"stderr"`
	}
	if err := sandboxDecodeJSON(resp.Data, &parsed); err != nil {
		return nil, providers.NewError(providers.KindInvalidOutput, "Daytona returned an unexpected exec response.", providers.ErrorOptions{})
	}
	stdout := parsed.Stdout
	if stdout == "" {
		stdout = parsed.Result
	}
	return &providers.SandboxExecResult{
		ExitCode:   parsed.ExitCode,
		Stdout:     stdout,
		Stderr:     parsed.Stderr,
		DurationMS: time.Since(started).Milliseconds(),
	}, nil
}

func (daytonaSandboxEngine) readFile(ctx context.Context, a *SandboxAdapter, upstreamID, filePath string) ([]byte, error) {
	endpoint := "/toolbox/" + url.PathEscape(upstreamID) + "/toolbox/files/download?path=" + url.QueryEscape(filePath)
	rawResp, err := a.doRaw(ctx, endpoint, providers.Request{Method: http.MethodGet}, providers.Call{Timeout: 30 * time.Second})
	if err != nil {
		return nil, err
	}
	defer rawResp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(rawResp.Body, 11<<20))
	if err != nil {
		return nil, err
	}
	return data, nil
}

func (daytonaSandboxEngine) writeFile(ctx context.Context, a *SandboxAdapter, upstreamID, filePath string, data []byte) error {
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
	endpoint := "/toolbox/" + url.PathEscape(upstreamID) + "/toolbox/files/upload?path=" + url.QueryEscape(filePath)
	headers := http.Header{"Content-Type": []string{writer.FormDataContentType()}}
	_, err = a.do(ctx, endpoint, providers.Request{
		Method:  http.MethodPost,
		Headers: headers,
		Body:    bytes.NewReader(buf.Bytes()),
	}, providers.Call{Timeout: 30 * time.Second})
	return err
}

func (daytonaSandboxEngine) delete(ctx context.Context, a *SandboxAdapter, upstreamID string) error {
	_, err := a.do(ctx, "/sandbox/"+url.PathEscape(upstreamID), providers.Request{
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
