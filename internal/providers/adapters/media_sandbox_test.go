package adapters

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/NeoLabs-Systems/neorouter/internal/providers"
)

// sandboxCall is one request a fake provider got.
type sandboxCall struct {
	*http.Request
	t    *testing.T
	base string
	raw  []byte
	body any
}

// want checks fields of the JSON body, given as dotted paths and values.
func (c *sandboxCall) want(pairs ...any) {
	c.t.Helper()
	for i := 0; i < len(pairs); i += 2 {
		if got := restAt(c.body, pairs[i].(string)); !reflect.DeepEqual(got, pairs[i+1]) {
			c.t.Errorf("%s %s: %s = %#v, want %#v", c.Method, c.URL.Path, pairs[i], got, pairs[i+1])
		}
	}
}

func (c *sandboxCall) wantHeader(name, value string) {
	c.t.Helper()
	if got := c.Header.Get(name); got != value {
		c.t.Errorf("%s %s: header %s = %q, want %q", c.Method, c.URL.Path, name, got, value)
	}
}

func (c *sandboxCall) wantQuery(name, value string) {
	c.t.Helper()
	if got := c.URL.Query().Get(name); got != value {
		c.t.Errorf("%s %s: query %s = %q, want %q", c.Method, c.URL.Path, name, got, value)
	}
}

// upload is the file of a multipart body.
func (c *sandboxCall) upload() string {
	c.Body = io.NopCloser(bytes.NewReader(c.raw))
	file, _, err := c.FormFile("file")
	if err != nil {
		c.t.Errorf("%s: %v", c.URL.Path, err)
		return ""
	}
	defer file.Close()
	data, _ := io.ReadAll(file)
	return string(data)
}

type sandboxRoutes map[string]func(c *sandboxCall) string

// sandboxServer is a fake provider that knows exactly the given calls.
func sandboxServer(t *testing.T, routes sandboxRoutes) string {
	t.Helper()
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c := &sandboxCall{Request: r, t: t, base: srv.URL}
		c.raw, _ = io.ReadAll(r.Body)
		_ = json.Unmarshal(c.raw, &c.body)
		route, ok := routes[r.Method+" "+r.URL.EscapedPath()]
		if !ok {
			t.Errorf("unexpected call: %s %s %s", r.Method, r.URL.EscapedPath(), c.raw)
			http.NotFound(w, r)
			return
		}
		answer := route(c)
		if strings.HasPrefix(answer, "{") || strings.HasPrefix(answer, "[") {
			w.Header().Set("Content-Type", "application/json")
		}
		_, _ = io.WriteString(w, answer)
	}))
	t.Cleanup(srv.Close)
	return srv.URL
}

func answers(text string) func(*sandboxCall) string {
	return func(*sandboxCall) string { return text }
}

var (
	sandboxTestFile    = "a\x00\xffb"
	sandboxTestFile64  = base64.StdEncoding.EncodeToString([]byte(sandboxTestFile))
	sandboxTestOptions = map[string]any{
		"teamId": "team_1", "projectId": "prj_1", "workspace": "ws", "project": "proj", "environmentId": "env-1",
	}
)

// sandboxLifecycle runs what every engine must do: a command that prints
// "out" and exits with 3, a file written and read back, and a delete.
func sandboxLifecycle(t *testing.T, a *SandboxAdapter, wantID string, create providers.SandboxCreateRequest) *providers.SandboxInstance {
	t.Helper()
	sandboxPollEvery = time.Millisecond
	t.Cleanup(func() { sandboxPollEvery = time.Second })
	ctx := context.Background()
	if v, _ := a.Validate(ctx); v.Status != providers.ValidationHealthy {
		t.Fatalf("validate: %s %s", v.Status, deref(v.Message))
	}
	box, err := a.CreateSandbox(ctx, create)
	if err != nil || box.UpstreamID != wantID || box.Status != "running" {
		t.Fatalf("create = %+v, %v", box, err)
	}
	if state, err := a.GetSandbox(ctx, wantID); err != nil || state.Status != "running" {
		t.Fatalf("get = %+v, %v", state, err)
	}
	result, err := a.Exec(ctx, wantID, providers.SandboxExecRequest{Command: "run", Cwd: "/work", Env: map[string]string{"A": "1"}, Timeout: 5 * time.Second})
	if err != nil || result.ExitCode != 3 || strings.TrimSpace(result.Stdout) != "out" || result.TimedOut {
		t.Fatalf("exec = %+v, %v", result, err)
	}
	if err := a.WriteFile(ctx, wantID, "/work/x.bin", []byte(sandboxTestFile)); err != nil {
		t.Fatalf("write: %v", err)
	}
	if data, err := a.ReadFile(ctx, wantID, "/work/x.bin"); err != nil || string(data) != sandboxTestFile {
		t.Fatalf("read = %q, %v", data, err)
	}
	if err := a.DeleteSandbox(ctx, wantID); err != nil {
		t.Fatalf("delete: %v", err)
	}
	return box
}

func wantRemaining(t *testing.T, a *SandboxAdapter, want float64) *providers.SandboxLiveUsage {
	t.Helper()
	live, err := a.SandboxUsage(context.Background())
	if err != nil || live == nil || live.RemainingUSD == nil || *live.RemainingUSD != want {
		t.Fatalf("usage = %+v, %v, want %v remaining", live, err, want)
	}
	return live
}

