package providers

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"time"

	"github.com/NeoLabs-Systems/neorouter/internal/devin"
)

// devinCallTimeout bounds one unary Devin call: a JWT mint, discovery, the
// quota or the sign-in's token exchange.
const devinCallTimeout = 30 * time.Second

// devinAnswerLimit caps a unary Devin answer.
const devinAnswerLimit = 5 << 20

// DevinPoster is a devin.Poster over the provider HTTP layer, so Devin's calls
// take the proxy pool and the private-network guard like every other provider
// call. publicOnly and owner are the account's (the zero values for a sign-in
// that has no account yet). A refusal comes back classified: a 401 or 403 is
// KindAuth, a network failure is what FromNetwork makes of it.
func DevinPoster(client *Client, publicOnly bool, owner string) devin.Poster {
	return func(ctx context.Context, rawURL string, body []byte, headers http.Header) ([]byte, error) {
		if client == nil {
			return nil, NewError(KindServer, "No HTTP client is configured for Devin.", ErrorOptions{})
		}
		response, err := client.Do(ctx, rawURL, Request{
			Method:     http.MethodPost,
			Headers:    headers,
			Body:       bytes.NewReader(body),
			Timeout:    devinCallTimeout,
			PublicOnly: publicOnly,
			Owner:      owner,
		})
		if err != nil {
			return nil, err
		}
		defer response.Body.Close()
		raw, err := io.ReadAll(io.LimitReader(response.Body, devinAnswerLimit))
		if err != nil {
			return nil, FromNetwork(err)
		}
		return raw, nil
	}
}
