package adapters

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/aws/smithy-go/eventstream"
	pb "github.com/modal-labs/modal-client/go/proto/modal_proto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"

	"github.com/NeoLabs-Systems/neorouter/internal/providers"
)

func sandboxTestAdapter(engine, baseURL string, auth providers.Auth, secret string, options map[string]any) *SandboxAdapter {
	return NewSandboxAdapter(providers.Definition{
		ID: engine, Label: engine, Category: providers.CategorySandbox, Adapter: providers.AdapterSandbox,
		BaseURL: baseURL, Auth: auth, Sandbox: &providers.SandboxSpec{Engine: engine},
		Fields: []providers.Field{{Key: "tokenId", Label: "Token ID"}, {Key: "accessKeyId", Label: "Access key ID"}, {Key: "region", Label: "Region"}},
	}, providers.AdapterDeps{
		HTTP: providers.NewClient(providers.Options{}),
		// An address saved before the definition was corrected must not be used.
		Account: providers.Account{Secret: secret, BaseURL: "http://127.0.0.1:1", Options: options},
	})
}

func TestUpstashSandboxAdapter(t *testing.T) {
	files := map[string]string{}
	reads := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Header.Get("X-Box-Api-Key") != "box-key" || r.Header.Get("Authorization") != "" {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"error":"Invalid box API key"}`))
			return
		}
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		switch r.Method + " " + r.URL.Path {
		case "GET /v2/box":
			_, _ = w.Write([]byte(`[]`))
		case "POST /v2/box":
			if body["size"] != "medium" {
				t.Errorf("size = %v, want medium", body["size"])
			}
			_, _ = w.Write([]byte(`{"id":"b1","status":"creating","size":"medium"}`))
		case "GET /v2/box/b1":
			reads++
			_, _ = w.Write([]byte(`{"id":"b1","status":"idle","size":"medium","runtime":"node","total_cpu_ns":2500000000}`))
		case "POST /v2/box/b1/exec":
			command := body["command"].([]any)
			if command[0] != "sh" || command[2] != "export A='it'\\''s'\necho \"$A\"" || body["folder"] != "app" {
				t.Errorf("exec body = %v", body)
			}
			_, _ = w.Write([]byte(`{"exit_code":3,"output":"it's","error":"warn"}`))
		case "POST /v2/box/b1/files/write":
			files[body["path"].(string)] = body["content"].(string)
			_, _ = w.Write([]byte(`{}`))
		case "GET /v2/box/b1/files/read":
			_ = json.NewEncoder(w).Encode(map[string]string{"content": files[r.URL.Query().Get("path")]})
		default:
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"error":"not found"}`))
		}
	}))
	defer srv.Close()
	auth := providers.Auth{Type: providers.AuthHeader, Header: "X-Box-Api-Key"}
	ctx := context.Background()

	if v, _ := sandboxTestAdapter("upstash", srv.URL, auth, "wrong", nil).Validate(ctx); v.Status != providers.ValidationInvalid {
		t.Fatalf("wrong key: %+v", v)
	}
	a := sandboxTestAdapter("upstash", srv.URL, auth, "box-key", nil)
	if v, _ := a.Validate(ctx); v.Status != providers.ValidationHealthy {
		t.Fatalf("validate: %s %s", v.Status, deref(v.Message))
	}
	box, err := a.CreateSandbox(ctx, providers.SandboxCreateRequest{VCPUs: 2, MemoryMiB: 6000})
	if err != nil || box.UpstreamID != "b1" || box.VCPUs != 4 || box.MemoryMiB != 8192 || reads != 1 {
		t.Fatalf("create = %+v, %v after %d reads", box, err, reads)
	}
	result, err := a.Exec(ctx, "b1", providers.SandboxExecRequest{Command: `echo "$A"`, Cwd: "/workspace/home/app", Env: map[string]string{"A": "it's"}})
	if err != nil || result.ExitCode != 3 || result.Stdout != "it's" || result.Stderr != "warn" {
		t.Fatalf("exec = %+v, %v", result, err)
	}
	data := []byte{0, 1, 0xff}
	if err := a.WriteFile(ctx, "b1", "x.bin", data); err != nil {
		t.Fatal(err)
	}
	if files["/workspace/home/x.bin"] != base64.StdEncoding.EncodeToString(data) {
		t.Fatalf("written files: %v", files)
	}
	if got, err := a.ReadFile(ctx, "b1", "x.bin"); err != nil || !bytes.Equal(got, data) {
		t.Fatalf("read = %v, %v", got, err)
	}
	if seconds, ok, err := a.SandboxCPUSeconds(ctx, "b1"); err != nil || !ok || seconds != 2.5 {
		t.Fatalf("cpu seconds = %v, %v, %v", seconds, ok, err)
	}
	if err := a.DeleteSandbox(ctx, "gone"); err != nil {
		t.Fatalf("deleting a box that is gone: %v", err)
	}
}