var sandboxBearer = providers.Auth{Type: providers.AuthBearer}

// shellWork is a command run in /work with A=1 set in the shell itself.
const shellWork = "cd '/work' || exit 1\nexport A='1'\nrun"

func TestFreestyleSandboxAdapter(t *testing.T) {
	polls := 0
	base := sandboxServer(t, sandboxRoutes{
		"GET /v5/vms": answers(`{"vms":[]}`),
		"POST /v5/vms": func(c *sandboxCall) string {
			c.wantHeader("Authorization", "Bearer key")
			c.want("firewall.rules.0.action", "allow", "firewall.rules.0.destination.public", true)
			return `{"id":"vm1","state":"starting"}`
		},
		"GET /v5/vms/vm1": answers(`{"id":"vm1","state":"running","resources":{"cpu":2,"memory":4096}}`),
		"POST /v5/vms/vm1/exec-await": func(c *sandboxCall) string {
			c.want("command", "cd '/work' || exit 1\nrun", "env.A", "1", "timeoutMs", 5000.0)
			return `{"requestId":"r1","status":"pending"}`
		},
		"GET /v5/background-requests/r1": func(*sandboxCall) string {
			if polls++; polls == 1 {
				return `{"status":"pending"}`
			}
			return `{"status":"completed","statusCode":3,"stdout":"out","stderr":""}`
		},
		"PUT /v5/vms/vm1/fs/write": func(c *sandboxCall) string {
			c.wantQuery("path", "/work/x.bin")
			c.wantQuery("mode", "420")
			if string(c.raw) != sandboxTestFile {
				t.Errorf("wrote %q", c.raw)
			}
			return `{}`
		},
		"GET /v5/vms/vm1/fs/read": answers(sandboxTestFile),
		"DELETE /v5/vms/vm1":      answers(""),
	})
	a := sandboxTestAdapter("freestyle", base, sandboxBearer, "key", nil)
	box := sandboxLifecycle(t, a, "vm1", providers.SandboxCreateRequest{})
	if box.VCPUs != 2 || box.MemoryMiB != 4096 {
		t.Fatalf("size = %+v", box)
	}
	if _, err := a.CreateSandbox(context.Background(), providers.SandboxCreateRequest{Image: "python"}); err == nil {
		t.Fatal("an image was dropped silently")
	}
}

func TestDaytonaSandboxAdapter(t *testing.T) {
	base := sandboxServer(t, sandboxRoutes{
		"GET /api-keys/current": answers(`{"organizationId":"org"}`),
		"POST /sandbox": func(c *sandboxCall) string {
			c.want("snapshot", "daytona-medium", "autoStopInterval", 10.0, "cpu", nil)
			return `{"id":"d1","state":"creating"}`
		},
		"GET /sandbox/d1": func(c *sandboxCall) string {
			return `{"id":"d1","state":"started","cpu":2,"memory":4,"toolboxProxyUrl":"` + c.base + `/toolbox"}`
		},
		"POST /toolbox/d1/process/execute": func(c *sandboxCall) string {
			c.wantHeader("Authorization", "Bearer key")
			c.want("command", "sh -c 'run'", "cwd", "/work", "envs.A", "1", "timeout", 5.0)
			return `{"exitCode":3,"result":"out"}`
		},
		"POST /toolbox/d1/files/upload-v2": func(c *sandboxCall) string {
			c.wantQuery("path", "/work/x.bin")
			if got := c.upload(); got != sandboxTestFile {
				t.Errorf("wrote %q", got)
			}
			return ""
		},
		"GET /toolbox/d1/files/download": answers(sandboxTestFile),
		"DELETE /sandbox/d1":             answers(""),
	})
	a := sandboxTestAdapter("daytona", base, sandboxBearer, "key", nil)
	a.baseURL, a.def.BaseURL = base, "https://app.daytona.io/api"
	sandboxLifecycle(t, a, "d1", providers.SandboxCreateRequest{VCPUs: 2, MemoryMiB: 2048, IdleTimeoutSec: 600})
}

func connectFrame(flag byte, payload string) string {
	head := make([]byte, 5)
	head[0] = flag
	binary.BigEndian.PutUint32(head[1:], uint32(len(payload)))
	return string(head) + payload
}

