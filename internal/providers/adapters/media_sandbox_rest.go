package adapters

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"io"
	"math"
	"net/http"
	"net/url"
	"path"
	"strconv"
	"strings"
	"time"

	"github.com/NeoLabs-Systems/neorouter/internal/providers"
)

// restSandboxEngine runs the providers whose API is plain REST: create, read,
// run a command and wait for it, move one file. Each entry of restSandboxes
// says how one provider names those things.
type restSandboxEngine struct {
	// check is a cheap authenticated read; root creates, and root/{id} reads
	// and deletes.
	check, root string
	// start is the body of a create call, sent to startPath or else to root.
	// Empty values are left out of every body.
	startPath string
	start     func(req providers.SandboxCreateRequest) map[string]any
	// noImage and noEnv mark what a create cannot be told.
	noImage, noEnv bool
	// id and box are where the create answer has the sandbox's id and the
	// sandbox itself, and readBox where a read has it.
	id, box, readBox string
	// idempotent creates and deletes require a key of their own; confirm is
	// the header a delete must repeat the id in.
	idempotent bool
	confirm    string
	// command is the suffix of the command call, run its body. shell is set when
	// that body has no field for the directory and the variables.
	command string
	run     func(req providers.SandboxExecRequest) map[string]any
	shell   bool
	result  string
	read    func(ctx context.Context, a *SandboxAdapter, base, file string, headers http.Header) ([]byte, error)
	write   func(file string, data []byte) (suffix string, req providers.Request, err error)
	// host is set when commands and files go to an address of the sandbox's
	// own, with its own credentials.
	host func(ctx context.Context, a *SandboxAdapter, id string) (string, http.Header, error)
	// usagePath and balance read what is left on the account.
	usagePath string
	balance   func(answer any) *providers.SandboxLiveUsage
}

// restLifetime stops a sandbox NeoRouter failed to stop.
const restLifetime = 9 * time.Hour

