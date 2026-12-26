package adapters

import (
	"bytes"
	"context"
	"encoding/json"
	"math"
	"net/http"
	"net/url"
	"time"

	"github.com/NeoLabs-Systems/neorouter/internal/providers"
)

// spritesSandboxEngine speaks the Fly.io Sprites API. The definition's
// Sprites-Api-Version header selects the API described here.
type spritesSandboxEngine struct{}

type spritesSprite struct {
	Name      string `json:"name"`
	Status    string `json:"status"`
	LastError string `json:"last_error"`
	Config    struct {
		CPUs float64 `json:"max_cpus"`
		RAM  float64 `json:"max_ram_gb"`
	} `json:"config"`
}

func spritesPath(name, suffix string) string { return "/v1/sprites/" + url.PathEscape(name) + suffix }

func (spritesSandboxEngine) validate(ctx context.Context, a *SandboxAdapter) error {
	return a.send(ctx, http.MethodGet, "/v1/tokens/self", nil, nil, 20*time.Second)
}

func (spritesSandboxEngine) create(ctx context.Context, a *SandboxAdapter, req providers.SandboxCreateRequest) (*providers.SandboxInstance, error) {
	if err := sandboxRefuse(a, req, false, true); err != nil {
		return nil, err
	}
	config := map[string]any{}
	if req.VCPUs > 0 {
		config["max_cpus"] = int(math.Ceil(req.VCPUs))
	}
	if req.MemoryMiB > 0 {
		config["max_ram_gb"] = int(math.Ceil(float64(req.MemoryMiB) / 1024))
	}
	if req.Image != "" {
		config["image_url"] = req.Image
	}
	var sprite spritesSprite
	if err := a.send(ctx, http.MethodPost, "/v1/sprites", map[string]any{"name": sandboxName(), "config": config}, &sprite, time.Minute); err != nil {
		return nil, err
	}
	if sprite.Name == "" {
		return nil, sandboxBadAnswer(a, "sprite")
	}
	return &providers.SandboxInstance{
		UpstreamID: sprite.Name, Status: "running",
		VCPUs: sprite.Config.CPUs, MemoryMiB: int(sprite.Config.RAM * 1024), Image: req.Image,
	}, nil
}

func (spritesSandboxEngine) get(ctx context.Context, a *SandboxAdapter, upstreamID string) (*providers.SandboxStatus, error) {
	var sprite spritesSprite
	if err := a.send(ctx, http.MethodGet, spritesPath(upstreamID, ""), nil, &sprite, 20*time.Second); err != nil {
		return nil, err
	}
	out := &providers.SandboxStatus{Status: normalizeSandboxStatus(sprite.Status)}
	if sprite.LastError != "" {
		out.Err = &sprite.LastError
	}
	return out, nil
}

func (spritesSandboxEngine) run(ctx context.Context, a *SandboxAdapter, name string, body map[string]any, timeout time.Duration) (*providers.SandboxExecResult, error) {
	body["stream"] = false
	body["timeout_ms"] = timeout.Milliseconds()
	stream, err := a.open(ctx, spritesPath(name, "/exec"), providers.Request{Method: http.MethodPost, JSON: body, Streaming: true}, timeout+5*time.Second)
	if err != nil {
		return nil, err
	}
	defer stream.Close()
	var result *providers.SandboxExecResult
	err = sandboxEvents(stream, func(raw []byte) (bool, error) {
		var event struct {
			Type       string `json:"type"`
			ExitStatus int    `json:"exit_status"`
			Stdout     string `json:"stdout"`
			Stderr     string `json:"stderr"`
			Error      struct {
				Code    string `json:"code"`
				Message string `json:"message"`
			} `json:"error"`
		}
		if err := json.Unmarshal(raw, &event); err != nil {
			return false, sandboxBadAnswer(a, "command")
		}
		switch event.Type {
		case "error":
			kind := providers.KindServer
			if event.Error.Code == "exec_timeout" {
				kind = providers.KindTimeout
			}
			return false, providers.NewError(kind, firstNonEmptyStr(event.Error.Message, event.Error.Code, "The command failed."), providers.ErrorOptions{})
		case "exec":
			result = &providers.SandboxExecResult{ExitCode: event.ExitStatus, Stdout: event.Stdout, Stderr: event.Stderr}
		}
		return result != nil, nil
	})
	return result, err
}

func (e spritesSandboxEngine) exec(ctx context.Context, a *SandboxAdapter, upstreamID string, req providers.SandboxExecRequest) (*providers.SandboxExecResult, error) {
	body := map[string]any{"command": req.Command}
	if req.Cwd != "" {
		body["dir"] = req.Cwd
	}
	if len(req.Env) > 0 {
		body["env"] = req.Env
	}
	return e.run(ctx, a, upstreamID, body, req.Timeout)
}

func (e spritesSandboxEngine) readFile(ctx context.Context, a *SandboxAdapter, upstreamID, file string) ([]byte, error) {
	// There is no read call: the API documents reading through a command.
	result, err := e.run(ctx, a, upstreamID, map[string]any{
		"argv": []string{"base64", "--", file}, "max_output_bytes": 10 << 20,
	}, time.Minute)
	return sandboxDecoded(a, result, err)
}

func (spritesSandboxEngine) writeFile(ctx context.Context, a *SandboxAdapter, upstreamID, file string, data []byte) error {
	endpoint := spritesPath(upstreamID, "/fs/write?mkdirParents=true&path="+url.QueryEscape(file))
	return sandboxDone(a.open(ctx, endpoint, providers.Request{
		Method: http.MethodPut, Body: bytes.NewReader(data), ContentType: "application/octet-stream",
	}, time.Minute))
}

func (spritesSandboxEngine) delete(ctx context.Context, a *SandboxAdapter, upstreamID string) error {
	return sandboxRemove(ctx, a, spritesPath(upstreamID, ""))
}