func TestE2BSandboxAdapter(t *testing.T) {
	for _, novita := range []bool{false, true} {
		engine, createPath := "e2b", "POST /v2/sandboxes"
		if novita {
			engine, createPath = "novita", "POST /sandboxes"
		}
		t.Run(engine, func(t *testing.T) {
			extended := false
			agent := func(c *sandboxCall) {
				c.wantHeader("X-Access-Token", "envd")
				c.wantHeader("Authorization", "Basic dXNlcjo=")
				c.wantHeader("X-API-Key", "")
				if novita {
					c.wantHeader("Novita-Sandbox-Id", "e1")
				}
			}
			base := sandboxServer(t, sandboxRoutes{
				"GET /v2/sandboxes": answers(`[]`),
				createPath: func(c *sandboxCall) string {
					c.wantHeader("X-API-Key", "key")
					c.want("templateID", "base", "envVars.B", "2", "timeout", 3600.0)
					return `{"sandboxID":"e1","templateID":"base"}`
				},
				"GET /sandboxes/e1": answers(fmt.Sprintf(`{"sandboxID":"e1","state":"running","envdAccessToken":"envd","endAt":%q}`, time.Now().Add(time.Minute).Format(time.RFC3339))),
				"POST /sandboxes/e1/timeout": func(c *sandboxCall) string {
					c.want("timeout", 3600.0)
					extended = true
					return ""
				},
				"POST /envd/process.Process/Start": func(c *sandboxCall) string {
					agent(c)
					c.wantHeader("Content-Type", "application/connect+json")
					if size := binary.BigEndian.Uint32(c.raw[1:5]); int(size) != len(c.raw)-5 {
						t.Errorf("frame says %d bytes of %d", size, len(c.raw)-5)
					}
					_ = json.Unmarshal(c.raw[5:], &c.body)
					c.want("process.cmd", "/bin/bash", "process.args.2", "run", "process.cwd", "/work", "process.envs.A", "1")
					return connectFrame(0, `{"event":{"start":{"pid":7}}}`) +
						connectFrame(0, `{"event":{"data":{"stdout":"b3V0"}}}`) +
						connectFrame(0, `{"event":{"end":{"exitCode":3,"exited":true}}}`) + connectFrame(2, `{}`)
				},
				"POST /envd/files": func(c *sandboxCall) string {
					agent(c)
					c.wantQuery("path", "/work/x.bin")
					if got := c.upload(); got != sandboxTestFile {
						t.Errorf("wrote %q", got)
					}
					return `[]`
				},
				"GET /envd/files":      answers(sandboxTestFile),
				"DELETE /sandboxes/e1": answers(""),
			})
			previous := e2bEnvdURL
			e2bEnvdURL = func(string, string) string { return base + "/envd" }
			defer func() { e2bEnvdURL = previous }()
			a := sandboxTestAdapter(engine, base, providers.Auth{Type: providers.AuthHeader, Header: "X-API-Key"}, "key", nil)
			sandboxLifecycle(t, a, "e1", providers.SandboxCreateRequest{Env: map[string]string{"B": "2"}})
			if !extended {
				t.Error("a sandbox about to end was not extended")
			}
		})
	}
}

func TestE2BCommandTimeout(t *testing.T) {
	base := sandboxServer(t, sandboxRoutes{
		"GET /sandboxes/e1":           answers(`{"sandboxID":"e1"}`),
		"POST /process.Process/Start": answers(connectFrame(2, `{"error":{"code":"deadline_exceeded"}}`)),
	})
	previous := e2bEnvdURL
	e2bEnvdURL = func(string, string) string { return base }
	defer func() { e2bEnvdURL = previous }()
	result, err := sandboxTestAdapter("e2b", base, sandboxBearer, "key", nil).Exec(context.Background(), "e1", providers.SandboxExecRequest{Command: "sleep 9"})
	if err != nil || !result.TimedOut || result.ExitCode != -1 {
		t.Fatalf("exec = %+v, %v", result, err)
	}
}

func TestVercelSandboxAdapter(t *testing.T) {
	scoped := func(c *sandboxCall) { c.wantQuery("teamId", "team_1") }
	base := sandboxServer(t, sandboxRoutes{
		"GET /v2/sandboxes": func(c *sandboxCall) string {
			scoped(c)
			c.wantQuery("project", "prj_1")
			return `{"sandboxes":[]}`
		},
		"POST /v4/sandboxes": func(c *sandboxCall) string {
			scoped(c)
			c.want("projectId", "prj_1", "resources.vcpus", 4.0, "persistent", false)
			return `{"sandbox":{"name":"v1","status":"running"},"session":{"id":"s1","status":"running"}}`
		},
		"GET /v2/sandboxes/v1": answers(`{"sandbox":{"name":"v1","status":"running","currentSessionId":"s2"}}`),
		"POST /v2/sandboxes/sessions/s2/cmd": func(c *sandboxCall) string {
			scoped(c)
			c.want("command", "sh", "args.1", "run", "cwd", "/work", "env.A", "1", "wait", true)
			return `{"command":{"id":"c1","exitCode":null}}` + "\n" + `{"stream":"stdout","data":"out"}` + "\n" + `{"command":{"id":"c1","exitCode":3}}` + "\n"
		},
		"POST /v2/sandboxes/sessions/s2/fs/write": func(c *sandboxCall) string {
			c.wantHeader("X-Cwd", "/work")
			unzipped, err := gzip.NewReader(bytes.NewReader(c.raw))
			if err != nil {
				t.Error(err)
				return ""
			}
			archive := tar.NewReader(unzipped)
			header, err := archive.Next()
			if err != nil || header.Name != "x.bin" {
				t.Errorf("archive has %+v, %v", header, err)
			}
			if data, _ := io.ReadAll(archive); string(data) != sandboxTestFile {
				t.Errorf("wrote %q", data)
			}
			return `{}`
		},
		"POST /v2/sandboxes/sessions/s2/fs/read": func(c *sandboxCall) string {
			c.want("path", "/work/x.bin")
			return sandboxTestFile
		},
		"DELETE /v2/sandboxes/v1": func(c *sandboxCall) string {
			scoped(c)
			c.wantQuery("projectId", "prj_1")
			return `{}`
		},
	})
	sandboxLifecycle(t, sandboxTestAdapter("vercel", base, sandboxBearer, "key", sandboxTestOptions), "v1", providers.SandboxCreateRequest{VCPUs: 3, MemoryMiB: 2048})
	if v, _ := sandboxTestAdapter("vercel", base, sandboxBearer, "key", nil).Validate(context.Background()); v.Status != providers.ValidationInvalid {
		t.Fatalf("missing team: %+v", v)
	}
}

