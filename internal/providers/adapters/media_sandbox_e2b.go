package adapters

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/NeoLabs-Systems/neorouter/internal/providers"
)

// e2bSandboxEngine speaks E2B's REST API and the agent ("envd") inside each
// sandbox, which runs commands over Connect streams. Novita is built on the
// same agent.
type e2bSandboxEngine struct{ novita bool }

const (
	// e2bLifetime is how long a sandbox lives without being extended, in
	// seconds: the longest the free plan allows. E2B has no idle timeout, so
	// NeoRouter stops idle ones and extends busy ones.
	e2bLifetime     = 3600
	e2bExtendBefore = 30 * time.Minute
	e2bEnvdPort     = "49983"
	e2bUser         = "user"

	novitaBalance = "https://api.novita.ai/openapi/v1/billing/balance/detail"
)

type e2bSandbox struct {
	SandboxID    string    `json:"sandboxID"`
	TemplateID   string    `json:"templateID"`
	Domain       string    `json:"domain"`
	State        string    `json:"state"`
	CPUCount     float64   `json:"cpuCount"`
	MemoryMB     int       `json:"memoryMB"`
	EnvdToken    string    `json:"envdAccessToken"`
	TrafficToken string    `json:"trafficAccessToken"`
	EndAt        time.Time `json:"endAt"`
}

func e2bPath(id string) string { return "/sandboxes/" + url.PathEscape(id) }

func (e2bSandboxEngine) validate(ctx context.Context, a *SandboxAdapter) error {
	return a.send(ctx, http.MethodGet, "/v2/sandboxes?limit=1", nil, nil, 20*time.Second)
}

func (e e2bSandboxEngine) create(ctx context.Context, a *SandboxAdapter, req providers.SandboxCreateRequest) (*providers.SandboxInstance, error) {
	payload := map[string]any{"templateID": firstNonEmptyStr(req.Image, "base"), "timeout": e2bLifetime}
	if len(req.Env) > 0 {
		payload["envVars"] = req.Env
	}
	endpoint := "/v2/sandboxes"
	if e.novita {
		endpoint = "/sandboxes"
	}
	var box e2bSandbox
	if err := a.send(ctx, http.MethodPost, endpoint, payload, &box, time.Minute); err != nil {
		return nil, err
	}
	if box.SandboxID == "" {
		return nil, sandboxBadAnswer(a, "sandbox")
	}
	return &providers.SandboxInstance{UpstreamID: box.SandboxID, Status: "running", VCPUs: box.CPUCount, MemoryMiB: box.MemoryMB, Image: box.TemplateID}, nil
}

func (e2bSandboxEngine) read(ctx context.Context, a *SandboxAdapter, id string) (box e2bSandbox, err error) {
	err = a.send(ctx, http.MethodGet, e2bPath(id), nil, &box, 20*time.Second)
	return box, err
}

func (e e2bSandboxEngine) get(ctx context.Context, a *SandboxAdapter, upstreamID string) (*providers.SandboxStatus, error) {
	box, err := e.read(ctx, a, upstreamID)
	if err != nil {
		return nil, err
	}
	return &providers.SandboxStatus{Status: normalizeSandboxStatus(box.State)}, nil
}

// envd is the address and the credentials of the agent inside a sandbox.
func (e e2bSandboxEngine) envd(ctx context.Context, a *SandboxAdapter, id string) (string, http.Header, error) {
	box, err := e.read(ctx, a, id)
	if err != nil {
		return "", nil, err
	}
	if !box.EndAt.IsZero() && time.Until(box.EndAt) < e2bExtendBefore {
		// Refused past the plan's limit; the command may still finish in time.
		_ = a.send(ctx, http.MethodPost, e2bPath(id)+"/timeout", map[string]any{"timeout": e2bLifetime}, nil, 10*time.Second)
	}
	headers := http.Header{}
	headers.Set("Authorization", "Basic "+base64.StdEncoding.EncodeToString([]byte(e2bUser+":")))
	if box.EnvdToken != "" {
		headers.Set("X-Access-Token", box.EnvdToken)
	}
	domain := firstNonEmptyStr(box.Domain, "e2b.app")
	if e.novita {
		domain = firstNonEmptyStr(box.Domain, "us-phx-1.sandbox.novita.ai")
		headers.Set("Novita-Sandbox-Id", id)
		headers.Set("Novita-Sandbox-Port", e2bEnvdPort)
		if box.TrafficToken != "" {
			headers.Set("E2B-Traffic-Access-Token", box.TrafficToken)
		}
	}
	return e2bEnvdURL(id, domain), headers, nil
}

// e2bEnvdURL is replaced by tests.
var e2bEnvdURL = func(id, domain string) string { return "https://" + e2bEnvdPort + "-" + id + "." + domain }

