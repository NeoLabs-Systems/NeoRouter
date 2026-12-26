package adapters

import (
	"context"
	"encoding/base64"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/NeoLabs-Systems/neorouter/internal/providers"
)

// upstashSandboxEngine speaks Upstash Box's REST API
// (https://us-east-1.box.upstash.com/v2/box), the one the official SDK calls.
// The key is a Box API key sent as X-Box-Api-Key, not an Upstash account key.
type upstashSandboxEngine struct{}

// upstashWorkspace is the directory commands start in; the exec folder is
// relative to it unless the directory is outside.
const upstashWorkspace = "/workspace/home"

type upstashBox struct {
	ID      string  `json:"id"`
	Status  string  `json:"status"`
	Size    string  `json:"size"`
	Runtime string  `json:"runtime"`
	CPUNano float64 `json:"total_cpu_ns"`
}

func upstashPath(id string, suffix ...string) string {
	return "/v2/box/" + url.PathEscape(id) + strings.Join(suffix, "")
}

// upstashSizes are the box sizes, smallest first.
var upstashSizes = []struct {
	name      string
	vcpus     float64
	memoryMiB int
}{{"small", 2, 4096}, {"medium", 4, 8192}, {"large", 8, 16384}}

func upstashSize(vcpus float64, memoryMiB int) string {
	for _, size := range upstashSizes {
		if vcpus <= size.vcpus && memoryMiB <= size.memoryMiB {
			return size.name
		}
	}
	return upstashSizes[len(upstashSizes)-1].name
}

func (upstashSandboxEngine) validate(ctx context.Context, a *SandboxAdapter) error {
	_, err := a.doGet(ctx, "/v2/box", providers.Call{Timeout: 20 * time.Second})
	return err
}

func (upstashSandboxEngine) read(ctx context.Context, a *SandboxAdapter, id string) (upstashBox, error) {
	resp, err := a.doGet(ctx, upstashPath(id), providers.Call{Timeout: 20 * time.Second})
	if err != nil {
		return upstashBox{}, err
	}
	var box upstashBox
	if err := sandboxDecodeJSON(resp.Data, &box); err != nil {
		return upstashBox{}, sandboxBadAnswer(a, "box")
	}
	return box, nil
}

func (e upstashSandboxEngine) create(ctx context.Context, a *SandboxAdapter, req providers.SandboxCreateRequest) (*providers.SandboxInstance, error) {
	payload := map[string]any{"size": upstashSize(req.VCPUs, req.MemoryMiB)}
	if req.Image != "" {
		payload["runtime"] = req.Image
	}
	if len(req.Env) > 0 {
		payload["env_vars"] = req.Env
	}
	resp, err := a.doPost(ctx, "/v2/box", payload, providers.Call{Timeout: 45 * time.Second})
	if err != nil {
		return nil, err
	}
	var box upstashBox
	if err := sandboxDecodeJSON(resp.Data, &box); err != nil || box.ID == "" {
		return nil, sandboxBadAnswer(a, "box")
	}
	if box, err = e.waitReady(ctx, a, box); err != nil {
		sandboxDiscard(ctx, a, e, box.ID)
		return nil, err
	}
	instance := &providers.SandboxInstance{UpstreamID: box.ID, Status: "running", Image: box.Runtime, Headers: resp.Headers}
	for _, size := range upstashSizes {
		if size.name == firstNonEmptyStr(box.Size, payload["size"].(string)) {
			instance.VCPUs, instance.MemoryMiB = size.vcpus, size.memoryMiB
		}
	}
	return instance, nil
}

// waitReady polls a new box until it takes commands. The box it returns keeps
// its id on failure.
func (e upstashSandboxEngine) waitReady(ctx context.Context, a *SandboxAdapter, box upstashBox) (upstashBox, error) {
	id := box.ID
	err := sandboxWait(ctx, 2*time.Minute, func(ctx context.Context) (bool, error) {
		if box.Status == "creating" {
			next, err := e.read(ctx, a, id)
			if err != nil {
				return false, err
			}
			box = next
		}
		if box.Status == "error" || box.Status == "deleted" {
			return false, providers.NewError(providers.KindServer, a.def.Label+" could not start the box.", providers.ErrorOptions{})
		}
		return box.Status != "creating", nil
	})
	box.ID = id
	return box, err
}

