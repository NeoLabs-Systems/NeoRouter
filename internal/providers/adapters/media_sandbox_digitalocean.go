package adapters

import (
	"context"
	"encoding/json"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/NeoLabs-Systems/neorouter/internal/providers"
)

// digitaloceanSandboxEngine speaks DigitalOcean's sandbox API.
type digitaloceanSandboxEngine struct{}

type digitaloceanSandbox struct {
	Sandbox struct {
		ID    string `json:"sandbox_id"`
		State string `json:"state"`
	} `json:"sandbox"`
}

func digitaloceanPath(id, suffix string) string {
	return "/v2/sandboxes/" + url.PathEscape(id) + suffix
}

func (digitaloceanSandboxEngine) validate(ctx context.Context, a *SandboxAdapter) error {
	return a.send(ctx, http.MethodGet, "/v2/sandboxes?page_size=1", nil, nil, 20*time.Second)
}

func (e digitaloceanSandboxEngine) create(ctx context.Context, a *SandboxAdapter, req providers.SandboxCreateRequest) (*providers.SandboxInstance, error) {
	if err := sandboxRefuse(a, req, true, false); err != nil {
		return nil, err
	}
	// The one size and template the API documents.
	payload := map[string]any{"template": "base", "size_slug": "mars-2vcpu-4gb"}
	if len(req.Env) > 0 {
		payload["env_vars"] = req.Env
	}
	var box digitaloceanSandbox
	if err := a.send(ctx, http.MethodPost, "/v2/sandboxes", payload, &box, time.Minute); err != nil {
		return nil, err
	}
	id := box.Sandbox.ID
	if id == "" {
		return nil, sandboxBadAnswer(a, "sandbox")
	}
	err := sandboxWait(ctx, 2*time.Minute, func(ctx context.Context) (bool, error) {
		if box.Sandbox.State == "SANDBOX_STATE_RUNNING" {
			return true, nil
		}
		err := a.send(ctx, http.MethodGet, digitaloceanPath(id, ""), nil, &box, 20*time.Second)
		return box.Sandbox.State == "SANDBOX_STATE_RUNNING", err
	})
	if err != nil {
		sandboxDiscard(ctx, a, e, id)
		return nil, err
	}
	return &providers.SandboxInstance{UpstreamID: id, Status: "running", VCPUs: 2, MemoryMiB: 4096}, nil
}

func (digitaloceanSandboxEngine) get(ctx context.Context, a *SandboxAdapter, upstreamID string) (*providers.SandboxStatus, error) {
	var box digitaloceanSandbox
	if err := a.send(ctx, http.MethodGet, digitaloceanPath(upstreamID, ""), nil, &box, 20*time.Second); err != nil {
		return nil, err
	}
	return &providers.SandboxStatus{Status: normalizeSandboxStatus(box.Sandbox.State)}, nil
}

// run executes a command and collects its raw output.
func (digitaloceanSandboxEngine) run(ctx context.Context, a *SandboxAdapter, id string, req providers.SandboxExecRequest, stdin []byte) (*sandboxOutput, *providers.SandboxExecResult, error) {
	body := map[string]any{
		"argv":            []string{"sh", "-c", req.Command},
		"timeout_seconds": strconv.Itoa(int(math.Ceil(req.Timeout.Seconds()))),
	}
	if req.Cwd != "" {
		body["workdir"] = req.Cwd
	}
	if len(req.Env) > 0 {
		body["env_vars"] = req.Env
	}
	if len(stdin) > 0 {
		body["stdin"] = stdin
	}
	stream, err := a.open(ctx, digitaloceanPath(id, "/exec"), providers.Request{Method: http.MethodPost, JSON: body, Streaming: true}, 0)
	if err != nil {
		return nil, nil, err
	}
	defer stream.Close()
	output := &sandboxOutput{}
	code, timedOut := 0, false
	err = sandboxEvents(stream, func(raw []byte) (bool, error) {
		var event struct {
			Result struct {
				Stdout []byte `json:"stdout"`
				Stderr []byte `json:"stderr"`
				Exit   *struct {
					ExitCode int  `json:"exit_code"`
					TimedOut bool `json:"timed_out"`
				} `json:"exit"`
			} `json:"result"`
			Error *struct {
				Message string `json:"message"`
			} `json:"error"`
		}
		if err := json.Unmarshal(raw, &event); err != nil {
			return false, sandboxBadAnswer(a, "command")
		}
		if event.Error != nil {
			return false, providers.NewError(providers.KindServer, firstNonEmptyStr(event.Error.Message, "The command failed."), providers.ErrorOptions{})
		}
		output.add(false, event.Result.Stdout)
		output.add(true, event.Result.Stderr)
		if exit := event.Result.Exit; exit != nil {
			code, timedOut = exit.ExitCode, exit.TimedOut
			return true, nil
		}
		return false, nil
	})
	if err != nil {
		return nil, nil, err
	}
	result := output.result(code)
	result.TimedOut = timedOut
	return output, result, nil
}

