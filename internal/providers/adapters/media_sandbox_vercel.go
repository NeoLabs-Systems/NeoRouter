package adapters

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"path"
	"time"

	"github.com/NeoLabs-Systems/neorouter/internal/providers"
)

// vercelSandboxEngine speaks Vercel's Sandbox REST API. It needs an access
// token (the account's key), a team ID and a project ID.
type vercelSandboxEngine struct{}

const (
	vercelHome = "/vercel/sandbox"
	// vercelLifetime is the longest session the free plan allows.
	vercelLifetime = 45 * time.Minute
)

func (vercelSandboxEngine) query(a *SandboxAdapter) (string, error) {
	team, err := sandboxNeedField(a, "teamId")
	if err != nil {
		return "", err
	}
	project, err := sandboxNeedField(a, "projectId")
	if err != nil {
		return "", err
	}
	return url.Values{"teamId": {team}, "projectId": {project}}.Encode(), nil
}

func (e vercelSandboxEngine) validate(ctx context.Context, a *SandboxAdapter) error {
	if _, err := e.query(a); err != nil {
		return err
	}
	query := url.Values{"teamId": {a.option("teamId")}, "project": {a.option("projectId")}, "limit": {"1"}}
	return a.send(ctx, http.MethodGet, "/v2/sandboxes?"+query.Encode(), nil, nil, 20*time.Second)
}

type vercelSandbox struct {
	Sandbox struct {
		Name             string  `json:"name"`
		Status           string  `json:"status"`
		CurrentSessionID string  `json:"currentSessionId"`
		VCPUs            float64 `json:"vcpus"`
		Memory           int     `json:"memory"`
	} `json:"sandbox"`
	Session struct {
		ID     string `json:"id"`
		Status string `json:"status"`
	} `json:"session"`
}

func (e vercelSandboxEngine) create(ctx context.Context, a *SandboxAdapter, req providers.SandboxCreateRequest) (*providers.SandboxInstance, error) {
	if _, err := e.query(a); err != nil {
		return nil, err
	}
	// One vCPU, or an even number; memory follows at 2 GB each.
	vcpus := 1
	for float64(vcpus) < req.VCPUs || vcpus*2048 < req.MemoryMiB {
		vcpus = vcpus + 2 - vcpus%2
	}
	payload := map[string]any{
		"projectId":  a.option("projectId"),
		"name":       sandboxName(),
		"resources":  map[string]any{"vcpus": vcpus},
		"timeout":    vercelLifetime.Milliseconds(),
		"persistent": false,
	}
	if req.Image != "" {
		payload["image"] = req.Image
	}
	if len(req.Env) > 0 {
		payload["env"] = req.Env
	}
	var box vercelSandbox
	if err := a.send(ctx, http.MethodPost, "/v4/sandboxes?teamId="+url.QueryEscape(a.option("teamId")), payload, &box, time.Minute); err != nil {
		return nil, err
	}
	name := box.Sandbox.Name
	if name == "" {
		return nil, sandboxBadAnswer(a, "sandbox")
	}
	err := sandboxWait(ctx, time.Minute, func(ctx context.Context) (done bool, err error) {
		if box.Session.Status == "pending" {
			box, err = e.read(ctx, a, name)
		}
		return box.Session.Status != "pending", err
	})
	if err != nil {
		sandboxDiscard(ctx, a, e, name)
		return nil, err
	}
	return &providers.SandboxInstance{UpstreamID: name, Status: "running", VCPUs: float64(vcpus), MemoryMiB: vcpus * 2048, Image: req.Image}, nil
}

func (e vercelSandboxEngine) read(ctx context.Context, a *SandboxAdapter, name string) (box vercelSandbox, err error) {
	query, err := e.query(a)
	if err != nil {
		return box, err
	}
	err = a.send(ctx, http.MethodGet, "/v2/sandboxes/"+url.PathEscape(name)+"?"+query, nil, &box, 20*time.Second)
	return box, err
}

func (e vercelSandboxEngine) get(ctx context.Context, a *SandboxAdapter, upstreamID string) (*providers.SandboxStatus, error) {
	box, err := e.read(ctx, a, upstreamID)
	if err != nil {
		return nil, err
	}
	return &providers.SandboxStatus{Status: normalizeSandboxStatus(box.Sandbox.Status)}, nil
}