func TestBlaxelSandboxAdapter(t *testing.T) {
	name := ""
	routes := sandboxRoutes{
		"GET /v0/sandboxes": func(c *sandboxCall) string {
			c.wantHeader("X-Blaxel-Workspace", "ws")
			return `[]`
		},
		"POST /box/process": func(c *sandboxCall) string {
			c.wantHeader("Authorization", "Bearer key")
			c.want("command", "sh -c 'run'", "workingDir", "/work", "env.A", "1", "waitForCompletion", true)
			return `{"status":"failed","exitCode":3,"stdout":"out"}`
		},
		"PUT /box/filesystem/%2Fwork/x.bin": func(c *sandboxCall) string {
			if got := c.upload(); got != sandboxTestFile {
				t.Errorf("wrote %q", got)
			}
			return `{}`
		},
		"GET /box/filesystem/%2Fwork/x.bin": answers(sandboxTestFile),
	}
	routes["POST /v0/sandboxes"] = func(c *sandboxCall) string {
		c.want("spec.runtime.memory", 4096.0, "spec.runtime.image", blaxelImage)
		name = restAt(c.body, "metadata.name").(string)
		routes["GET /v0/sandboxes/"+name] = func(c *sandboxCall) string {
			return `{"metadata":{"name":"` + name + `","url":"` + c.base + `/box"},"status":"DEPLOYED"}`
		}
		routes["DELETE /v0/sandboxes/"+name] = answers(`{}`)
		return `{"metadata":{},"status":"DEPLOYING"}`
	}
	base := sandboxServer(t, routes)
	a := sandboxTestAdapter("blaxel", base, sandboxBearer, "key", sandboxTestOptions)
	box, err := a.CreateSandbox(context.Background(), providers.SandboxCreateRequest{VCPUs: 2, MemoryMiB: 2048})
	if err != nil || box.UpstreamID != name || box.VCPUs != 2 {
		t.Fatalf("create = %+v, %v", box, err)
	}
	ctx := context.Background()
	result, err := a.Exec(ctx, name, providers.SandboxExecRequest{Command: "run", Cwd: "/work", Env: map[string]string{"A": "1"}})
	if err != nil || result.ExitCode != 3 || result.Stdout != "out" {
		t.Fatalf("exec = %+v, %v", result, err)
	}
	if err := a.WriteFile(ctx, name, "/work/x.bin", []byte(sandboxTestFile)); err != nil {
		t.Fatal(err)
	}
	if data, err := a.ReadFile(ctx, name, "/work/x.bin"); err != nil || string(data) != sandboxTestFile {
		t.Fatalf("read = %q, %v", data, err)
	}
	if err := a.DeleteSandbox(ctx, name); err != nil {
		t.Fatal(err)
	}
}

func TestSpritesSandboxAdapter(t *testing.T) {
	base := sandboxServer(t, sandboxRoutes{
		"GET /v1/tokens/self": answers(`{}`),
		"POST /v1/sprites": func(c *sandboxCall) string {
			c.want("config.max_cpus", 2.0, "config.max_ram_gb", 4.0)
			return `{"name":"s1","status":"cold","config":{"max_cpus":2,"max_ram_gb":4}}`
		},
		"GET /v1/sprites/s1": answers(`{"name":"s1","status":"warm"}`),
		"POST /v1/sprites/s1/exec": func(c *sandboxCall) string {
			if restAt(c.body, "argv.0") == "base64" {
				c.want("argv.2", "/work/x.bin")
				return `{"type":"exec","exit_status":0,"stdout":"` + sandboxTestFile64 + `\n"}`
			}
			c.want("command", "run", "dir", "/work", "env.A", "1", "stream", false)
			return `{"type":"exec","exit_status":3,"stdout":"out"}`
		},
		"PUT /v1/sprites/s1/fs/write": func(c *sandboxCall) string {
			c.wantQuery("path", "/work/x.bin")
			if string(c.raw) != sandboxTestFile {
				t.Errorf("wrote %q", c.raw)
			}
			return `{}`
		},
		"DELETE /v1/sprites/s1": answers(""),
	})
	sandboxLifecycle(t, sandboxTestAdapter("sprites", base, sandboxBearer, "key", nil), "s1", providers.SandboxCreateRequest{VCPUs: 2, MemoryMiB: 4096})
}

