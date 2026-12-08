package assistant

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/NeoLabs-Systems/neolabs-go/llm"
	"github.com/NeoLabs-Systems/neolabs-go/llm/openaichat"
	"github.com/NeoLabs-Systems/neolabs-go/llm/transport"
	"github.com/NeoLabs-Systems/neorouter/internal/httpserver"
	"github.com/NeoLabs-Systems/neorouter/internal/routerkeys"
)

// Model is the router model the assistant asks: the smartest route the owner's
// providers offer.
const Model = "auto:smart"

// keyName is the assistant key's name until the owner renames it.
const keyName = "NeoRouter assistant"

// key is the owner's assistant key, made on first use: free and plan models
// only, so the assistant never spends money unless the owner allows it.
func (s *Service) key(ownerID string) (*routerkeys.Row, error) {
	name, yes, no := keyName, true, false
	return s.opts.Keys.System(ownerID, routerkeys.SystemAssistant, routerkeys.Input{
		Name:      routerkeys.Field[string]{Set: true, Value: &name},
		AllowFree: routerkeys.Field[bool]{Set: true, Value: &yes},
		AllowPlan: routerkeys.Field[bool]{Set: true, Value: &yes},
		AllowPaid: routerkeys.Field[bool]{Set: true, Value: &no},
	})
}

// routerModel answers through the gateway in-process with the owner's
// assistant key. It reuses neolabs-go's OpenAI client for the message format;
// only the transport is swapped, so no request ever leaves the process.
type routerModel struct {
	s       *Service
	ownerID string
}

func (m routerModel) Chat(ctx context.Context, msgs []llm.Message, tools []llm.Tool) (*llm.Result, error) {
	row, err := m.s.key(m.ownerID)
	if err != nil {
		return nil, err
	}
	client := &http.Client{Transport: inProcess{complete: m.s.opts.Complete, row: row}}
	provider := openaichat.NewNeoRouter(transport.Config{BaseURL: "http://neorouter.internal", APIKey: "in-process", HTTPClient: client}, nil)
	return provider.Chat(ctx, msgs, tools, llm.Options{Model: Model})
}

// inProcess is an http.RoundTripper that hands chat completions to the gateway.
type inProcess struct {
	complete func(context.Context, *routerkeys.Row, []byte) ([]byte, error)
	row      *routerkeys.Row
}

func (t inProcess) RoundTrip(r *http.Request) (*http.Response, error) {
	var body []byte
	if r.Body != nil {
		var err error
		if body, err = io.ReadAll(r.Body); err != nil {
			return nil, err
		}
		_ = r.Body.Close()
	}
	status := http.StatusOK
	out, err := t.complete(r.Context(), t.row, body)
	if err != nil {
		var apiErr *httpserver.HttpError
		if !errors.As(err, &apiErr) {
			return nil, err
		}
		status = apiErr.Status
		out, _ = json.Marshal(map[string]any{"error": map[string]any{"code": apiErr.Code, "message": apiErr.Message}})
	}
	return &http.Response{
		StatusCode: status,
		Status:     http.StatusText(status),
		Header:     http.Header{"Content-Type": {"application/json"}},
		Body:       io.NopCloser(bytes.NewReader(out)),
		Request:    r,
	}, nil
}
