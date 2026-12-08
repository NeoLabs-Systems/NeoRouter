// Package kit is what the assistant's tools share: calls into NeoRouter's own
// management API as the signed-in user, argument helpers and number formats.
//
// Tools call the same /api/v1 handlers the app uses, in-process, with the
// caller's session and space. Validation, permissions and side effects
// therefore stay in one place, and a tool is a thin description around a route.
package kit

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
)

type ctxKey struct{}

// caller is who the tools act as: the API handler and the headers that carry
// the user's session and space.
type caller struct {
	api    http.Handler
	header http.Header
}

// forwarded are the request headers a tool call repeats: the session, the space
// and the language.
var forwarded = []string{"Authorization", "X-NeoRouter-Space", "Accept-Language"}

// With returns ctx whose tool calls go to api as the user of r.
func With(ctx context.Context, api http.Handler, r *http.Request) context.Context {
	header := http.Header{}
	for _, name := range forwarded {
		if value := r.Header.Get(name); value != "" {
			header.Set(name, value)
		}
	}
	return context.WithValue(ctx, ctxKey{}, caller{api: api, header: header})
}

// APIError is a refusal from the API, worded for the model and the user.
type APIError struct {
	Status  int
	Code    string
	Message string
}

func (e *APIError) Error() string { return e.Message }

// IsStatus reports whether err is an API refusal with this status.
func IsStatus(err error, status int) bool {
	var apiErr *APIError
	return errors.As(err, &apiErr) && apiErr.Status == status
}

// Call sends one request to the management API and decodes the JSON answer.
// A body of nil sends none.
func Call(ctx context.Context, method, path string, body any) (any, error) {
	c, ok := ctx.Value(ctxKey{}).(caller)
	if !ok {
		return nil, errors.New("kit: no caller in context")
	}
	var reader io.Reader = http.NoBody
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		reader = bytes.NewReader(data)
	}
	r, err := http.NewRequestWithContext(ctx, method, path, reader)
	if err != nil {
		return nil, err
	}
	r.Header = c.header.Clone()
	if body != nil {
		r.Header.Set("Content-Type", "application/json")
	}
	w := httptest.NewRecorder()
	c.api.ServeHTTP(w, r)
	var out any
	if w.Body.Len() > 0 {
		if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
			return nil, fmt.Errorf("kit: %s %s answered %d with no JSON", method, path, w.Code)
		}
	}
	if w.Code >= 400 {
		return nil, refusal(w.Code, out)
	}
	return out, nil
}

// Get is Call with GET and an optional query.
func Get(ctx context.Context, path string, query url.Values) (any, error) {
	if len(query) > 0 {
		path += "?" + query.Encode()
	}
	return Call(ctx, http.MethodGet, path, nil)
}

// refusal reads the management error envelope.
func refusal(status int, body any) error {
	envelope := Obj(Obj(body)["error"])
	message := Str(envelope, "message")
	if message == "" {
		message = http.StatusText(status)
	}
	if details := envelope["details"]; details != nil {
		if data, err := json.Marshal(details); err == nil && len(data) < 600 {
			message += " Details: " + string(data)
		}
	}
	return &APIError{Status: status, Code: Str(envelope, "code"), Message: message}
}

// Path joins escaped segments onto a route: Path("/api/v1/keys", id).
func Path(base string, segments ...string) string {
	var b strings.Builder
	b.WriteString(base)
	for _, segment := range segments {
		b.WriteByte('/')
		b.WriteString(url.PathEscape(segment))
	}
	return b.String()
}
