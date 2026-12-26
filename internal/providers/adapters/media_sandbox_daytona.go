package adapters

import (
	"context"
	"math"
	"net/http"
	"net/url"
	"time"

	"github.com/NeoLabs-Systems/neorouter/internal/providers"
)

// daytonaSandboxEngine speaks Daytona's REST API (https://app.daytona.io/api)
// and the toolbox inside each sandbox.
type daytonaSandboxEngine struct{}

const (
	daytonaToolbox = "https://proxy.app.daytona.io/toolbox"
	daytonaBilling = "https://billing.app.daytona.io"
)

// daytonaSnapshots are the ready-made sizes, smallest first. A size cannot be
// set together with a snapshot.
var daytonaSnapshots = []struct {
	name      string
	vcpus     float64
	memoryMiB int
}{{"daytona-small", 1, 1024}, {"daytona-medium", 2, 4096}, {"daytona-large", 4, 8192}}

type daytonaSandbox struct {
	ID              string  `json:"id"`
	State           string  `json:"state"`
	ErrorReason     string  `json:"errorReason"`
	CPU             float64 `json:"cpu"`
	Memory          float64 `json:"memory"` // GiB
	ToolboxProxyURL string  `json:"toolboxProxyUrl"`
}

func (daytonaSandboxEngine) validate(ctx context.Context, a *SandboxAdapter) error {
	return a.send(ctx, http.MethodGet, "/api-keys/current", nil, nil, 20*time.Second)
}

func (daytonaSandboxEngine) read(ctx context.Context, a *SandboxAdapter, id string) (box daytonaSandbox, err error) {
	err = a.send(ctx, http.MethodGet, "/sandbox/"+url.PathEscape(id), nil, &box, 20*time.Second)
	return box, err
}

func (e daytonaSandboxEngine) create(ctx context.Context, a *SandboxAdapter, req providers.SandboxCreateRequest) (*providers.SandboxInstance, error) {
	payload := map[string]any{}
	image := req.Image
	if image != "" {
		payload["buildInfo"] = map[string]any{"dockerfileContent": "FROM " + image + "\n"}
		payload["cpu"] = int(math.Ceil(req.VCPUs))
		payload["memory"] = int(math.Ceil(float64(req.MemoryMiB) / 1024))
	} else {
		image = daytonaSnapshots[len(daytonaSnapshots)-1].name
		for _, size := range daytonaSnapshots {
			if req.VCPUs <= size.vcpus && req.MemoryMiB <= size.memoryMiB {
				image = size.name
				break
			}
		}
		payload["snapshot"] = image
	}
	if req.IdleTimeoutSec > 0 {
		payload["autoStopInterval"] = int(math.Ceil(float64(req.IdleTimeoutSec) / 60))
	}
	if len(req.Env) > 0 {
		payload["env"] = req.Env
	}
	var box daytonaSandbox
	if err := a.send(ctx, http.MethodPost, "/sandbox", payload, &box, time.Minute); err != nil {
		return nil, err
	}
	id := box.ID
	if id == "" {
		return nil, sandboxBadAnswer(a, "sandbox")
	}
	err := sandboxWait(ctx, 2*time.Minute, func(ctx context.Context) (done bool, err error) {
		switch box.State {
		case "started":
			return true, nil
		case "error", "build_failed":
			return false, providers.NewError(providers.KindServer, firstNonEmptyStr(box.ErrorReason, a.def.Label+" could not start the sandbox."), providers.ErrorOptions{})
		}
		box, err = e.read(ctx, a, id)
		return box.State == "started", err
	})
	if err != nil {
		sandboxDiscard(ctx, a, e, id)
		return nil, err
	}
	return &providers.SandboxInstance{UpstreamID: id, Status: "running", VCPUs: box.CPU, MemoryMiB: int(box.Memory * 1024), Image: image}, nil
}

func (e daytonaSandboxEngine) get(ctx context.Context, a *SandboxAdapter, upstreamID string) (*providers.SandboxStatus, error) {
	box, err := e.read(ctx, a, upstreamID)
	if err != nil {
		return nil, err
	}
	out := &providers.SandboxStatus{Status: normalizeSandboxStatus(box.State)}
	if box.ErrorReason != "" {
		out.Err = &box.ErrorReason
	}
	return out, nil
}