func TestRailwaySandboxAdapter(t *testing.T) {
	stored := ""
	base := sandboxServer(t, sandboxRoutes{
		"POST /graphql/v2": func(c *sandboxCall) string {
			query := restAt(c.body, "query").(string)
			switch {
			case strings.Contains(query, "sandboxes("):
				return `{"data":{"sandboxes":{"edges":[]}}}`
			case strings.Contains(query, "sandboxCreate"):
				c.want("variables.i.environmentId", "env-1", "variables.i.resources.memoryGB", 2.0)
				return `{"data":{"sandboxCreate":{"id":"r1","status":"CREATING"}}}`
			case strings.Contains(query, "sandboxDestroy"):
				return `{"errors":[{"message":"Sandbox not found"}],"data":null}`
			case strings.Contains(query, "sandbox("):
				return `{"data":{"sandbox":{"id":"r1","status":"RUNNING"}}}`
			case strings.Contains(query, "environment("):
				return `{"data":{"environment":{"projectId":"p1"}}}`
			}
			c.want("variables.p", "p1")
			return `{"data":{"project":{"workspace":{"customer":{"creditBalance":4.25}}}}}`
		},
		"POST /api/v1/shell-sessions": func(c *sandboxCall) string {
			c.want("instanceId", "r1", "kind", "sandbox")
			return `{"token":"shell","baseUrl":"` + c.base + `"}`
		},
		"POST /http/exec": func(c *sandboxCall) string {
			c.wantHeader("Authorization", "Bearer shell")
			switch command := restAt(c.body, "command").(string); {
			case strings.HasPrefix(command, "base64 -d >"):
				stored = restAt(c.body, "stdin").(string)
				return `{"exitCode":0}`
			case strings.HasPrefix(command, "base64 <"):
				return `{"exitCode":0,"stdout":"` + stored + `"}`
			}
			c.want("command", "run", "cwd", "/work", "env.A", "1")
			return `{"sessionName":"n1","running":true}`
		},
		"GET /http/exec/n1": answers(`{"sessionName":"n1","running":false,"exitCode":3,"stdout":"out"}`),
	})
	a := sandboxTestAdapter("railway", base, sandboxBearer, "key", sandboxTestOptions)
	sandboxLifecycle(t, a, "r1", providers.SandboxCreateRequest{VCPUs: 1, MemoryMiB: 2048})
	wantRemaining(t, a, 4.25)
}

func TestTensorlakeSandboxAdapter(t *testing.T) {
	base := sandboxServer(t, sandboxRoutes{
		"POST /platform/v1/keys/introspect": answers(`{"organizationId":"org"}`),
		"POST /sandboxes": func(c *sandboxCall) string {
			c.want("resources.cpus", 1.0, "resources.memory_mb", 1024.0)
			return `{"sandbox_id":"t1","status":"pending"}`
		},
		"GET /sandboxes/t1": func(c *sandboxCall) string {
			return `{"sandbox_id":"t1","status":"running","ingress_endpoint":"` + c.base + `/in"}`
		},
		"POST /in/api/v1/processes/run": func(c *sandboxCall) string {
			c.want("args.1", "cd '/work' || exit 1\nrun", "env.A", "1")
			return "data: {\"pid\":4}\n\ndata: {\"line\":\"out\",\"stream\":\"stdout\"}\n\ndata: {\"exit_code\":3}\n\n"
		},
		"PUT /in/api/v1/files": func(c *sandboxCall) string {
			c.wantQuery("path", "/work/x.bin")
			if string(c.raw) != sandboxTestFile {
				t.Errorf("wrote %q", c.raw)
			}
			return ""
		},
		"GET /in/api/v1/files": answers(sandboxTestFile),
		"DELETE /sandboxes/t1": answers(""),
		"GET /platform/v1/organizations/org/sandbox-usage/breakdown": answers(
			`{"includedUsage":{"currency":"USD","includedAmountMinor":"500","periodUsedAmountMinor":"125","periodEnd":"2027-01-01T00:00:00Z"}}`),
	})
	a := sandboxTestAdapter("tensorlake", base, sandboxBearer, "key", nil)
	sandboxLifecycle(t, a, "t1", providers.SandboxCreateRequest{VCPUs: 1, MemoryMiB: 1024})
	live, err := a.SandboxUsage(context.Background())
	if err != nil || *live.LimitUSD != 5 || *live.UsedUSD != 1.25 || *live.ResetsAt != time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC).UnixMilli() {
		t.Fatalf("usage = %+v, %v", live, err)
	}
}

