package app

// Copilot's sign-in service speaks its own tiny Request/Response shape so the
// internal/copilot package never has to import the provider HTTP layer. This file
// is the one place the two meet: the provider client does the actual call, and the
// answer is handed back in the shape Copilot's service expects.
//
// Everything the sign-in sends is a GitHub device-flow call — a form post to
// github.com or a bearer mint to the Copilot token endpoint — so the mapping is
// plain: form or JSON body in, decoded body out.

import (
	"context"
	"strings"

	"github.com/NeoLabs-Systems/neorouter/internal/copilot"
	"github.com/NeoLabs-Systems/neorouter/internal/providers"
)

// copilotHTTP adapts *providers.Client to copilot.HTTPClient.
type copilotHTTP struct {
	inner *providers.Client
}

// Request performs one sign-in call and returns the decoded answer. The sign-in
// only reads a status and a body, so nothing else is carried across.
func (c copilotHTTP) Request(ctx context.Context, rawURL string, req copilot.Request) (*copilot.Response, error) {
	upstream := providers.Request{
		Method:      req.Method,
		Headers:     req.Headers,
		JSON:        req.JSON,
		ContentType: req.ContentType,
		Timeout:     req.Timeout,
	}
	if req.Body != "" {
		upstream.Body = strings.NewReader(req.Body)
	}
	response, err := c.inner.Request(ctx, rawURL, upstream)
	if err != nil {
		return nil, err
	}
	return &copilot.Response{Status: response.Status, Headers: response.Headers, Data: response.Data}, nil
}