func TestAgentcoreSandboxAdapter(t *testing.T) {
	event := func(w http.ResponseWriter, payload string) {
		message := eventstream.Message{Payload: []byte(payload)}
		message.Headers.Set(":message-type", eventstream.StringValue("event"))
		message.Headers.Set(":event-type", eventstream.StringValue("result"))
		message.Headers.Set(":content-type", eventstream.StringValue("application/json"))
		if err := eventstream.NewEncoder().Encode(w, message); err != nil {
			t.Error(err)
		}
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authorization := r.Header.Get("Authorization")
		if strings.HasPrefix(r.URL.Path, "/freetier") && strings.Contains(authorization, "/us-east-1/freetier/") {
			w.Header().Set("Content-Type", "application/x-amz-json-1.0")
			_, _ = w.Write([]byte(`{"accountId":"1","accountPlanType":"FREE","accountPlanStatus":"ACTIVE","accountPlanRemainingCredits":{"amount":87.5,"unit":"USD"}}`))
			return
		}
		if !strings.Contains(authorization, "Credential=AKIATEST/") || !strings.Contains(authorization, "/eu-west-1/bedrock-agentcore/") {
			w.Header().Set("X-Amzn-Errortype", "AccessDeniedException")
			w.WriteHeader(http.StatusForbidden)
			_, _ = w.Write([]byte(`{"message":"denied"}`))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		var body struct {
			Name      string         `json:"name"`
			Arguments map[string]any `json:"arguments"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		switch strings.TrimPrefix(r.URL.Path, "/code-interpreters/aws.codeinterpreter.v1") {
		case "/sessions/list":
			_, _ = w.Write([]byte(`{"items":[]}`))
		case "/sessions/start":
			_, _ = w.Write([]byte(`{"codeInterpreterIdentifier":"aws.codeinterpreter.v1","sessionId":"s1","createdAt":"2026-12-26T00:00:00Z"}`))
		case "/sessions/get":
			_, _ = w.Write([]byte(`{"codeInterpreterIdentifier":"aws.codeinterpreter.v1","sessionId":"s1","createdAt":"2026-12-26T00:00:00Z","status":"TERMINATED"}`))
		case "/sessions/stop":
			w.Header().Set("X-Amzn-Errortype", "ResourceNotFoundException")
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"message":"no such session"}`))
		case "/tools/invoke":
			w.Header().Set("Content-Type", "application/vnd.amazon.eventstream")
			switch body.Name {
			case "executeCommand":
				if body.Arguments["command"] != "sh -c 'cd '\\''/tmp'\\'' || exit 1\nls'" {
					t.Errorf("command = %q", body.Arguments["command"])
				}
				event(w, `{"content":[{"type":"text","text":"a"}],"isError":true,"structuredContent":{"stdout":"a","stderr":"b","exitCode":2}}`)
			case "readFiles":
				event(w, `{"content":[{"type":"resource","resource":{"type":"blob","uri":"file:///x","blob":"AAH/"}}]}`)
			case "writeFiles":
				event(w, `{"content":[{"type":"text","text":"disk full"}],"isError":true}`)
			}
		}
	}))
	defer srv.Close()
	ctx := context.Background()
	options := map[string]any{"accessKeyId": "AKIATEST", "region": "eu-west-1"}

	if v, _ := sandboxTestAdapter("agentcore", srv.URL, providers.Auth{}, "s", nil).Validate(ctx); v.Status != providers.ValidationInvalid || !strings.Contains(*v.Message, "Access key ID") {
		t.Fatalf("missing ID: %+v", v)
	}
	if v, _ := sandboxTestAdapter("agentcore", srv.URL, providers.Auth{}, "s", map[string]any{"accessKeyId": "other", "region": "eu-west-1"}).Validate(ctx); v.Status != providers.ValidationInvalid {
		t.Fatalf("wrong ID: %+v", v)
	}
	a := sandboxTestAdapter("agentcore", srv.URL, providers.Auth{}, "s", options)
	if v, _ := a.Validate(ctx); v.Status != providers.ValidationHealthy {
		t.Fatalf("validate: %s %s", v.Status, deref(v.Message))
	}
	session, err := a.CreateSandbox(ctx, providers.SandboxCreateRequest{})
	if err != nil || session.UpstreamID != "s1" {
		t.Fatalf("create = %+v, %v", session, err)
	}
	if state, err := a.GetSandbox(ctx, "s1"); err != nil || state.Status != "stopped" {
		t.Fatalf("get = %+v, %v", state, err)
	}
	result, err := a.Exec(ctx, "s1", providers.SandboxExecRequest{Command: "ls", Cwd: "/tmp"})
	if err != nil || result.ExitCode != 2 || result.Stdout != "a" || result.Stderr != "b" {
		t.Fatalf("exec = %+v, %v", result, err)
	}
	if data, err := a.ReadFile(ctx, "s1", "x"); err != nil || !bytes.Equal(data, []byte{0, 1, 0xff}) {
		t.Fatalf("read = %v, %v", data, err)
	}
	if err := a.WriteFile(ctx, "s1", "x", []byte("y")); err == nil || !strings.Contains(err.Error(), "disk full") {
		t.Fatalf("write error = %v", err)
	}
	previous := awsFreeTier
	awsFreeTier = srv.URL + "/freetier"
	defer func() { awsFreeTier = previous }()
	wantRemaining(t, a, 87.5)
	if err := a.DeleteSandbox(ctx, "s1"); err != nil {
		t.Fatalf("deleting a session that is gone: %v", err)
	}
}