func TestDigitalOceanSandboxAdapter(t *testing.T) {
	base := sandboxServer(t, sandboxRoutes{
		"GET /v2/sandboxes": answers(`{"sandboxes":[]}`),
		"POST /v2/sandboxes": func(c *sandboxCall) string {
			c.want("env_vars.B", "2")
			return `{"sandbox":{"sandbox_id":"o1","state":"SANDBOX_STATE_CREATING"}}`
		},
		"GET /v2/sandboxes/o1": answers(`{"sandbox":{"sandbox_id":"o1","state":"SANDBOX_STATE_RUNNING"}}`),
		"POST /v2/sandboxes/o1/exec": func(c *sandboxCall) string {
			command := restAt(c.body, "argv.2").(string)
			switch {
			case strings.HasPrefix(command, "cat > "):
				c.want("stdin", sandboxTestFile64)
				return `data: {"result":{"exit":{"exit_code":0}}}` + "\n\n"
			case strings.HasPrefix(command, "f="):
				return `data: {"result":{"stdout":"` + sandboxTestFile64 + `"}}` + "\n\n" + `data: {"result":{"exit":{"exit_code":0}}}` + "\n\n"
			}
			c.want("argv.2", "run", "workdir", "/work", "env_vars.A", "1", "timeout_seconds", "5")
			return `data: {"result":{"stdout":"b3V0"}}` + "\n\n" + `data: {"result":{"exit":{"exit_code":3}}}` + "\n\n"
		},
		"DELETE /v2/sandboxes/o1":    answers(""),
		"GET /v2/billing/my/wallets": answers(`{"account_prepaid_balance":"1.50","trial_credit":{"balance":"5.00"}}`),
	})
	a := sandboxTestAdapter("digitalocean", base, sandboxBearer, "key", nil)
	sandboxLifecycle(t, a, "o1", providers.SandboxCreateRequest{Env: map[string]string{"B": "2"}})
	wantRemaining(t, a, 6.5)
}

func TestBuddySandboxAdapter(t *testing.T) {
	base := sandboxServer(t, sandboxRoutes{
		"GET /workspaces/ws/sandboxes": func(c *sandboxCall) string {
			c.wantQuery("project_name", "proj")
			return `{"sandboxes":[]}`
		},
		"POST /workspaces/ws/sandboxes": func(c *sandboxCall) string {
			c.want("resources", "2x4", "os", "ubuntu:24.04")
			return `{"id":"b1","status":"STARTING","setup_status":"INPROGRESS"}`
		},
		"GET /workspaces/ws/sandboxes/b1": answers(`{"id":"b1","status":"RUNNING","setup_status":"SUCCESS"}`),
		"POST /workspaces/ws/sandboxes/b1/exec": func(c *sandboxCall) string {
			c.want("runtime", "BASH", "command", "timeout 5 bash -c "+sandboxQuote(shellWork))
			return `{"exit_code":3,"stdout":"out"}`
		},
		"POST /workspaces/ws/sandboxes/b1/content/upload/work/x.bin": func(c *sandboxCall) string {
			if got := c.upload(); got != sandboxTestFile {
				t.Errorf("wrote %q", got)
			}
			return `{}`
		},
		"GET /workspaces/ws/sandboxes/b1/download/work/x.bin": answers(sandboxTestFile),
		"DELETE /workspaces/ws/sandboxes/b1":                  answers(""),
	})
	a := sandboxTestAdapter("buddy", base, sandboxBearer, "key", sandboxTestOptions)
	sandboxLifecycle(t, a, "b1", providers.SandboxCreateRequest{VCPUs: 2, MemoryMiB: 3000})
}