func (e e2bSandboxEngine) exec(ctx context.Context, a *SandboxAdapter, upstreamID string, req providers.SandboxExecRequest) (*providers.SandboxExecResult, error) {
	base, headers, err := e.envd(ctx, a, upstreamID)
	if err != nil {
		return nil, err
	}
	process := map[string]any{"cmd": "/bin/bash", "args": []string{"-l", "-c", req.Command}}
	if req.Cwd != "" {
		process["cwd"] = req.Cwd
	}
	if len(req.Env) > 0 {
		process["envs"] = req.Env
	}
	message, err := json.Marshal(map[string]any{"process": process, "stdin": false})
	if err != nil {
		return nil, err
	}
	headers.Set("Connect-Protocol-Version", "1")
	headers.Set("Connect-Timeout-Ms", strconv.FormatInt(req.Timeout.Milliseconds(), 10))
	stream, err := a.openAt(ctx, base+"/process.Process/Start", providers.Request{
		Method: http.MethodPost, Headers: headers, Body: connectMessage(message),
		ContentType: "application/connect+json", Streaming: true,
	}, 0)
	if err != nil {
		return nil, err
	}
	defer stream.Close()
	var output sandboxOutput
	for {
		last, raw, err := connectRead(stream)
		if err != nil {
			return nil, err
		}
		var frame struct {
			Error *struct {
				Code    string `json:"code"`
				Message string `json:"message"`
			} `json:"error"`
			Event struct {
				Data *struct {
					Stdout []byte `json:"stdout"`
					Stderr []byte `json:"stderr"`
				} `json:"data"`
				End *struct {
					// Left out when it is 0.
					ExitCode int    `json:"exitCode"`
					Error    string `json:"error"`
				} `json:"end"`
			} `json:"event"`
		}
		if err := json.Unmarshal(raw, &frame); err != nil {
			return nil, sandboxBadAnswer(a, "command")
		}
		switch {
		case frame.Error != nil:
			kind := providers.KindServer
			if frame.Error.Code == "deadline_exceeded" {
				kind = providers.KindTimeout
			}
			return nil, providers.NewError(kind, firstNonEmptyStr(frame.Error.Message, frame.Error.Code), providers.ErrorOptions{})
		case last:
			return nil, sandboxBadAnswer(a, "command")
		case frame.Event.Data != nil:
			output.add(false, frame.Event.Data.Stdout)
			output.add(true, frame.Event.Data.Stderr)
		case frame.Event.End != nil:
			return output.result(frame.Event.End.ExitCode), nil
		}
	}
}

func (e e2bSandboxEngine) filesAt(ctx context.Context, a *SandboxAdapter, id, file string) (string, http.Header, error) {
	base, headers, err := e.envd(ctx, a, id)
	return base + "/files?username=" + e2bUser + "&path=" + url.QueryEscape(file), headers, err
}

func (e e2bSandboxEngine) readFile(ctx context.Context, a *SandboxAdapter, upstreamID, file string) ([]byte, error) {
	endpoint, headers, err := e.filesAt(ctx, a, upstreamID, file)
	if err != nil {
		return nil, err
	}
	return sandboxFile(a.openAt(ctx, endpoint, providers.Request{Method: http.MethodGet, Headers: headers}, time.Minute))
}

func (e e2bSandboxEngine) writeFile(ctx context.Context, a *SandboxAdapter, upstreamID, file string, data []byte) error {
	endpoint, headers, err := e.filesAt(ctx, a, upstreamID, file)
	if err != nil {
		return err
	}
	upload, err := sandboxForm(http.MethodPost, file, data)
	if err != nil {
		return err
	}
	upload.Headers = headers
	return sandboxDone(a.openAt(ctx, endpoint, upload, time.Minute))
}

func (e2bSandboxEngine) delete(ctx context.Context, a *SandboxAdapter, upstreamID string) error {
	return sandboxRemove(ctx, a, e2bPath(upstreamID))
}

// usage is Novita's account balance; E2B publishes none.
func (e e2bSandboxEngine) usage(ctx context.Context, a *SandboxAdapter) (*providers.SandboxLiveUsage, error) {
	if !e.novita {
		return nil, nil
	}
	body, err := a.openAt(ctx, novitaBalance, providers.Request{
		Method: http.MethodGet, Headers: http.Header{"Authorization": {"Bearer " + a.secret}},
	}, 15*time.Second)
	raw, err := sandboxFile(body, err)
	if err != nil {
		return nil, err
	}
	var balance struct {
		Available json.Number `json:"availableBalance"`
	}
	if err := json.Unmarshal(raw, &balance); err != nil {
		return nil, sandboxBadAnswer(a, "balance")
	}
	units, err := balance.Available.Float64()
	if err != nil {
		return nil, sandboxBadAnswer(a, "balance")
	}
	// Amounts are in 1/10000 USD.
	remaining := units / 10000
	return &providers.SandboxLiveUsage{RemainingUSD: &remaining}, nil
}

// connectMessage frames one message of a Connect stream: a flag byte, the
// length and the JSON.
func connectMessage(message []byte) io.Reader {
	framed := make([]byte, 5, 5+len(message))
	binary.BigEndian.PutUint32(framed[1:], uint32(len(message)))
	return bytes.NewReader(append(framed, message...))
}

// connectRead reads one message; last marks the one that ends the stream.
func connectRead(stream io.Reader) (last bool, message []byte, err error) {
	var head [5]byte
	if _, err := io.ReadFull(stream, head[:]); err != nil {
		return false, nil, providers.FromNetwork(err)
	}
	size := binary.BigEndian.Uint32(head[1:])
	if size > 32<<20 {
		return false, nil, providers.NewError(providers.KindInvalidOutput, "The sandbox sent an oversized message.", providers.ErrorOptions{})
	}
	message = make([]byte, size)
	if _, err := io.ReadFull(stream, message); err != nil {
		return false, nil, providers.FromNetwork(err)
	}
	return head[0]&2 != 0, message, nil
}
