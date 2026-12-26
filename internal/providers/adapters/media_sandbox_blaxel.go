package adapters

import (
	"context"
	"math"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/NeoLabs-Systems/neorouter/internal/providers"
)

// blaxelSandboxEngine speaks Blaxel's control API and the API each sandbox
// serves at its own address, both with the same key.
type blaxelSandboxEngine struct{}

const blaxelImage = "blaxel/base-image:latest"

type blaxelSandbox struct {
	Metadata struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"metadata"`
	Status string `json:"status"`
}

func (blaxelSandboxEngine) headers(a *SandboxAdapter) (http.Header, error) {
	workspace, err := sandboxNeedField(a, "workspace")
	if err != nil {
		return nil, err
	}
	// The version pins the shape of the answers.
	return http.Header{"X-Blaxel-Workspace": {workspace}, "Blaxel-Version": {"2026-04-16"}}, nil
}

func (e blaxelSandboxEngine) control(ctx context.Context, a *SandboxAdapter, method, path string, body, dst any, timeout time.Duration) error {
	headers, err := e.headers(a)
	if err != nil {
		return err
	}
	resp, err := a.do(ctx, path, providers.Request{Method: method, Headers: headers, JSON: body}, providers.Call{Timeout: timeout})
	if err != nil || dst == nil {
		return err
	}
	if sandboxDecodeJSON(resp.Data, dst) != nil {
		return sandboxBadAnswer(a, "API")
	}
	return nil
}

func (e blaxelSandboxEngine) validate(ctx context.Context, a *SandboxAdapter) error {
	return e.control(ctx, a, http.MethodGet, "/v0/sandboxes", nil, nil, 20*time.Second)
}

func (e blaxelSandboxEngine) read(ctx context.Context, a *SandboxAdapter, name string) (box blaxelSandbox, err error) {
	err = e.control(ctx, a, http.MethodGet, "/v0/sandboxes/"+url.PathEscape(name), nil, &box, 20*time.Second)
	return box, err
}

func (e blaxelSandboxEngine) create(ctx context.Context, a *SandboxAdapter, req providers.SandboxCreateRequest) (*providers.SandboxInstance, error) {
	name := sandboxName()
	image := firstNonEmptyStr(req.Image, blaxelImage)
	// Memory decides the CPU: one vCPU per 2 GB.
	memory := max(req.MemoryMiB, int(req.VCPUs*2048))
	envs := make([]map[string]string, 0, len(req.Env))
	for key, value := range req.Env {
		envs = append(envs, map[string]string{"name": key, "value": value})
	}
	var box blaxelSandbox
	err := e.control(ctx, a, http.MethodPost, "/v0/sandboxes", map[string]any{
		"metadata": map[string]any{"name": name},
		"spec":     map[string]any{"runtime": map[string]any{"image": image, "memory": memory, "envs": envs, "ttl": "9h"}},
	}, &box, time.Minute)
	if err != nil {
		return nil, err
	}
	err = sandboxWait(ctx, 2*time.Minute, func(ctx context.Context) (done bool, err error) {
		switch box.Status {
		case "DEPLOYED":
			return true, nil
		case "FAILED", "TERMINATED", "DEACTIVATED":
			return false, providers.NewError(providers.KindServer, a.def.Label+" could not start the sandbox.", providers.ErrorOptions{})
		}
		box, err = e.read(ctx, a, name)
		return box.Status == "DEPLOYED", err
	})
	if err != nil {
		sandboxDiscard(ctx, a, e, name)
		return nil, err
	}
	return &providers.SandboxInstance{UpstreamID: name, Status: "running", VCPUs: float64(memory) / 2048, MemoryMiB: memory, Image: image}, nil
}

func (e blaxelSandboxEngine) get(ctx context.Context, a *SandboxAdapter, upstreamID string) (*providers.SandboxStatus, error) {
	box, err := e.read(ctx, a, upstreamID)
	if err != nil {
		return nil, err
	}
	return &providers.SandboxStatus{Status: normalizeSandboxStatus(box.Status)}, nil
}

// at is an address on the sandbox's own API.
func (e blaxelSandboxEngine) at(ctx context.Context, a *SandboxAdapter, name, suffix string) (string, http.Header, error) {
	headers, err := e.headers(a)
	if err != nil {
		return "", nil, err
	}
	box, err := e.read(ctx, a, name)
	if err != nil {
		return "", nil, err
	}
	if box.Metadata.URL == "" {
		return "", nil, sandboxBadAnswer(a, "sandbox")
	}
	return strings.TrimRight(box.Metadata.URL, "/") + suffix, headers, nil
}

func (e blaxelSandboxEngine) exec(ctx context.Context, a *SandboxAdapter, upstreamID string, req providers.SandboxExecRequest) (*providers.SandboxExecResult, error) {
	endpoint, headers, err := e.at(ctx, a, upstreamID, "/process")
	if err != nil {
		return nil, err
	}
	body := map[string]any{
		"command": "sh -c " + sandboxQuote(req.Command), "waitForCompletion": true,
		"timeout": int(math.Ceil(req.Timeout.Seconds())),
	}
	if req.Cwd != "" {
		body["workingDir"] = req.Cwd
	}
	if len(req.Env) > 0 {
		body["env"] = req.Env
	}
	resp, err := a.do(ctx, endpoint, providers.Request{Method: http.MethodPost, Headers: headers, JSON: body}, providers.Call{Timeout: req.Timeout + 5*time.Second})
	if err != nil {
		return nil, err
	}
	var process struct {
		Status   string `json:"status"`
		ExitCode int    `json:"exitCode"`
		Stdout   string `json:"stdout"`
		Stderr   string `json:"stderr"`
	}
	if sandboxDecodeJSON(resp.Data, &process) != nil {
		return nil, sandboxBadAnswer(a, "command")
	}
	result := &providers.SandboxExecResult{ExitCode: process.ExitCode, Stdout: process.Stdout, Stderr: process.Stderr}
	if process.Status == "running" || process.Status == "killed" || process.Status == "stopped" {
		result.ExitCode, result.TimedOut = -1, true
	}
	return result, nil
}

// blaxelFile puts a path into the URL; an absolute one keeps its first slash
// in encoded form.
func blaxelFile(file string) string {
	encoded := ""
	if strings.HasPrefix(file, "/") {
		encoded, file = "%2F", strings.TrimLeft(file, "/")
	}
	parts := strings.Split(file, "/")
	for i := range parts {
		parts[i] = url.PathEscape(parts[i])
	}
	return "/filesystem/" + encoded + strings.Join(parts, "/")
}

func (e blaxelSandboxEngine) readFile(ctx context.Context, a *SandboxAdapter, upstreamID, file string) ([]byte, error) {
	endpoint, headers, err := e.at(ctx, a, upstreamID, blaxelFile(file))
	if err != nil {
		return nil, err
	}
	headers.Set("Accept", "application/octet-stream")
	return sandboxFile(a.open(ctx, endpoint, providers.Request{Method: http.MethodGet, Headers: headers}, time.Minute))
}

func (e blaxelSandboxEngine) writeFile(ctx context.Context, a *SandboxAdapter, upstreamID, file string, data []byte) error {
	endpoint, headers, err := e.at(ctx, a, upstreamID, blaxelFile(file))
	if err != nil {
		return err
	}
	upload, err := sandboxForm(http.MethodPut, file, data)
	if err != nil {
		return err
	}
	upload.Headers = headers
	return sandboxDone(a.open(ctx, endpoint, upload, time.Minute))
}

func (e blaxelSandboxEngine) delete(ctx context.Context, a *SandboxAdapter, upstreamID string) error {
	return sandboxIgnoreGone(e.control(ctx, a, http.MethodDelete, "/v0/sandboxes/"+url.PathEscape(upstreamID), nil, nil, 20*time.Second))
}