func TestRestSandboxAdapters(t *testing.T) {
	raw := func(path string) func(*sandboxCall) string {
		return func(c *sandboxCall) string {
			c.wantQuery("path", path)
			if string(c.raw) != sandboxTestFile {
				t.Errorf("%s wrote %q", c.URL.Path, c.raw)
			}
			return `{}`
		}
	}
	const file = "/work/x.bin"
	tests := []struct {
		engine    string
		remaining float64 // 0: the provider does not say
		routes    sandboxRoutes
	}{
		{"createos", 0, sandboxRoutes{
			"GET /v1/whoami": answers(`{"data":{}}`),
			"POST /v1/sandboxes": func(c *sandboxCall) string {
				c.want("shape", "s-1vcpu-1gb", "rootfs", "devbox:1", "envs", nil)
				return `{"status":"success","data":{"id":"id1"}}`
			},
			"GET /v1/sandboxes/id1": answers(`{"data":{"id":"id1","status":"running"}}`),
			"POST /v1/sandboxes/id1/exec": func(c *sandboxCall) string {
				c.want("cmd", "/bin/sh", "args.1", shellWork)
				return `{"data":{"result":{"stdout":"out","stderr":"","exit_code":3}}}`
			},
			"PUT /v1/sandboxes/id1/files": raw(file), "GET /v1/sandboxes/id1/files": answers(sandboxTestFile),
			"DELETE /v1/sandboxes/id1": answers(`{}`),
		}},
		{"instabox", 7.5, sandboxRoutes{
			"GET /v1/me": answers(`{}`),
			"POST /v1/machines": func(c *sandboxCall) string {
				if c.Header.Get("Idempotency-Key") == "" {
					t.Error("no idempotency key")
				}
				return `{"id":"op1","machineId":"id1","state":"queued"}`
			},
			"GET /v1/machines/id1": answers(`{"id":"id1","state":"running","vcpus":4,"memMiB":8192}`),
			"POST /v1/machines/id1/exec": func(c *sandboxCall) string {
				c.want("cmd", "run", "cwd", "/work", "envs.A", "1", "timeoutSeconds", 5.0)
				return `{"exitCode":3,"stdout":"out","stderr":"","timedOut":false}`
			},
			"PUT /v1/machines/id1/files": raw(file), "GET /v1/machines/id1/files/content": answers(sandboxTestFile),
			"DELETE /v1/machines/id1": func(c *sandboxCall) string {
				c.wantHeader("X-Confirm-Delete", "id1")
				return `{}`
			},
			"GET /v1/usage": answers(`{"cost":{"creditRemainingUSD":2.5,"creditsUSD":5,"periodEnd":"2027-01-01T00:00:00Z"}}`),
		}},
		{"briq", 9.5, sandboxRoutes{
			"GET /v1/quota": answers(`{"creditBalanceCents":950}`),
			"POST /v1/briqs": func(c *sandboxCall) string {
				c.want("recipe", "sandbox", "wait", true)
				return `{"briqs":[{"id":"id1","state":"running"}],"ready":true}`
			},
			"GET /v1/briqs/id1": answers(`{"briq":{"state":"running"}}`),
			"POST /v1/briqs/id1/exec": func(c *sandboxCall) string {
				c.want("cmd.2", shellWork, "timeoutMs", 5000.0)
				return `{"exitCode":3,"stdout":"out"}`
			},
			"PUT /v1/briqs/id1/files": raw(file), "GET /v1/briqs/id1/files/raw": answers(sandboxTestFile),
			"DELETE /v1/briqs/id1": answers(`{}`),
		}},
		{"boat", 6, sandboxRoutes{
			"GET /me":            answers(`{}`),
			"POST /sandboxes":    answers(`{"status":"provisioning","sandbox":{"id":"id1","state":"provisioning"}}`),
			"GET /sandboxes/id1": answers(`{"sandbox":{"id":"id1","state":"ready"}}`),
			"POST /sandboxes/id1/commands": func(c *sandboxCall) string {
				c.want("command", shellWork, "timeoutSeconds", 5.0)
				return `{"exitCode":3,"stdout":"out","timedOut":false}`
			},
			"PUT /sandboxes/id1/files": func(c *sandboxCall) string {
				c.want("path", file, "content", sandboxTestFile64, "encoding", "base64")
				return `{}`
			},
			"GET /sandboxes/id1/files": answers(`{"content":"` + sandboxTestFile64 + `","encoding":"base64"}`),
			"DELETE /sandboxes/id1": func(c *sandboxCall) string {
				c.wantHeader("X-Ascii-Confirm-Delete", "id1")
				return `{}`
			},
			"GET /limits": answers(`{"wallet":{"balanceDollars":1},"planIncluded":{"vmHoursRemaining":50},"overagePrices":{"vmHourDollars":0.1}}`),
		}},
		{"runtime", 4.2, sandboxRoutes{
			"GET /v2/me":                  answers(`{}`),
			"POST /v2/sandboxes":          answers(`{"id":"id1","state":"starting"}`),
			"GET /v2/sandboxes/id1":       answers(`{"id":"id1","state":"running"}`),
			"PUT /v2/sandboxes/id1/files": raw(file), "GET /v2/sandboxes/id1/files": answers(sandboxTestFile),
			"POST /v2/sandboxes/id1:exec": func(c *sandboxCall) string {
				c.want("cmd", "run", "cwd", "/work", "env.A", "1")
				return `{"exitCode":3,"stdout":"out","state":"exited"}`
			},
			"DELETE /v2/sandboxes/id1": answers(`{}`),
			"GET /v2/usage":            answers(`{"available":"4.20"}`),
		}},
		{"tangle", 12, sandboxRoutes{
			"GET /v1/me":            answers(`{}`),
			"POST /v1/sandboxes":    answers(`{"id":"id1","status":"provisioning"}`),
			"GET /v1/sandboxes/id1": answers(`{"id":"id1","status":"running"}`),
			"POST /v1/sandboxes/id1/runtime/process/spawn": func(c *sandboxCall) string {
				c.want("executable", "bash", "args.1", "run", "cwd", "/work", "blocking", true)
				return `{"success":true,"data":{"exitCode":3,"stdout":"out","stderr":""}}`
			},
			"POST /v1/sandboxes/id1/runtime/fs/upload": func(c *sandboxCall) string {
				if got := c.upload(); got != sandboxTestFile || c.FormValue("path") != file {
					t.Errorf("wrote %q to %q", got, c.FormValue("path"))
				}
				return `{}`
			},
			"GET /v1/sandboxes/id1/runtime/fs/download/work/x.bin": answers(sandboxTestFile),
			"DELETE /v1/sandboxes/id1":                             answers(`{}`),
			"GET /v1/billing/balance":                              answers(`{"data":{"balance":12}}`),
		}},
		{"promigence", 3, sandboxRoutes{
			"GET /v1/me": answers(`{}`),
			"POST /v1/runs": func(c *sandboxCall) string {
				c.want("snapshot", "promigence/base", "count", 1.0)
				return `{"run_id":"r","sandboxes":[{"sandbox_id":"id1","state":"ready"}]}`
			},
			"GET /v1/sandboxes/id1": answers(`{"state":"running"}`),
			"POST /v1/sandboxes/id1/execs": func(c *sandboxCall) string {
				c.want("sh", "run", "cwd", "/work", "env.A", "1")
				return `{"exit_code":3,"stdout":"out"}`
			},
			"PUT /v1/sandboxes/id1/files": func(c *sandboxCall) string {
				if got := c.upload(); got != sandboxTestFile || c.FormValue("path") != file {
					t.Errorf("wrote %q to %q", got, c.FormValue("path"))
				}
				return `{}`
			},
			"POST /v1/sandboxes/id1/files/read": answers(sandboxTestFile),
			"DELETE /v1/sandboxes/id1":          answers(`{}`),
			"GET /v1/billing":                   answers(`{"credits":{"available_usd":3}}`),
		}},
		{"superserve", 8, sandboxRoutes{
			"GET /sandboxes":     answers(`[]`),
			"POST /sandboxes":    answers(`{"id":"id1","status":"active"}`),
			"GET /sandboxes/id1": answers(`{"id":"id1","status":"active"}`),
			"POST /sandboxes/id1/activate": func(c *sandboxCall) string {
				return `{"access_token":"box","endpoint":"` + c.base + `/plane"}`
			},
			"POST /plane/exec": func(c *sandboxCall) string {
				c.wantHeader("X-Access-Token", "box")
				c.wantHeader("Authorization", "")
				c.want("command", "run", "working_dir", "/work", "env.A", "1")
				return `{"exit_code":3,"stdout":"out"}`
			},
			"POST /plane/files": raw(file), "GET /plane/files": answers(sandboxTestFile),
			"DELETE /sandboxes/id1": answers(""),
			"GET /billing/summary":  answers(`{"credits_remaining_usd":8}`),
		}},
		{"miosa", 0, sandboxRoutes{
			"GET /credits/balance": answers(`{"balance":100}`),
			"POST /sandboxes":      answers(`{"id":"id1","state":"creating"}`),
			"GET /sandboxes/id1":   answers(`{"id":"id1","state":"running"}`),
			"POST /sandboxes/id1/exec": func(c *sandboxCall) string {
				c.want("command", shellWork, "timeout", 5.0)
				return `{"data":{"exit_code":3,"stdout":"out"}}`
			},
			"POST /sandboxes/id1/files": func(c *sandboxCall) string {
				c.want("path", file, "content", sandboxTestFile64)
				return `{}`
			},
			"GET /sandboxes/id1/files/read": answers(sandboxTestFile), "DELETE /sandboxes/id1": answers(""),
		}},
		{"groundbox", 3.5, sandboxRoutes{
			"GET /sandboxes": answers(`{}`),
			"POST /sandboxes": func(c *sandboxCall) string {
				c.want("cpus", 2.0, "memory_gb", 2.0)
				return `{"id":"id1","status":"queued"}`
			},
			"GET /sandboxes/id1": answers(`{"id":"id1","status":"running","cpus":2,"memory_gb":2}`),
			"POST /sandboxes/id1/exec": func(c *sandboxCall) string {
				c.want("cmd", "run", "cwd", "/work", "env.A", "1", "timeout_s", 5.0)
				return `{"exit_code":3,"stdout":"out","timed_out":false}`
			},
			"PUT /sandboxes/id1/files": raw(file), "GET /sandboxes/id1/files": answers(sandboxTestFile),
			"DELETE /sandboxes/id1": answers(""),
			"GET /account":          answers(`{"balance":{"total_micros":3000000},"trial":{"credit_left_micros":500000}}`),
		}},
	}
	if len(tests) != len(restSandboxes) {
		t.Errorf("%d of %d providers are tested", len(tests), len(restSandboxes))
	}
	for _, test := range tests {
		t.Run(test.engine, func(t *testing.T) {
			a := sandboxTestAdapter(test.engine, sandboxServer(t, test.routes), sandboxBearer, "key", nil)
			sandboxLifecycle(t, a, "id1", providers.SandboxCreateRequest{VCPUs: 2, MemoryMiB: 2048})
			if test.remaining > 0 {
				wantRemaining(t, a, test.remaining)
			} else if live, err := a.SandboxUsage(context.Background()); live != nil || err != nil {
				t.Fatalf("usage = %+v, %v, want none", live, err)
			}
		})
	}
}

