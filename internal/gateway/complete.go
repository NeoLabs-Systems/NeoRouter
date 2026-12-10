package gateway

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/NeoLabs-Systems/neorouter/internal/httpserver"
	"github.com/NeoLabs-Systems/neorouter/internal/routerkeys"
)

// Complete runs one OpenAI chat completion through the full gateway pipeline
// (routing, limits, privacy, usage) with a stored key, inside the server: for
// features that call the router themselves, such as the in-app assistant. body
// is a chat.completions request; "stream" is forced off. A refusal or upstream
// failure comes back as an *httpserver.HttpError.
func (s *Service) Complete(ctx context.Context, row *routerkeys.Row, body []byte) ([]byte, error) {
	if row == nil || row.RevokedAt != nil {
		return nil, httpserver.New(http.StatusBadRequest, "KEY_REVOKED", "This router key is revoked.")
	}
	chat, err := parseObject(body)
	if err != nil {
		return nil, fmt.Errorf("gateway: complete: %w", err)
	}
	chat.Set("stream", false)
	r, err := http.NewRequestWithContext(ctx, http.MethodPost, "/v1/chat/completions", http.NoBody)
	if err != nil {
		return nil, err
	}
	w := newCaptureWriter()
	run := executeRun{
		service:    s,
		w:          w,
		r:          r,
		key:        keyFromRow(row),
		dialect:    dialectOpenAIChat,
		body:       chat,
		management: true,
	}
	if err := run.execute(); err != nil {
		return nil, err
	}
	if w.status >= 400 {
		return nil, capturedError(w)
	}
	return w.body, nil
}

// capturedError turns an error the pipeline wrote instead of returning into an
// *httpserver.HttpError.
func capturedError(w *captureWriter) error {
	var envelope struct {
		Error struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	_ = json.Unmarshal(bytes.TrimSpace(w.body), &envelope)
	if envelope.Error.Message == "" {
		envelope.Error.Message = http.StatusText(w.status)
	}
	if envelope.Error.Code == "" {
		envelope.Error.Code = "UPSTREAM_ERROR"
	}
	return httpserver.New(w.status, envelope.Error.Code, envelope.Error.Message)
}
