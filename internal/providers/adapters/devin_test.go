package adapters

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"net/http"
	"sync/atomic"
	"testing"

	"github.com/NeoLabs-Systems/neorouter/internal/devin"
	"github.com/NeoLabs-Systems/neorouter/internal/providers"
)

// Devin: the adapter mints through the account's HTTP client, routes a listed
// id to the wire uid of the requested level, lists prices only as Devin states
// them, and reports every failure as a classified provider error.

const devinSecret = "devin-session-token$test"

// pbBytes, pbVarint and pbString hand-encode the few protobuf fields the fake
// server answers with.
func pbBytes(field int, value []byte) []byte {
	out := binary.AppendUvarint(nil, uint64(field<<3|2))
	out = binary.AppendUvarint(out, uint64(len(value)))
	return append(out, value...)
}

func pbVarint(field int, value uint64) []byte {
	return binary.AppendUvarint(binary.AppendUvarint(nil, uint64(field<<3)), value)
}

func pbString(field int, value string) []byte { return pbBytes(field, []byte(value)) }

// devinTrailer is a Connect end-of-stream frame carrying an error.
func devinTrailer(message string) []byte {
	payload, _ := json.Marshal(map[string]any{"error": map[string]any{"code": "x", "message": message}})
	out := []byte{2, 0, 0, 0, 0}
	binary.BigEndian.PutUint32(out[1:5], uint32(len(payload)))
	return append(out, payload...)
}

// fakeDevin is a Devin transport host: the JWT mint, discovery and chat.
type fakeDevin struct {
	mints     atomic.Int32
	mint      func(w http.ResponseWriter)
	discovery func(w http.ResponseWriter)
	chat      func(w http.ResponseWriter)
	lastChat  atomic.Value
}

func newFakeDevin(t *testing.T) (*fakeDevin, *chatProvider) {
	fake := &fakeDevin{
		mint: func(w http.ResponseWriter) { _, _ = w.Write(pbString(1, "jwt-1")) },
		discovery: func(w http.ResponseWriter) {
			w.WriteHeader(http.StatusInternalServerError)
		},
		chat: func(w http.ResponseWriter) {
			_, _ = w.Write(devin.FrameConnect(pbString(3, "hello")))
			_, _ = w.Write(devin.FrameConnect(pbVarint(5, 1)))
		},
	}
	upstream := newChatProvider(t, func(w http.ResponseWriter, r *http.Request, call chatCall) {
		switch r.URL.Path {
		case "/exa.auth_pb.AuthService/GetUserJwt":
			fake.mints.Add(1)
			fake.mint(w)
		case "/exa.api_server_pb.ApiServerService/GetCliModelConfigs":
			fake.discovery(w)
		case devinChatPath:
			fake.lastChat.Store(call.raw)
			fake.chat(w)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	})
	return fake, upstream
}

func devinTestAdapter(t *testing.T, upstream *chatProvider) (*devinAdapter, *devin.SignIn) {
	t.Helper()
	signIn := devin.NewSignIn()
	signIn.Base = upstream.url()
	return newDevin(chatDefinition(t, "devin"), chatDeps{baseURL: upstream.url(), secret: devinSecret}.deps(), signIn), signIn
}

// chatPayload is the decoded protobuf of the last chat request.
func (f *fakeDevin) chatPayload(t *testing.T) []byte {
	t.Helper()
	raw, _ := f.lastChat.Load().([]byte)
	frames, _, err := devin.ParseFrames(raw)
	if err != nil || len(frames) != 1 {
		t.Fatalf("chat request is not one Connect frame: %v", err)
	}
	return frames[0].Payload
}

func TestDevinListingPricesOnlyWhatDevinStates(t *testing.T) {
	free := devinListing(devin.CollapsedModel{ID: "swe-2", CostKnown: true})
	if !free.PriceKnown || !free.FreeHint || free.PriceIn == nil || *free.PriceIn != 0 {
		t.Fatalf("a model Devin prices at zero should be free: %+v", free)
	}
	metered := devinListing(devin.CollapsedModel{ID: "claude-lane-lightning", InputCost: 3, OutputCost: 15, CostKnown: true})
	if !metered.PriceKnown || metered.FreeHint || *metered.PriceOut != 15 {
		t.Fatalf("a metered lane must carry its price and not be free: %+v", metered)
	}
	unknown := devinListing(devin.CollapsedModel{ID: "mystery"})
	if unknown.PriceKnown || unknown.FreeHint || unknown.PriceIn != nil {
		t.Fatalf("a model with no stated price must stay unknown: %+v", unknown)
	}
	for _, model := range devinFallbackModels() {
		if model.PriceKnown || model.FreeHint {
			t.Fatalf("the seed catalogue must not claim a price: %+v", model)
		}
	}
}

func TestDevinRoutesAListedIDToItsWireUID(t *testing.T) {
	fake, upstream := newFakeDevin(t)
	adapter, signIn := devinTestAdapter(t, upstream)
	signIn.RememberModels(devinSecret, []devin.CollapsedModel{{
		ID: "claude-lane", DefaultUID: "uid-default",
		Routing: map[string]string{"high": "uid-high"},
	}})

	if _, err := adapter.Chat(context.Background(), chatRequest(t, `{"messages":[{"role":"user","content":"hi"}],"reasoning_effort":"high"}`), providers.Call{ModelID: "claude-lane"}); err != nil {
		t.Fatalf("chat: %v", err)
	}
	if payload := fake.chatPayload(t); !bytes.Contains(payload, []byte("uid-high")) {
		t.Fatal("reasoning_effort high did not reach the wire as the high uid")
	}
	if _, err := adapter.Chat(context.Background(), chatRequest(t, `{"messages":[{"role":"user","content":"hi"}]}`), providers.Call{ModelID: "devin/claude-lane"}); err != nil {
		t.Fatalf("chat: %v", err)
	}
	payload := fake.chatPayload(t)
	if !bytes.Contains(payload, []byte("uid-default")) || bytes.Contains(payload, []byte("claude-lane")) {
		t.Fatal("a listed id without a level must be sent as the default uid, never as the collapsed id")
	}
	if got := fake.mints.Load(); got != 1 {
		t.Fatalf("minted %d JWTs for two calls, want 1", got)
	}
}

func TestDevinMintFailuresAreClassified(t *testing.T) {
	cases := []struct {
		name string
		mint func(w http.ResponseWriter)
		want providers.Kind
	}{
		{"refused", func(w http.ResponseWriter) { w.WriteHeader(http.StatusUnauthorized) }, providers.KindAuth},
		{"no jwt", func(w http.ResponseWriter) { _, _ = w.Write(nil) }, providers.KindAuth},
		{"outage", func(w http.ResponseWriter) { w.WriteHeader(http.StatusServiceUnavailable) }, providers.KindServer},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			fake, upstream := newFakeDevin(t)
			fake.mint = testCase.mint
			adapter, _ := devinTestAdapter(t, upstream)
			_, err := adapter.Chat(context.Background(), chatRequest(t, `{"messages":[{"role":"user","content":"hi"}]}`), providers.Call{ModelID: "swe-2"})
			classified := providers.AsProviderError(err)
			if classified == nil || classified.Kind != testCase.want {
				t.Fatalf("err = %v, want kind %s", err, testCase.want)
			}
		})
	}
}