// A provider that wants absolute paths gets one even for a relative path.
func TestRestSandboxResolvesRelativeFiles(t *testing.T) {
	base := sandboxServer(t, sandboxRoutes{
		"POST /sandboxes/id1/exec": func(c *sandboxCall) string {
			c.want("cmd", "pwd")
			return `{"exit_code":0,"stdout":"/home/runner\n"}`
		},
		"GET /sandboxes/id1/files": func(c *sandboxCall) string {
			c.wantQuery("path", "/home/runner/a/b.txt")
			return "text"
		},
	})
	data, err := sandboxTestAdapter("groundbox", base, sandboxBearer, "key", nil).ReadFile(context.Background(), "id1", "a/b.txt")
	if err != nil || string(data) != "text" {
		t.Fatalf("read = %q, %v", data, err)
	}
}

// A sandbox that never starts must not be left running at the provider.
func TestSandboxThatFailsToStartIsRemoved(t *testing.T) {
	removed := false
	base := sandboxServer(t, sandboxRoutes{
		"POST /sandboxes": answers(`{"id":"id1","status":"failed"}`),
		"DELETE /sandboxes/id1": func(*sandboxCall) string {
			removed = true
			return ""
		},
	})
	if _, err := sandboxTestAdapter("groundbox", base, sandboxBearer, "key", nil).CreateSandbox(context.Background(), providers.SandboxCreateRequest{}); err == nil || !removed {
		t.Fatalf("err = %v, removed = %v", err, removed)
	}
}
