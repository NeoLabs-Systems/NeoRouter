package adapters

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"math"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/NeoLabs-Systems/neorouter/internal/providers"
)

// railwaySandboxEngine drives Railway sandboxes: GraphQL for their lifecycle
// and an HTTPS gateway for commands. It needs an account or workspace token
// and the environment to run in.
type railwaySandboxEngine struct{}

const railwayMaxOutput = 1048576

// query runs one GraphQL operation; Railway reports failures in the body.
func (railwaySandboxEngine) query(ctx context.Context, a *SandboxAdapter, query string, variables map[string]any, dst any, timeout time.Duration) error {
	var answer struct {
		Data   json.RawMessage `json:"data"`
		Errors []struct {
			Message string `json:"message"`
		} `json:"errors"`
	}
	if err := a.send(ctx, http.MethodPost, "/graphql/v2", map[string]any{"query": query, "variables": variables}, &answer, timeout); err != nil {
		return err
	}
	if len(answer.Errors) > 0 {
		message := answer.Errors[0].Message
		kind := providers.KindBadRequest
		switch lower := strings.ToLower(message); {
		case strings.Contains(lower, "not authorized"), strings.Contains(lower, "unauthorized"):
			kind = providers.KindAuth
		case strings.Contains(lower, "not found"):
			kind = providers.KindNotFound
		}
		return providers.NewError(kind, message, providers.ErrorOptions{})
	}
	if json.Unmarshal(answer.Data, dst) != nil {
		return sandboxBadAnswer(a, "API")
	}
	return nil
}

func (e railwaySandboxEngine) validate(ctx context.Context, a *SandboxAdapter) error {
	environment, err := sandboxNeedField(a, "environmentId")
	if err != nil {
		return err
	}
	var ignored json.RawMessage
	return e.query(ctx, a, `query($e:String!){sandboxes(environmentId:$e,first:1){edges{node{id}}}}`, map[string]any{"e": environment}, &ignored, 20*time.Second)
}

type railwaySandbox struct {
	ID            string `json:"id"`
	Status        string `json:"status"`
	Image         string `json:"image"`
	FailureReason string `json:"failureReason"`
}

func (e railwaySandboxEngine) read(ctx context.Context, a *SandboxAdapter, id string) (railwaySandbox, error) {
	var answer struct {
		Sandbox *railwaySandbox `json:"sandbox"`
	}
	err := e.query(ctx, a, `query($e:String!,$id:String!){sandbox(environmentId:$e,id:$id){id status failureReason}}`,
		map[string]any{"e": a.option("environmentId"), "id": id}, &answer, 20*time.Second)
	if err != nil {
		return railwaySandbox{}, err
	}
	if answer.Sandbox == nil {
		return railwaySandbox{}, providers.NewError(providers.KindNotFound, "This sandbox no longer exists.", providers.ErrorOptions{})
	}
	return *answer.Sandbox, nil
}

func (e railwaySandboxEngine) create(ctx context.Context, a *SandboxAdapter, req providers.SandboxCreateRequest) (*providers.SandboxInstance, error) {
	environment, err := sandboxNeedField(a, "environmentId")
	if err != nil {
		return nil, err
	}
	input := map[string]any{
		"environmentId": environment,
		"name":          sandboxName(),
		"resources":     map[string]any{"cpu": req.VCPUs, "memoryGB": float64(req.MemoryMiB) / 1024},
	}
	if req.Image != "" {
		input["image"] = req.Image
	}
	if len(req.Env) > 0 {
		input["variables"] = req.Env
	}
	if req.IdleTimeoutSec > 0 {
		input["destroyAfterIdleMinutes"] = int(math.Ceil(float64(req.IdleTimeoutSec) / 60))
	}
	var answer struct {
		Sandbox railwaySandbox `json:"sandboxCreate"`
	}
	if err := e.query(ctx, a, `mutation($i:SandboxCreateInput!){sandboxCreate(input:$i){id status image}}`, map[string]any{"i": input}, &answer, time.Minute); err != nil {
		return nil, err
	}
	box, id := answer.Sandbox, answer.Sandbox.ID
	if id == "" {
		return nil, sandboxBadAnswer(a, "sandbox")
	}
	err = sandboxWait(ctx, 2*time.Minute, func(ctx context.Context) (done bool, err error) {
		if box.Status == "CREATING" {
			box, err = e.read(ctx, a, id)
		}
		if box.Status == "FAILED" {
			return false, providers.NewError(providers.KindServer, firstNonEmptyStr(box.FailureReason, a.def.Label+" could not start the sandbox."), providers.ErrorOptions{})
		}
		return box.Status != "CREATING", err
	})
	if err != nil {
		sandboxDiscard(ctx, a, e, id)
		return nil, err
	}
	return &providers.SandboxInstance{UpstreamID: id, Status: "running", VCPUs: req.VCPUs, MemoryMiB: req.MemoryMiB, Image: answer.Sandbox.Image}, nil
}

func (e railwaySandboxEngine) get(ctx context.Context, a *SandboxAdapter, upstreamID string) (*providers.SandboxStatus, error) {
	box, err := e.read(ctx, a, upstreamID)
	if err != nil {
		return nil, err
	}
	out := &providers.SandboxStatus{Status: normalizeSandboxStatus(box.Status)}
	if box.FailureReason != "" {
		out.Err = &box.FailureReason
	}
	return out, nil
}

