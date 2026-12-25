package adapters

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/NeoLabs-Systems/neorouter/internal/providers"
)

func TestFreestyleSandboxAdapter(t *testing.T) {
	var pollCount atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer fs-secret" {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/v5/vms":
			_, _ = w.Write([]byte(`{"vms":[]}`))
		case r.Method == http.MethodPost && r.URL.Path == "/v5/vms":
			_, _ = w.Write([]byte(`{"vmId":"vm_abc","status":"running","vcpus":2,"memoryMib":2048}`))
		case r.Method == http.MethodPost && r.URL.Path == "/v5/vms/vm_abc/exec-await":
			w.WriteHeader(http.StatusAccepted)
			_, _ = w.Write([]byte(`{"execId":"exec_1"}`))
		case r.Method == http.MethodGet && r.URL.Path == "/v5/vms/vm_abc/exec/exec_1":
			if pollCount.Add(1) == 1 {
				w.WriteHeader(http.StatusAccepted)
				_, _ = w.Write([]byte(`{"status":"running"}`))
				return
			}
			_, _ = w.Write([]byte(`{"exitCode":0,"stdout":"hello freestyle\n","stderr":""}`))
		case r.Method == http.MethodPut && r.URL.Path == "/v5/vms/vm_abc/files":
			_, _ = w.Write([]byte(`{"ok":true}`))
		case r.Method == http.MethodGet && r.URL.Path == "/v5/vms/vm_abc/files":
			w.Header().Set("Content-Type", "application/octet-stream")
			_, _ = w.Write([]byte("file-body"))
		case r.Method == http.MethodDelete && r.URL.Path == "/v5/vms/vm_abc":
			w.WriteHeader(http.StatusNoContent)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	def := providers.Definition{
		ID:       "freestyle",
		Label:    "Freestyle",
		Category: providers.CategorySandbox,
		Adapter:  providers.AdapterSandbox,
		BaseURL:  srv.URL,
		Auth:     providers.Auth{Type: providers.AuthBearer},
		Sandbox:  &providers.SandboxSpec{Engine: "freestyle"},
	}
	adapter := NewSandboxAdapter(def, providers.AdapterDeps{
		HTTP:    providers.NewClient(providers.Options{}),
		Account: providers.Account{Secret: "fs-secret", BaseURL: srv.URL},
	})

	val, err := adapter.Validate(context.Background())
	if err != nil || val.Status != providers.ValidationHealthy {
		t.Fatalf("validate = %+v, %v", val, err)
	}
	inst, err := adapter.CreateSandbox(context.Background(), providers.SandboxCreateRequest{VCPUs: 2, MemoryMiB: 2048})
	if err != nil || inst.UpstreamID != "vm_abc" {
		t.Fatalf("create = %+v, %v", inst, err)
	}
	execRes, err := adapter.Exec(context.Background(), inst.UpstreamID, providers.SandboxExecRequest{Command: "echo hi", Timeout: 5 * time.Second})
	if err != nil || execRes.Stdout != "hello freestyle\n" || execRes.ExitCode != 0 {
		t.Fatalf("exec = %+v, %v", execRes, err)
	}
	if err := adapter.WriteFile(context.Background(), inst.UpstreamID, "hello.txt", []byte("file-body")); err != nil {
		t.Fatalf("writeFile: %v", err)
	}
	data, err := adapter.ReadFile(context.Background(), inst.UpstreamID, "hello.txt")
	if err != nil || string(data) != "file-body" {
		t.Fatalf("readFile = %q, %v", string(data), err)
	}
	if err := adapter.DeleteSandbox(context.Background(), inst.UpstreamID); err != nil {
		t.Fatalf("delete: %v", err)
	}
}

func TestDaytonaSandboxAdapter(t *testing.T) {
	var uploaded []byte
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer dtn-secret" {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/sandbox":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`[]`))
		case r.Method == http.MethodPost && r.URL.Path == "/sandbox":
			var body map[string]any
			_ = json.NewDecoder(r.Body).Decode(&body)
			if body["autoStopInterval"] != float64(10) {
				t.Errorf("autoStopInterval = %v, want 10", body["autoStopInterval"])
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"id":"dtn_123","state":"started","cpu":2,"memory":2}`))
		case r.Method == http.MethodPost && r.URL.Path == "/toolbox/dtn_123/toolbox/process/execute":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"exitCode":0,"result":"ok-daytona"}`))
		case r.Method == http.MethodPost && r.URL.Path == "/toolbox/dtn_123/toolbox/files/upload":
			file, _, err := r.FormFile("file")
			if err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			uploaded, _ = io.ReadAll(file)
			file.Close()
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"ok":true}`))
		case r.Method == http.MethodGet && r.URL.Path == "/toolbox/dtn_123/toolbox/files/download":
			_, _ = w.Write(uploaded)
		case r.Method == http.MethodDelete && r.URL.Path == "/sandbox/dtn_123":
			w.WriteHeader(http.StatusNoContent)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	def := providers.Definition{
		ID:       "daytona",
		Label:    "Daytona",
		Category: providers.CategorySandbox,
		Adapter:  providers.AdapterSandbox,
		BaseURL:  srv.URL,
		Auth:     providers.Auth{Type: providers.AuthBearer},
		Sandbox:  &providers.SandboxSpec{Engine: "daytona"},
	}
	adapter := NewSandboxAdapter(def, providers.AdapterDeps{
		HTTP:    providers.NewClient(providers.Options{}),
		Account: providers.Account{Secret: "dtn-secret", BaseURL: srv.URL},
	})

	val, err := adapter.Validate(context.Background())
	if err != nil || val.Status != providers.ValidationHealthy {
		t.Fatalf("validate = %+v, %v", val, err)
	}
	inst, err := adapter.CreateSandbox(context.Background(), providers.SandboxCreateRequest{VCPUs: 2, MemoryMiB: 2048, IdleTimeoutSec: 600})
	if err != nil || inst.UpstreamID != "dtn_123" {
		t.Fatalf("create = %+v, %v", inst, err)
	}
	execRes, err := adapter.Exec(context.Background(), inst.UpstreamID, providers.SandboxExecRequest{Command: "uname -a"})
	if err != nil || execRes.Stdout != "ok-daytona" {
		t.Fatalf("exec = %+v, %v", execRes, err)
	}
	if err := adapter.WriteFile(context.Background(), inst.UpstreamID, "/workspace/test.txt", []byte("daytona-data")); err != nil {
		t.Fatalf("writeFile: %v", err)
	}
	got, err := adapter.ReadFile(context.Background(), inst.UpstreamID, "/workspace/test.txt")
	if err != nil || string(got) != "daytona-data" {
		t.Fatalf("readFile = %q, %v", string(got), err)
	}
	if err := adapter.DeleteSandbox(context.Background(), inst.UpstreamID); err != nil {
		t.Fatalf("delete: %v", err)
	}
}
