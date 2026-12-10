package app

// Copilot's sign-in service speaks its own small Request/Response shape so the
// internal/copilot package never has to import the provider HTTP layer. This
// file is the one place the two meet: the provider client does the call, and
// the answer is handed back in the shape Copilot's service expects.
//
// The sign-in reads GitHub's refusals (a pending device code, a missing plan,
// a rate limit), so a non-2xx answer is passed back as a status and a body
// rather than as an error. Only a transport failure is an error.

import (
	"context"
	"encoding/json"
	"io"
	"strings"

	"github.com/NeoLabs-Systems/neorouter/internal/copilot"
	"github.com/NeoLabs-Systems/neorouter/internal/providers"
)

// copilotAnswerLimit caps one sign-in answer.
const copilotAnswerLimit = 1 << 20

// copilotHTTP adapts *providers.Client to copilot.HTTPClient.
type copilotHTTP struct {
	inner *providers.Client
}

// Request performs one sign-in call.
func (c copilotHTTP) Request(ctx context.Context, rawURL string, req copilot.Request) (*copilot.Response, error) {
	upstream := providers.Request{
		Method:      req.Method,
		Headers:     req.Headers,
		ContentType: req.ContentType,
		Timeout:     req.Timeout,
	}
	if req.Body != "" {
		upstream.Body = strings.NewReader(req.Body)
	}
	response, err := c.inner.Do(ctx, rawURL, upstream)
	if err != nil {
		if refused := providers.AsProviderError(err); refused != nil && refused.Status != 0 {
			return &copilot.Response{Status: refused.Status, Headers: refused.Headers, Body: rawBody(refused.Body)}, nil
		}
		return nil, err
	}
	defer response.Body.Close()
	body, err := io.ReadAll(io.LimitReader(response.Body, copilotAnswerLimit))
	if err != nil {
		return nil, providers.FromNetwork(err)
	}
	return &copilot.Response{Status: response.StatusCode, Headers: response.Header, Body: body}, nil
}

// rawBody turns a classified refusal's decoded body back into bytes.
func rawBody(body any) []byte {
	switch value := body.(type) {
	case nil:
		return nil
	case string:
		return []byte(value)
	case []byte:
		return value
	}
	raw, _ := json.Marshal(body)
	return raw
}