// toolbox is the address of one sandbox's own API. A self-hosted Daytona
// names its proxy in the sandbox itself.
func (e daytonaSandboxEngine) toolbox(ctx context.Context, a *SandboxAdapter, id, suffix string) (string, error) {
	base := daytonaToolbox
	if a.baseURL != a.def.BaseURL {
		box, err := e.read(ctx, a, id)
		if err != nil {
			return "", err
		}
		base = firstNonEmptyStr(box.ToolboxProxyURL, base)
	}
	return base + "/" + url.PathEscape(id) + suffix, nil
}

func (e daytonaSandboxEngine) exec(ctx context.Context, a *SandboxAdapter, upstreamID string, req providers.SandboxExecRequest) (*providers.SandboxExecResult, error) {
	endpoint, err := e.toolbox(ctx, a, upstreamID, "/process/execute")
	if err != nil {
		return nil, err
	}
	body := map[string]any{"command": "sh -c " + sandboxQuote(req.Command), "timeout": int(math.Ceil(req.Timeout.Seconds()))}
	if req.Cwd != "" {
		body["cwd"] = req.Cwd
	}
	if len(req.Env) > 0 {
		body["envs"] = req.Env
	}
	// Daytona merges stderr into result.
	var answer struct {
		ExitCode int    `json:"exitCode"`
		Result   string `json:"result"`
	}
	if err := a.send(ctx, http.MethodPost, endpoint, body, &answer, req.Timeout+5*time.Second); err != nil {
		return nil, err
	}
	return &providers.SandboxExecResult{ExitCode: answer.ExitCode, Stdout: answer.Result}, nil
}

func (e daytonaSandboxEngine) readFile(ctx context.Context, a *SandboxAdapter, upstreamID, file string) ([]byte, error) {
	endpoint, err := e.toolbox(ctx, a, upstreamID, "/files/download?path="+url.QueryEscape(file))
	if err != nil {
		return nil, err
	}
	return sandboxFile(a.open(ctx, endpoint, providers.Request{Method: http.MethodGet}, time.Minute))
}

func (e daytonaSandboxEngine) writeFile(ctx context.Context, a *SandboxAdapter, upstreamID, file string, data []byte) error {
	endpoint, err := e.toolbox(ctx, a, upstreamID, "/files/upload-v2?path="+url.QueryEscape(file))
	if err != nil {
		return err
	}
	upload, err := sandboxForm(http.MethodPost, file, data)
	if err != nil {
		return err
	}
	return sandboxDone(a.open(ctx, endpoint, upload, time.Minute))
}

func (daytonaSandboxEngine) delete(ctx context.Context, a *SandboxAdapter, upstreamID string) error {
	return sandboxRemove(ctx, a, "/sandbox/"+url.PathEscape(upstreamID))
}

// usage reads the organization's wallet. It needs a key that may read billing.
func (daytonaSandboxEngine) usage(ctx context.Context, a *SandboxAdapter) (*providers.SandboxLiveUsage, error) {
	if a.baseURL != a.def.BaseURL {
		return nil, nil
	}
	var key struct {
		OrganizationID string `json:"organizationId"`
	}
	if err := a.send(ctx, http.MethodGet, "/api-keys/current", nil, &key, 15*time.Second); err != nil || key.OrganizationID == "" {
		return nil, err
	}
	var wallet struct {
		Ongoing *float64 `json:"ongoingBalanceCents"`
		Balance *float64 `json:"balanceCents"`
	}
	if err := a.send(ctx, http.MethodGet, daytonaBilling+"/organization/"+url.PathEscape(key.OrganizationID)+"/wallet", nil, &wallet, 15*time.Second); err != nil {
		return nil, err
	}
	cents := wallet.Ongoing
	if cents == nil {
		cents = wallet.Balance
	}
	if cents == nil {
		return nil, nil
	}
	remaining := *cents / 100
	return &providers.SandboxLiveUsage{RemainingUSD: &remaining}, nil
}