// run executes a command, with stdin when given.
func (railwaySandboxEngine) run(ctx context.Context, a *SandboxAdapter, id string, req providers.SandboxExecRequest, stdin string) (*providers.SandboxExecResult, bool, error) {
	var session struct {
		Token   string `json:"token"`
		BaseURL string `json:"baseUrl"`
	}
	err := a.send(ctx, http.MethodPost, "/api/v1/shell-sessions", map[string]any{
		"environmentId": a.option("environmentId"), "instanceId": id, "kind": "sandbox", "scope": "shell",
	}, &session, 20*time.Second)
	if err != nil {
		return nil, false, err
	}
	if session.Token == "" || session.BaseURL == "" {
		return nil, false, sandboxBadAnswer(a, "session")
	}
	body := map[string]any{
		"command": req.Command, "wait": true, "maxOutputBytes": railwayMaxOutput,
		"timeoutSec": int(math.Ceil(req.Timeout.Seconds())),
	}
	if req.Cwd != "" {
		body["cwd"] = req.Cwd
	}
	if len(req.Env) > 0 {
		body["env"] = req.Env
	}
	if stdin != "" {
		body["stdin"] = stdin
	}
	call := providers.Request{Method: http.MethodPost, JSON: body}
	endpoint := strings.TrimRight(session.BaseURL, "/") + "/http/exec"
	for {
		call.Headers = http.Header{"Authorization": {"Bearer " + session.Token}}
		body, err := a.openAt(ctx, endpoint, call, req.Timeout+5*time.Second)
		raw, err := sandboxFile(body, err)
		if err != nil {
			return nil, false, err
		}
		var answer struct {
			SessionName string `json:"sessionName"`
			Running     bool   `json:"running"`
			ExitCode    *int   `json:"exitCode"`
			Stdout      string `json:"stdout"`
			Stderr      string `json:"stderr"`
			Truncated   bool   `json:"truncated"`
			TimedOut    bool   `json:"timedOut"`
		}
		if json.Unmarshal(raw, &answer) != nil {
			return nil, false, sandboxBadAnswer(a, "command")
		}
		if answer.Running && answer.SessionName != "" {
			// The call answers after a minute at most; the rest is polled.
			call = providers.Request{Method: http.MethodGet}
			endpoint = strings.TrimRight(session.BaseURL, "/") + "/http/exec/" + url.PathEscape(answer.SessionName) + "?wait=true"
			continue
		}
		result := &providers.SandboxExecResult{ExitCode: -1, Stdout: answer.Stdout, Stderr: answer.Stderr, TimedOut: answer.TimedOut}
		if answer.ExitCode != nil {
			result.ExitCode = *answer.ExitCode
		}
		return result, answer.Truncated, nil
	}
}

func (e railwaySandboxEngine) exec(ctx context.Context, a *SandboxAdapter, upstreamID string, req providers.SandboxExecRequest) (*providers.SandboxExecResult, error) {
	result, _, err := e.run(ctx, a, upstreamID, req, "")
	return result, err
}

func (e railwaySandboxEngine) readFile(ctx context.Context, a *SandboxAdapter, upstreamID, file string) ([]byte, error) {
	result, truncated, err := e.run(ctx, a, upstreamID, providers.SandboxExecRequest{Command: "base64 < " + sandboxQuote(file), Timeout: time.Minute}, "")
	if truncated {
		return nil, providers.NewError(providers.KindBadRequest, a.def.Label+" cannot return files this large.", providers.ErrorOptions{})
	}
	return sandboxDecoded(a, result, err)
}

func (e railwaySandboxEngine) writeFile(ctx context.Context, a *SandboxAdapter, upstreamID, file string, data []byte) error {
	command := "base64 -d > " + sandboxQuote(file)
	if len(data) == 0 {
		command = ": > " + sandboxQuote(file)
	}
	result, _, err := e.run(ctx, a, upstreamID, providers.SandboxExecRequest{Command: command, Timeout: time.Minute}, base64.StdEncoding.EncodeToString(data))
	return sandboxWrote(result, err)
}

func (e railwaySandboxEngine) delete(ctx context.Context, a *SandboxAdapter, upstreamID string) error {
	var ignored json.RawMessage
	return sandboxIgnoreGone(e.query(ctx, a, `mutation($e:String!,$id:String!){sandboxDestroy(environmentId:$e,id:$id){id}}`,
		map[string]any{"e": a.option("environmentId"), "id": upstreamID}, &ignored, 20*time.Second))
}

// usage reads the unused credit of the workspace the environment belongs to.
func (e railwaySandboxEngine) usage(ctx context.Context, a *SandboxAdapter) (*providers.SandboxLiveUsage, error) {
	var environment struct {
		Environment struct {
			ProjectID string `json:"projectId"`
		} `json:"environment"`
	}
	if err := e.query(ctx, a, `query($e:String!){environment(id:$e){projectId}}`, map[string]any{"e": a.option("environmentId")}, &environment, 15*time.Second); err != nil {
		return nil, err
	}
	var project struct {
		Project struct {
			Workspace struct {
				Customer struct {
					Credit *float64 `json:"creditBalance"`
				} `json:"customer"`
			} `json:"workspace"`
		} `json:"project"`
	}
	err := e.query(ctx, a, `query($p:String!){project(id:$p){workspace{customer{creditBalance}}}}`, map[string]any{"p": environment.Environment.ProjectID}, &project, 15*time.Second)
	if err != nil || project.Project.Workspace.Customer.Credit == nil {
		return nil, err
	}
	return &providers.SandboxLiveUsage{RemainingUSD: project.Project.Workspace.Customer.Credit}, nil
}