// fakeModal answers the control-plane calls the engine makes.
type fakeModal struct {
	pb.UnimplementedModalClientServer
	created *pb.SandboxCreateV2Request
	stopped string
}

func modalTestAuth(ctx context.Context) error {
	md, _ := metadata.FromIncomingContext(ctx)
	if strings.Join(md.Get("x-modal-token-id"), "") != "ak-id" || strings.Join(md.Get("x-modal-token-secret"), "") != "as-secret" {
		return status.Error(codes.Unauthenticated, "Token ID is invalid")
	}
	return nil
}

func (f *fakeModal) AuthTokenGet(context.Context, *pb.AuthTokenGetRequest) (*pb.AuthTokenGetResponse, error) {
	claims := base64.RawURLEncoding.EncodeToString([]byte(`{"exp":9999999999}`))
	return pb.AuthTokenGetResponse_builder{Token: "e30." + claims + ".c2ln"}.Build(), nil
}

func (f *fakeModal) EnvironmentList(context.Context, *emptypb.Empty) (*pb.EnvironmentListResponse, error) {
	return pb.EnvironmentListResponse_builder{}.Build(), nil
}

func (f *fakeModal) EnvironmentGetOrCreate(context.Context, *pb.EnvironmentGetOrCreateRequest) (*pb.EnvironmentGetOrCreateResponse, error) {
	return pb.EnvironmentGetOrCreateResponse_builder{
		EnvironmentId: "en-1",
		Metadata:      pb.EnvironmentMetadata_builder{Name: "main", Settings: pb.EnvironmentSettings_builder{ImageBuilderVersion: "2025.06"}.Build()}.Build(),
	}.Build(), nil
}

func (f *fakeModal) AppGetOrCreate(context.Context, *pb.AppGetOrCreateRequest) (*pb.AppGetOrCreateResponse, error) {
	return pb.AppGetOrCreateResponse_builder{AppId: "ap-1"}.Build(), nil
}