// session is the address of the running session's API.
func (e vercelSandboxEngine) session(ctx context.Context, a *SandboxAdapter, name, suffix string) (string, error) {
	box, err := e.read(ctx, a, name)
	if err != nil {
		return "", err
	}
	id := firstNonEmptyStr(box.Sandbox.CurrentSessionID, box.Session.ID)
	if id == "" {
		return "", sandboxBadAnswer(a, "session")
	}
	return "/v2/sandboxes/sessions/" + url.PathEscape(id) + suffix + "?teamId=" + url.QueryEscape(a.option("teamId")), nil
}

func (e vercelSandboxEngine) exec(ctx context.Context, a *SandboxAdapter, upstreamID string, req providers.SandboxExecRequest) (*providers.SandboxExecResult, error) {
	endpoint, err := e.session(ctx, a, upstreamID, "/cmd")
	if err != nil {
		return nil, err
	}
	body := map[string]any{
		"command": "sh", "args": []string{"-c", req.Command},
		"timeout": req.Timeout.Milliseconds(), "wait": true, "logs": true,
	}
	if req.Cwd != "" {
		body["cwd"] = req.Cwd
	}
	if len(req.Env) > 0 {
		body["env"] = req.Env
	}
	stream, err := a.open(ctx, endpoint, providers.Request{Method: http.MethodPost, JSON: body, Streaming: true}, req.Timeout+5*time.Second)
	if err != nil {
		return nil, err
	}
	defer stream.Close()
	var output sandboxOutput
	code := 0
	err = sandboxEvents(stream, func(raw []byte) (bool, error) {
		var event struct {
			Stream  string          `json:"stream"`
			Data    json.RawMessage `json:"data"`
			Command *struct {
				ExitCode *int `json:"exitCode"`
			} `json:"command"`
		}
		if err := json.Unmarshal(raw, &event); err != nil {
			return false, sandboxBadAnswer(a, "command")
		}
		switch event.Stream {
		case "stdout", "stderr":
			var text string
			_ = json.Unmarshal(event.Data, &text)
			output.add(event.Stream == "stderr", []byte(text))
		case "error":
			var failure struct {
				Message string `json:"message"`
			}
			_ = json.Unmarshal(event.Data, &failure)
			return false, providers.NewError(providers.KindServer, firstNonEmptyStr(failure.Message, "The command failed."), providers.ErrorOptions{})
		}
		if event.Command != nil && event.Command.ExitCode != nil {
			code = *event.Command.ExitCode
			return true, nil
		}
		return false, nil
	})
	if err != nil {
		return nil, err
	}
	return output.result(code), nil
}

func (e vercelSandboxEngine) readFile(ctx context.Context, a *SandboxAdapter, upstreamID, file string) ([]byte, error) {
	endpoint, err := e.session(ctx, a, upstreamID, "/fs/read")
	if err != nil {
		return nil, err
	}
	return sandboxFile(a.open(ctx, endpoint, providers.Request{
		Method: http.MethodPost, JSON: map[string]any{"path": sandboxAbsolute(vercelHome, file)},
	}, time.Minute))
}

func (e vercelSandboxEngine) writeFile(ctx context.Context, a *SandboxAdapter, upstreamID, file string, data []byte) error {
	endpoint, err := e.session(ctx, a, upstreamID, "/fs/write")
	if err != nil {
		return err
	}
	file = sandboxAbsolute(vercelHome, file)
	archive, err := sandboxTar(path.Base(file), data)
	if err != nil {
		return err
	}
	return sandboxDone(a.open(ctx, endpoint, providers.Request{
		Method: http.MethodPost, Body: archive, ContentType: "application/gzip",
		Headers: http.Header{"X-Cwd": {path.Dir(file)}},
	}, time.Minute))
}

func (e vercelSandboxEngine) delete(ctx context.Context, a *SandboxAdapter, upstreamID string) error {
	query, err := e.query(a)
	if err != nil {
		return err
	}
	return sandboxRemove(ctx, a, "/v2/sandboxes/"+url.PathEscape(upstreamID)+"?"+query)
}