var restSandboxes = map[string]restSandboxEngine{
	// https://createos.sh/docs/Sandbox/REST-API/Overview.md
	"createos": {
		check: "/v1/whoami", root: "/v1/sandboxes", id: "data.id", box: "data", readBox: "data", noImage: true,
		start: func(req providers.SandboxCreateRequest) map[string]any {
			return map[string]any{
				"shape": "s-1vcpu-1gb", "rootfs": "devbox:1", "name": sandboxName(),
				"timeout_minutes": int(restLifetime.Minutes()), "envs": req.Env,
			}
		},
		command: "/exec", shell: true, result: "data.result",
		run: func(req providers.SandboxExecRequest) map[string]any {
			return map[string]any{"cmd": "/bin/sh", "args": []string{"-c", req.Command}}
		},
		read: restRead("/files?path="), write: restWrite(http.MethodPut, "/files?path="),
	},
	// https://api.instabox.sh/v1/openapi.json
	"instabox": {
		check: "/v1/me", root: "/v1/machines", id: "machineId", noImage: true,
		idempotent: true, confirm: "X-Confirm-Delete",
		// Sizes depend on the plan, and the default one always exists.
		start: func(req providers.SandboxCreateRequest) map[string]any {
			return map[string]any{"name": sandboxName(), "env": req.Env, "deleteAfterSeconds": int(restLifetime.Seconds())}
		},
		command: "/exec",
		run: func(req providers.SandboxExecRequest) map[string]any {
			return map[string]any{"cmd": req.Command, "cwd": req.Cwd, "envs": req.Env, "timeoutSeconds": restSeconds(req)}
		},
		read: restRead("/files/content?path="), write: restWrite(http.MethodPut, "/files?path="),
		usagePath: "/v1/usage",
		balance: func(answer any) *providers.SandboxLiveUsage {
			// The month's allowance, then the credits.
			return restBalance(1, answer, "cost.periodEnd", "cost.creditRemainingUSD", "cost.creditsUSD")
		},
	},
	// https://api.briq.cloud/v1/openapi.json
	"briq": {
		check: "/v1/quota", root: "/v1/briqs", id: "briqs.0.id", box: "briqs.0", readBox: "briq",
		start: func(req providers.SandboxCreateRequest) map[string]any {
			if req.Image == "" {
				return map[string]any{"recipe": "sandbox", "env": req.Env, "wait": true}
			}
			return map[string]any{"wait": true, "spec": map[string]any{
				"name": sandboxName(), "image": req.Image, "env": req.Env,
				"cmd": []string{"sleep", "infinity"}, "ttl": "9h",
			}}
		},
		command: "/exec", shell: true,
		run: func(req providers.SandboxExecRequest) map[string]any {
			return map[string]any{"cmd": []string{"sh", "-c", req.Command}, "timeoutMs": req.Timeout.Milliseconds()}
		},
		read: restRead("/files/raw?path="), write: restWrite(http.MethodPut, "/files?path="),
		usagePath: "/v1/quota",
		balance: func(answer any) *providers.SandboxLiveUsage {
			return restBalance(100, answer, "", "creditBalanceCents")
		},
	},
	// https://boat.dev/openapi.yaml
	"boat": {
		check: "/me", root: "/sandboxes", id: "sandbox.id", box: "sandbox", readBox: "sandbox", noImage: true,
		confirm: "X-Ascii-Confirm-Delete",
		start: func(req providers.SandboxCreateRequest) map[string]any {
			return map[string]any{"name": sandboxName(), "ttlSeconds": int(restLifetime.Seconds()), "env": req.Env}
		},
		// cwd only takes a relative path.
		command: "/commands", shell: true,
		run: func(req providers.SandboxExecRequest) map[string]any {
			return map[string]any{"command": req.Command, "timeoutSeconds": restSeconds(req)}
		},
		read: func(ctx context.Context, a *SandboxAdapter, base, file string, _ http.Header) ([]byte, error) {
			var answer struct {
				Content []byte `json:"content"`
			}
			err := a.send(ctx, http.MethodGet, base+"/files?encoding=base64&path="+url.QueryEscape(file), nil, &answer, time.Minute)
			return answer.Content, err
		},
		write: func(file string, data []byte) (string, providers.Request, error) {
			return "/files", providers.Request{Method: http.MethodPut, JSON: map[string]any{
				"path": file, "content": base64.StdEncoding.EncodeToString(data), "encoding": "base64",
			}}, nil
		},
		usagePath: "/limits",
		balance: func(answer any) *providers.SandboxLiveUsage {
			live := restBalance(1, answer, "planIncluded.periodEnd", "wallet.balanceDollars")
			hours, price := restNumber(restAt(answer, "planIncluded.vmHoursRemaining")), restNumber(restAt(answer, "overagePrices.vmHourDollars"))
			if live != nil && hours != nil && price != nil {
				*live.RemainingUSD += *hours * *price
			}
			return live
		},
	},
	// https://api.withruntime.com/v2/openapi.json
	"runtime": {
		check: "/v2/me", root: "/v2/sandboxes", id: "id",
		start: func(req providers.SandboxCreateRequest) map[string]any {
			body := map[string]any{"name": sandboxName(), "env": req.Env, "deleteAfterSeconds": int(restLifetime.Seconds())}
			if req.VCPUs > 0 && req.MemoryMiB > 0 {
				body["vcpu"] = int(math.Ceil(req.VCPUs))
				body["memoryGB"] = math.Ceil(float64(req.MemoryMiB) / 1024)
			}
			body["image"] = req.Image
			return body
		},
		command: ":exec",
		run: func(req providers.SandboxExecRequest) map[string]any {
			return map[string]any{"cmd": req.Command, "env": req.Env, "timeoutSeconds": restSeconds(req), "cwd": req.Cwd}
		},
		read: restRead("/files?path="), write: restWrite(http.MethodPut, "/files?path="),
		usagePath: "/v2/usage",
		balance: func(answer any) *providers.SandboxLiveUsage {
			return restBalance(1, answer, "", "available")
		},
	},
	// https://docs.tangle.tools/sandbox/api-reference/runtime
	"tangle": {
		check: "/v1/me", root: "/v1/sandboxes", id: "id", noImage: true,
		start: func(req providers.SandboxCreateRequest) map[string]any {
			body := map[string]any{"name": sandboxName(), "agent": false, "env": req.Env, "maxLifetimeSeconds": int(restLifetime.Seconds())}
			if req.VCPUs > 0 && req.MemoryMiB > 0 {
				body["resources"] = map[string]any{"cpuCores": req.VCPUs, "memoryMB": req.MemoryMiB}
			}
			return body
		},
		command: "/runtime/process/spawn", result: "data",
		run: func(req providers.SandboxExecRequest) map[string]any {
			return map[string]any{
				"executable": "bash", "args": []string{"-c", req.Command}, "cwd": req.Cwd, "env": req.Env,
				"blocking": true, "timeoutMs": req.Timeout.Milliseconds(),
			}
		},
		read: func(ctx context.Context, a *SandboxAdapter, base, file string, _ http.Header) ([]byte, error) {
			parts := strings.Split(strings.TrimLeft(file, "/"), "/")
			for i := range parts {
				parts[i] = url.PathEscape(parts[i])
			}
			return sandboxFile(a.open(ctx, base+"/runtime/fs/download/"+strings.Join(parts, "/"), providers.Request{Method: http.MethodGet}, time.Minute))
		},
		write: func(file string, data []byte) (string, providers.Request, error) {
			req, err := sandboxForm(http.MethodPost, file, data, "path", file)
			return "/runtime/fs/upload", req, err
		},
		usagePath: "/v1/billing/balance",
		balance: func(answer any) *providers.SandboxLiveUsage {
			return restBalance(1, answer, "", "data.balance")
		},
	},
	// https://promigence.ai/openapi.json
	"promigence": {
		check: "/v1/me", root: "/v1/sandboxes", startPath: "/v1/runs?wait_ms=60000", id: "sandboxes.0.sandbox_id", box: "sandboxes.0",
		noImage: true, noEnv: true,
		start: func(providers.SandboxCreateRequest) map[string]any {
			return map[string]any{"snapshot": "promigence/base", "count": 1, "timeout_ms": restLifetime.Milliseconds()}
		},
		command: "/execs",
		run: func(req providers.SandboxExecRequest) map[string]any {
			return map[string]any{"sh": req.Command, "env": req.Env, "timeout_ms": req.Timeout.Milliseconds(), "max_output_bytes": sandboxMaxOutput, "cwd": req.Cwd}
		},
		read: func(ctx context.Context, a *SandboxAdapter, base, file string, _ http.Header) ([]byte, error) {
			return sandboxFile(a.open(ctx, base+"/files/read", providers.Request{Method: http.MethodPost, JSON: map[string]any{"path": file}}, time.Minute))
		},
		write: func(file string, data []byte) (string, providers.Request, error) {
			req, err := sandboxForm(http.MethodPut, file, data, "path", file)
			return "/files", req, err
		},
		usagePath: "/v1/billing",
		balance: func(answer any) *providers.SandboxLiveUsage {
			return restBalance(1, answer, "", "credits.available_usd")
		},
	},
	// https://api.superserve.ai/openapi.yaml
	"superserve": {
		check: "/sandboxes?limit=1", root: "/sandboxes", id: "id",
		start: func(req providers.SandboxCreateRequest) map[string]any {
			return map[string]any{"name": sandboxName(), "from_template": firstNonEmptyStr(req.Image, "superserve/base"), "env_vars": req.Env}
		},
		host:    superserveHost,
		command: "/exec",
		run: func(req providers.SandboxExecRequest) map[string]any {
			return map[string]any{"command": req.Command, "env": req.Env, "timeout_s": restSeconds(req), "working_dir": req.Cwd}
		},
		read: restRead("/files?path="), write: restWrite(http.MethodPost, "/files?path="),
		usagePath: "/billing/summary",
		balance: func(answer any) *providers.SandboxLiveUsage {
			return restBalance(1, answer, "", "credits_remaining_usd")
		},
	},
	// https://miosa.ai/openapi.yaml. Its balance is in credits of no stated
	// value, so it is not read.
	"miosa": {
		check: "/credits/balance", root: "/sandboxes", id: "id", noImage: true,
		start: func(req providers.SandboxCreateRequest) map[string]any {
			return map[string]any{"size": "small", "persistent": false, "env": req.Env, "timeout_sec": int(restLifetime.Seconds())}
		},
		command: "/exec", shell: true, result: "data",
		run: func(req providers.SandboxExecRequest) map[string]any {
			return map[string]any{"command": req.Command, "timeout": restSeconds(req)}
		},
		read: restRead("/files/read?path="),
		write: func(file string, data []byte) (string, providers.Request, error) {
			return "/files", providers.Request{Method: http.MethodPost, JSON: map[string]any{
				"path": file, "content": base64.StdEncoding.EncodeToString(data),
			}}, nil
		},
	},
	// https://groundbox.dev/openapi.json
	"groundbox": {
		check: "/sandboxes?limit=1", root: "/sandboxes", id: "id",
		start: func(req providers.SandboxCreateRequest) map[string]any {
			// The default lifetime of an hour stays: small plans refuse more.
			body := map[string]any{"env": req.Env, "on_timeout": "delete"}
			if req.VCPUs > 0 && req.MemoryMiB > 0 {
				body["cpus"] = int(math.Ceil(req.VCPUs))
				body["memory_gb"] = int(math.Ceil(float64(req.MemoryMiB) / 1024))
			}
			body["image"] = req.Image
			return body
		},
		command: "/exec",
		run: func(req providers.SandboxExecRequest) map[string]any {
			return map[string]any{"cmd": req.Command, "env": req.Env, "timeout_s": restSeconds(req), "cwd": req.Cwd}
		},
		read: restRead("/files?path="), write: restWrite(http.MethodPut, "/files?path="),
		usagePath: "/account",
		balance: func(answer any) *providers.SandboxLiveUsage {
			return restBalance(1e6, answer, "", "balance.total_micros", "trial.credit_left_micros")
		},
	},
}