func (f *fakeModal) ImageGetOrCreate(context.Context, *pb.ImageGetOrCreateRequest) (*pb.ImageGetOrCreateResponse, error) {
	return pb.ImageGetOrCreateResponse_builder{
		ImageId: "im-1",
		Result:  pb.GenericResult_builder{Status: pb.GenericResult_GENERIC_STATUS_SUCCESS}.Build(),
	}.Build(), nil
}

func (f *fakeModal) SandboxCreateV2(_ context.Context, req *pb.SandboxCreateV2Request) (*pb.SandboxCreateV2Response, error) {
	f.created = req
	return pb.SandboxCreateV2Response_builder{SandboxId: "sb-1", TaskId: "ta-1"}.Build(), nil
}

func (f *fakeModal) SandboxTerminateV2(_ context.Context, req *pb.SandboxTerminateRequest) (*pb.SandboxTerminateResponse, error) {
	f.stopped = req.GetSandboxId()
	return pb.SandboxTerminateResponse_builder{}.Build(), nil
}

func (f *fakeModal) WorkspaceBillingSummary(context.Context, *pb.WorkspaceBillingSummaryRequest) (*pb.WorkspaceBillingSummaryResponse, error) {
	return pb.WorkspaceBillingSummaryResponse_builder{MeteredCost: "12.5"}.Build(), nil
}

func TestModalSandboxAdapter(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	fake := &fakeModal{}
	server := grpc.NewServer(grpc.UnaryInterceptor(func(ctx context.Context, req any, _ *grpc.UnaryServerInfo, next grpc.UnaryHandler) (any, error) {
		if err := modalTestAuth(ctx); err != nil {
			return nil, err
		}
		return next(ctx, req)
	}))
	pb.RegisterModalClientServer(server, fake)
	go func() { _ = server.Serve(listener) }()
	defer server.Stop()
	t.Setenv("MODAL_SERVER_URL", "http://"+listener.Addr().String())
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	if v, _ := sandboxTestAdapter("modal", "", providers.Auth{}, "as-secret", nil).Validate(ctx); v.Status != providers.ValidationInvalid || !strings.Contains(*v.Message, "Token ID") {
		t.Fatalf("missing ID: %+v", v)
	}
	options := map[string]any{"tokenId": "ak-id"}
	if v, _ := sandboxTestAdapter("modal", "", providers.Auth{}, "as-wrong", options).Validate(ctx); v.Status != providers.ValidationInvalid {
		t.Fatalf("wrong secret: %+v", v)
	}
	a := sandboxTestAdapter("modal", "", providers.Auth{}, "as-secret", options)
	if v, _ := a.Validate(ctx); v.Status != providers.ValidationHealthy {
		t.Fatalf("validate: %s %s", v.Status, deref(v.Message))
	}
	sandbox, err := a.CreateSandbox(ctx, providers.SandboxCreateRequest{VCPUs: 2, MemoryMiB: 2048, IdleTimeoutSec: 600})
	if err != nil || sandbox.UpstreamID != "sb-1" {
		t.Fatalf("create = %+v, %v", sandbox, err)
	}
	definition := fake.created.GetDefinition()
	if definition.GetResources().GetMilliCpu() != 1000 || definition.GetResources().GetMemoryMb() != 2048 || definition.GetTimeoutSecs() != 9*3600 {
		t.Fatalf("created with %v", definition)
	}
	previous := modalServer
	modalServer.address, modalServer.credentials = listener.Addr().String(), insecure.NewCredentials()
	defer func() { modalServer = previous }()
	if live, err := a.SandboxUsage(ctx); err != nil || *live.UsedUSD != 12.5 {
		t.Fatalf("usage = %+v, %v", live, err)
	}
	if err := a.DeleteSandbox(ctx, "sb-1"); err != nil || fake.stopped != "sb-1" {
		t.Fatalf("delete %q: %v", fake.stopped, err)
	}
}

func deref(text *string) string {
	if text == nil {
		return ""
	}
	return *text
}