func (e digitaloceanSandboxEngine) exec(ctx context.Context, a *SandboxAdapter, upstreamID string, req providers.SandboxExecRequest) (*providers.SandboxExecResult, error) {
	_, result, err := e.run(ctx, a, upstreamID, req, nil)
	return result, err
}

// Files go through commands: the file API stages them on another host first.
func (e digitaloceanSandboxEngine) readFile(ctx context.Context, a *SandboxAdapter, upstreamID, file string) ([]byte, error) {
	size := strconv.Itoa(sandboxMaxOutput)
	output, result, err := e.run(ctx, a, upstreamID, providers.SandboxExecRequest{
		Command: "f=" + sandboxQuote(file) + `; [ "$(wc -c < "$f")" -le ` + size + ` ] || { echo "The file is too large to read." >&2; exit 1; }; cat "$f"`,
		Timeout: time.Minute,
	}, nil)
	if err != nil {
		return nil, err
	}
	if result.ExitCode != 0 {
		return nil, providers.NewError(providers.KindNotFound, firstNonEmptyStr(result.Stderr, "The file could not be read."), providers.ErrorOptions{})
	}
	return output.stdout.Bytes(), nil
}

func (e digitaloceanSandboxEngine) writeFile(ctx context.Context, a *SandboxAdapter, upstreamID, file string, data []byte) error {
	command := "cat > " + sandboxQuote(file)
	if len(data) == 0 {
		command = ": > " + sandboxQuote(file)
	}
	_, result, err := e.run(ctx, a, upstreamID, providers.SandboxExecRequest{Command: command, Timeout: time.Minute}, data)
	return sandboxWrote(result, err)
}

func (digitaloceanSandboxEngine) delete(ctx context.Context, a *SandboxAdapter, upstreamID string) error {
	return sandboxRemove(ctx, a, digitaloceanPath(upstreamID, ""))
}

// usage adds the prepaid balance and the trial credit. It needs a token that
// may read billing.
func (digitaloceanSandboxEngine) usage(ctx context.Context, a *SandboxAdapter) (*providers.SandboxLiveUsage, error) {
	var wallets struct {
		Prepaid string `json:"account_prepaid_balance"`
		Trial   struct {
			Balance string `json:"balance"`
		} `json:"trial_credit"`
	}
	if err := a.send(ctx, http.MethodGet, "/v2/billing/my/wallets", nil, &wallets, 15*time.Second); err != nil {
		return nil, err
	}
	prepaid, prepaidErr := strconv.ParseFloat(wallets.Prepaid, 64)
	trial, trialErr := strconv.ParseFloat(wallets.Trial.Balance, 64)
	if prepaidErr != nil && trialErr != nil {
		return nil, nil
	}
	remaining := prepaid + trial
	return &providers.SandboxLiveUsage{RemainingUSD: &remaining}, nil
}