func (e upstashSandboxEngine) get(ctx context.Context, a *SandboxAdapter, upstreamID string) (*providers.SandboxStatus, error) {
	box, err := e.read(ctx, a, upstreamID)
	if err != nil {
		return nil, err
	}
	// "idle" and "paused" boxes wake up on the next command.
	return &providers.SandboxStatus{Status: normalizeSandboxStatus(box.Status)}, nil
}

func (upstashSandboxEngine) exec(ctx context.Context, a *SandboxAdapter, upstreamID string, req providers.SandboxExecRequest) (*providers.SandboxExecResult, error) {
	command, err := sandboxShellCommand("", req)
	if err != nil {
		return nil, err
	}
	body := map[string]any{"command": []string{"sh", "-c", command}}
	if folder := upstashFolder(req.Cwd); folder != "" {
		body["folder"] = folder
	}
	resp, err := a.doPost(ctx, upstashPath(upstreamID, "/exec"), body, providers.Call{Timeout: req.Timeout})
	if err != nil {
		return nil, err
	}
	var parsed struct {
		ExitCode int    `json:"exit_code"`
		Output   string `json:"output"`
		Error    string `json:"error"`
	}
	if err := sandboxDecodeJSON(resp.Data, &parsed); err != nil {
		return nil, sandboxBadAnswer(a, "exec")
	}
	return &providers.SandboxExecResult{
		ExitCode: parsed.ExitCode,
		Stdout:   parsed.Output,
		Stderr:   parsed.Error,
	}, nil
}

func upstashFolder(cwd string) string {
	if cwd == upstashWorkspace {
		return ""
	}
	return strings.TrimPrefix(cwd, upstashWorkspace+"/")
}

func upstashFile(path string) string {
	if strings.HasPrefix(path, "/") {
		return path
	}
	return upstashWorkspace + "/" + path
}

func (upstashSandboxEngine) readFile(ctx context.Context, a *SandboxAdapter, upstreamID, path string) ([]byte, error) {
	endpoint := upstashPath(upstreamID, "/files/read?encoding=base64&path=", url.QueryEscape(upstashFile(path)))
	resp, err := a.doGet(ctx, endpoint, providers.Call{Timeout: 30 * time.Second})
	if err != nil {
		return nil, err
	}
	var parsed struct {
		Content string `json:"content"`
	}
	if err := sandboxDecodeJSON(resp.Data, &parsed); err != nil {
		return nil, sandboxBadAnswer(a, "file")
	}
	data, err := base64.StdEncoding.DecodeString(parsed.Content)
	if err != nil {
		return nil, sandboxBadAnswer(a, "file")
	}
	return data, nil
}

func (upstashSandboxEngine) writeFile(ctx context.Context, a *SandboxAdapter, upstreamID, path string, data []byte) error {
	_, err := a.doPost(ctx, upstashPath(upstreamID, "/files/write"), map[string]any{
		"path":     upstashFile(path),
		"content":  base64.StdEncoding.EncodeToString(data),
		"encoding": "base64",
	}, providers.Call{Timeout: 30 * time.Second})
	return err
}

func (upstashSandboxEngine) delete(ctx context.Context, a *SandboxAdapter, upstreamID string) error {
	_, err := a.do(ctx, upstashPath(upstreamID), providers.Request{Method: http.MethodDelete}, providers.Call{Timeout: 20 * time.Second})
	return sandboxIgnoreGone(err)
}

// cpuSeconds is the active CPU time of a box, the only thing Upstash bills.
func (e upstashSandboxEngine) cpuSeconds(ctx context.Context, a *SandboxAdapter, upstreamID string) (float64, error) {
	box, err := e.read(ctx, a, upstreamID)
	return box.CPUNano / 1e9, err
}