func init() {
	for name, engine := range restSandboxes {
		sandboxEngines[name] = engine
	}
}

func restSeconds(req providers.SandboxExecRequest) int { return int(math.Ceil(req.Timeout.Seconds())) }

// restRead reads a file whose bytes are the answer.
func restRead(suffix string) func(context.Context, *SandboxAdapter, string, string, http.Header) ([]byte, error) {
	return func(ctx context.Context, a *SandboxAdapter, base, file string, headers http.Header) ([]byte, error) {
		return sandboxFile(a.openEither(ctx, base+suffix+url.QueryEscape(file), providers.Request{Method: http.MethodGet, Headers: headers}, time.Minute))
	}
}

// restWrite sends a file as the raw body.
func restWrite(method, suffix string) func(string, []byte) (string, providers.Request, error) {
	return func(file string, data []byte) (string, providers.Request, error) {
		return suffix + url.QueryEscape(file), providers.Request{
			Method: method, Body: bytes.NewReader(data), ContentType: "application/octet-stream",
		}, nil
	}
}

// openEither calls the provider's API, or with an absolute address and headers
// the sandbox's own host.
func (a *SandboxAdapter) openEither(ctx context.Context, address string, req providers.Request, timeout time.Duration) (io.ReadCloser, error) {
	if strings.HasPrefix(address, "/") {
		return a.open(ctx, address, req, timeout)
	}
	return a.openAt(ctx, address, req, timeout)
}

