package gateway

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/NeoLabs-Systems/neorouter/internal/httpserver"
)

func TestCompleteRunsThroughTheGatewayWithAStoredKey(t *testing.T) {
	f := newFixture(t, nil)
	f.mockProvider("mock", "free_tier", "ok-alpha")
	_, public := f.key(nil)
	row, err := f.keys.Row(f.userID, public.ID)
	if err != nil {
		t.Fatal(err)
	}
	out, err := f.service.Complete(context.Background(), row,
		[]byte(`{"model":"auto","stream":true,"messages":[{"role":"user","content":"hi"}]}`))
	if err != nil {
		t.Fatal(err)
	}
	var reply struct {
		Choices []struct {
			Message struct{ Content string } `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(out, &reply); err != nil || len(reply.Choices) != 1 || reply.Choices[0].Message.Content == "" {
		t.Fatalf("reply = %s (%v)", out, err)
	}

	_, err = f.service.Complete(context.Background(), row,
		[]byte(`{"model":"nobody/nothing","messages":[{"role":"user","content":"hi"}]}`))
	var apiErr *httpserver.HttpError
	if !errors.As(err, &apiErr) || apiErr.Status < 400 {
		t.Fatalf("unknown model = %v, want an API error", err)
	}
}