func TestDevinStreamFailuresAreClassifiedAndForgetTheJWT(t *testing.T) {
	fake, upstream := newFakeDevin(t)
	fake.chat = func(w http.ResponseWriter) { _, _ = w.Write(devinTrailer("unauthenticated: token expired")) }
	adapter, _ := devinTestAdapter(t, upstream)
	var failure error
	for _, err := range adapter.Stream(context.Background(), chatRequest(t, `{"messages":[{"role":"user","content":"hi"}]}`), providers.Call{ModelID: "swe-2"}) {
		if err != nil {
			failure = err
		}
	}
	if classified := providers.AsProviderError(failure); classified == nil || classified.Kind != providers.KindAuth {
		t.Fatalf("err = %v (%T), want a KindAuth provider error", failure, failure)
	}
	if _, err := adapter.Chat(context.Background(), chatRequest(t, `{"messages":[{"role":"user","content":"hi"}]}`), providers.Call{ModelID: "swe-2"}); err == nil {
		t.Fatal("the fake keeps refusing; chat should fail")
	}
	if got := fake.mints.Load(); got != 2 {
		t.Fatalf("mints = %d, want the refused JWT forgotten and minted again", got)
	}
}

func TestDevinToolTurnFinishesAsToolCalls(t *testing.T) {
	fake, upstream := newFakeDevin(t)
	fake.chat = func(w http.ResponseWriter) {
		_, _ = w.Write(devin.FrameConnect(pbBytes(6, append(append(pbString(1, "call_1"), pbString(2, "lookup")...), pbString(3, `{"q":1}`)...))))
		_, _ = w.Write(devin.FrameConnect(pbBytes(7, append(pbVarint(2, 5), pbVarint(3, 2)...))))
		_, _ = w.Write(devin.FrameConnect(pbVarint(5, 1)))
	}
	adapter, _ := devinTestAdapter(t, upstream)
	result, err := adapter.Chat(context.Background(), chatRequest(t, `{"messages":[{"role":"user","content":"hi"}]}`), providers.Call{ModelID: "swe-2"})
	if err != nil {
		t.Fatalf("chat: %v", err)
	}
	choice := chatPath(t, decodedChatResult(t, result.Body), "choices").([]any)[0].(map[string]any)
	if choice["finish_reason"] != "tool_calls" {
		t.Fatalf("finish_reason = %v, want tool_calls", choice["finish_reason"])
	}
}

func TestDevinCutOffStreamIsTruncated(t *testing.T) {
	fake, upstream := newFakeDevin(t)
	fake.chat = func(w http.ResponseWriter) { _, _ = w.Write(devin.FrameConnect(pbString(3, "half an ans"))) }
	adapter, _ := devinTestAdapter(t, upstream)
	_, err := adapter.Chat(context.Background(), chatRequest(t, `{"messages":[{"role":"user","content":"hi"}]}`), providers.Call{ModelID: "swe-2"})
	if classified := providers.AsProviderError(err); classified == nil || classified.Kind != providers.KindTruncated {
		t.Fatalf("err = %v, want KindTruncated", err)
	}
}

func TestDevinListingFailsOnARefusedSignInButNotOnAnOutage(t *testing.T) {
	fake, upstream := newFakeDevin(t)
	adapter, _ := devinTestAdapter(t, upstream)
	models, err := adapter.ListModels(context.Background())
	if err != nil || len(models) == 0 {
		t.Fatalf("an unavailable discovery should list the seed catalogue: %v, %v", models, err)
	}
	fake.discovery = func(w http.ResponseWriter) { w.WriteHeader(http.StatusUnauthorized) }
	if _, err := adapter.ListModels(context.Background()); providers.KindOf(err) != providers.KindAuth {
		t.Fatalf("err = %v, want a refused sign-in to fail the listing", err)
	}
	verdict, _ := adapter.Validate(context.Background())
	if verdict.Status == providers.ValidationHealthy {
		t.Fatal("Validate passed a sign-in Devin refuses")
	}
}