// superserveHost is a sandbox's data plane. Asking for its token also wakes a
// paused sandbox.
func superserveHost(ctx context.Context, a *SandboxAdapter, id string) (string, http.Header, error) {
	var box struct {
		Token    string `json:"access_token"`
		Endpoint string `json:"endpoint"`
	}
	if err := a.send(ctx, http.MethodPost, "/sandboxes/"+url.PathEscape(id)+"/activate", nil, &box, 30*time.Second); err != nil {
		return "", nil, err
	}
	if box.Token == "" {
		return "", nil, sandboxBadAnswer(a, "access token")
	}
	return strings.TrimRight(firstNonEmptyStr(box.Endpoint, "https://sandbox.superserve.ai"), "/"),
		http.Header{"X-Superserve-Sandbox-Id": {id}, "X-Access-Token": {box.Token}}, nil
}

func (e restSandboxEngine) at(id string) string { return e.root + "/" + url.PathEscape(id) }

func (e restSandboxEngine) headers() http.Header {
	headers := http.Header{}
	if e.idempotent {
		headers.Set("Idempotency-Key", sandboxName())
	}
	return headers
}

func (e restSandboxEngine) validate(ctx context.Context, a *SandboxAdapter) error {
	return a.send(ctx, http.MethodGet, e.check, nil, nil, 20*time.Second)
}

func (e restSandboxEngine) create(ctx context.Context, a *SandboxAdapter, req providers.SandboxCreateRequest) (*providers.SandboxInstance, error) {
	if err := sandboxRefuse(a, req, e.noImage, e.noEnv); err != nil {
		return nil, err
	}
	resp, err := a.do(ctx, firstNonEmptyStr(e.startPath, e.root), providers.Request{
		Method: http.MethodPost, JSON: restBody(e.start(req)), Headers: e.headers(),
	}, providers.Call{Timeout: 2 * time.Minute})
	if err != nil {
		return nil, err
	}
	id, _ := restAt(resp.Data, e.id).(string)
	if id == "" {
		return nil, sandboxBadAnswer(a, "sandbox")
	}
	box := restAt(resp.Data, e.box)
	err = sandboxWait(ctx, 2*time.Minute, func(ctx context.Context) (done bool, err error) {
		// An answer without a state is of the create call, not of the sandbox.
		if state := restState(box); state != "" {
			switch normalizeSandboxStatus(state) {
			case "running":
				return true, nil
			case "failed", "stopped":
				return false, providers.NewError(providers.KindServer, a.def.Label+" could not start the sandbox.", providers.ErrorOptions{})
			}
		}
		if err = a.send(ctx, http.MethodGet, e.at(id), nil, &box, 20*time.Second); err == nil {
			box = restAt(box, e.readBox)
			if restState(box) == "" {
				return false, sandboxBadAnswer(a, "sandbox")
			}
			done = normalizeSandboxStatus(restState(box)) == "running"
		}
		return done, err
	})
	if err != nil {
		sandboxDiscard(ctx, a, e, id)
		return nil, err
	}
	out := &providers.SandboxInstance{UpstreamID: id, Status: "running", Image: req.Image}
	out.VCPUs, out.MemoryMiB = restSize(box)
	return out, nil
}

func (e restSandboxEngine) get(ctx context.Context, a *SandboxAdapter, upstreamID string) (*providers.SandboxStatus, error) {
	var box any
	if err := a.send(ctx, http.MethodGet, e.at(upstreamID), nil, &box, 20*time.Second); err != nil {
		return nil, err
	}
	return &providers.SandboxStatus{Status: normalizeSandboxStatus(restState(restAt(box, e.readBox)))}, nil
}

// address is where a sandbox takes commands and files: a path of the
// provider's API, or the sandbox's own host with its headers.
func (e restSandboxEngine) address(ctx context.Context, a *SandboxAdapter, id string) (string, http.Header, error) {
	if e.host != nil {
		return e.host(ctx, a, id)
	}
	return e.at(id), nil, nil
}

func (e restSandboxEngine) exec(ctx context.Context, a *SandboxAdapter, upstreamID string, req providers.SandboxExecRequest) (*providers.SandboxExecResult, error) {
	if e.shell {
		command, err := sandboxShellCommand(req.Cwd, req)
		if err != nil {
			return nil, err
		}
		req.Command = command
	}
	base, headers, err := e.address(ctx, a, upstreamID)
	if err != nil {
		return nil, err
	}
	raw, err := sandboxFile(a.openEither(ctx, base+e.command, providers.Request{
		Method: http.MethodPost, JSON: restBody(e.run(req)), Headers: headers,
	}, req.Timeout+5*time.Second))
	if err != nil {
		return nil, err
	}
	var answer any
	if json.Unmarshal(raw, &answer) != nil {
		return nil, sandboxBadAnswer(a, "command")
	}
	fields, ok := restAt(answer, e.result).(map[string]any)
	if !ok {
		return nil, sandboxBadAnswer(a, "command")
	}
	result := &providers.SandboxExecResult{ExitCode: -1}
	result.Stdout, _ = fields["stdout"].(string)
	result.Stderr, _ = fields["stderr"].(string)
	if code := restNumber(restFirst(fields, "exitCode", "exit_code")); code != nil {
		result.ExitCode = int(*code)
	}
	result.TimedOut, _ = restFirst(fields, "timedOut", "timed_out").(bool)
	if fields["state"] == "timed_out" {
		result.TimedOut = true
	}
	return result, nil
}

// resolve makes a relative path absolute: most of these file APIs take nothing
// else, and only the sandbox knows where its commands start.
func (e restSandboxEngine) resolve(ctx context.Context, a *SandboxAdapter, id, file string) (string, error) {
	if strings.HasPrefix(file, "/") {
		return file, nil
	}
	result, err := e.exec(ctx, a, id, providers.SandboxExecRequest{Command: "pwd", Timeout: 20 * time.Second})
	if err != nil {
		return "", err
	}
	home := strings.TrimSpace(result.Stdout)
	if !strings.HasPrefix(home, "/") {
		return "", sandboxBadAnswer(a, "directory")
	}
	return path.Join(home, file), nil
}

func (e restSandboxEngine) readFile(ctx context.Context, a *SandboxAdapter, upstreamID, file string) ([]byte, error) {
	file, err := e.resolve(ctx, a, upstreamID, file)
	if err != nil {
		return nil, err
	}
	base, headers, err := e.address(ctx, a, upstreamID)
	if err != nil {
		return nil, err
	}
	return e.read(ctx, a, base, file, headers)
}

func (e restSandboxEngine) writeFile(ctx context.Context, a *SandboxAdapter, upstreamID, file string, data []byte) error {
	file, err := e.resolve(ctx, a, upstreamID, file)
	if err != nil {
		return err
	}
	base, headers, err := e.address(ctx, a, upstreamID)
	if err != nil {
		return err
	}
	suffix, req, err := e.write(file, data)
	if err != nil {
		return err
	}
	req.Headers = headers
	return sandboxDone(a.openEither(ctx, base+suffix, req, time.Minute))
}

func (e restSandboxEngine) delete(ctx context.Context, a *SandboxAdapter, upstreamID string) error {
	headers := e.headers()
	if e.confirm != "" {
		headers.Set(e.confirm, upstreamID)
	}
	_, err := a.do(ctx, e.at(upstreamID), providers.Request{Method: http.MethodDelete, Headers: headers}, providers.Call{Timeout: 20 * time.Second})
	return sandboxIgnoreGone(err)
}

func (e restSandboxEngine) usage(ctx context.Context, a *SandboxAdapter) (*providers.SandboxLiveUsage, error) {
	if e.balance == nil {
		return nil, nil
	}
	var answer any
	if err := a.send(ctx, http.MethodGet, e.usagePath, nil, &answer, 15*time.Second); err != nil {
		return nil, err
	}
	return e.balance(answer), nil
}

// restBody drops the empty values of a body.
func restBody(body map[string]any) map[string]any {
	for key, value := range body {
		if text, ok := value.(string); ok && text == "" {
			delete(body, key)
		}
		if values, ok := value.(map[string]string); ok && len(values) == 0 {
			delete(body, key)
		}
		if nested, ok := value.(map[string]any); ok {
			restBody(nested)
		}
	}
	return body
}

// restAt walks a dotted path through decoded JSON.
func restAt(value any, at string) any {
	if at == "" {
		return value
	}
	for _, key := range strings.Split(at, ".") {
		switch node := value.(type) {
		case map[string]any:
			value = node[key]
		case []any:
			index, err := strconv.Atoi(key)
			if err != nil || index >= len(node) {
				return nil
			}
			value = node[index]
		default:
			return nil
		}
	}
	return value
}

func restFirst(fields map[string]any, keys ...string) any {
	for _, key := range keys {
		if value, ok := fields[key]; ok {
			return value
		}
	}
	return nil
}

func restNumber(value any) *float64 {
	var number float64
	var err error
	switch value := value.(type) {
	case float64:
		number = value
	case json.Number:
		number, err = value.Float64()
	case string:
		number, err = strconv.ParseFloat(value, 64)
	default:
		return nil
	}
	if err != nil {
		return nil
	}
	return &number
}

func restState(box any) string {
	fields, _ := box.(map[string]any)
	state, _ := restFirst(fields, "state", "status").(string)
	return state
}

// restSize is the size a sandbox says it has; 0 when it does not.
func restSize(box any) (vcpus float64, memoryMiB int) {
	fields, _ := box.(map[string]any)
	if n := restNumber(restFirst(fields, "vcpus", "vcpu", "vcpu_count", "cpus", "cpu_count")); n != nil {
		vcpus = *n
	}
	if n := restNumber(restFirst(fields, "memMiB", "memory_mib", "memory_mb")); n != nil {
		memoryMiB = int(*n)
	} else if n := restNumber(restFirst(fields, "memoryGB", "memory_gb")); n != nil {
		memoryMiB = int(*n * 1024)
	}
	return vcpus, memoryMiB
}

// restBalance adds up amounts given in 1/unit USD. It is nil when the answer
// has none of them.
func restBalance(unit float64, answer any, reset string, amounts ...string) *providers.SandboxLiveUsage {
	var total float64
	known := false
	for _, at := range amounts {
		if n := restNumber(restAt(answer, at)); n != nil {
			total, known = total+*n/unit, true
		}
	}
	if !known {
		return nil
	}
	live := &providers.SandboxLiveUsage{RemainingUSD: &total}
	if reset != "" {
		text, _ := restAt(answer, reset).(string)
		if at, err := time.Parse(time.RFC3339, text); err == nil {
			ms := at.UnixMilli()
			live.ResetsAt = &ms
		}
	}
	return live
}
