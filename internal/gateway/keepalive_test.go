package gateway

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestResponseKeepaliveSSE(t *testing.T) {
	oldDelay, oldInterval := streamKeepaliveDelay, streamKeepaliveInterval
	streamKeepaliveDelay = 15 * time.Millisecond
	streamKeepaliveInterval = 15 * time.Millisecond
	defer func() {
		streamKeepaliveDelay = oldDelay
		streamKeepaliveInterval = oldInterval
	}()

	rec := httptest.NewRecorder()
	ka := newResponseKeepalive(rec, true)
	time.Sleep(55 * time.Millisecond)
	started := ka.Stop()

	if !started {
		t.Fatal("expected SSE keepalive to have started")
	}
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/event-stream") {
		t.Fatalf("Content-Type = %q, want text/event-stream", ct)
	}
	if !strings.Contains(rec.Body.String(), ": keepalive\n\n") {
		t.Fatalf("body = %q, want : keepalive comment", rec.Body.String())
	}
}

func TestResponseKeepaliveJSONProducesValidJSON(t *testing.T) {
	oldDelay, oldInterval := jsonKeepaliveDelay, jsonKeepaliveInterval
	jsonKeepaliveDelay = 15 * time.Millisecond
	jsonKeepaliveInterval = 15 * time.Millisecond
	defer func() {
		jsonKeepaliveDelay = oldDelay
		jsonKeepaliveInterval = oldInterval
	}()

	rec := httptest.NewRecorder()
	ka := newResponseKeepalive(rec, false)
	time.Sleep(55 * time.Millisecond)
	started := ka.Stop()

	if !started {
		t.Fatal("expected JSON keepalive to have started")
	}
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
		t.Fatalf("Content-Type = %q, want application/json", ct)
	}
	if len(rec.Body.Bytes()) < 2 || strings.TrimSpace(rec.Body.String()) != "" {
		t.Fatalf("expected leading whitespace bytes, got %q", rec.Body.String())
	}
	_, _ = rec.Write([]byte(`{"ok":true}` + "\n"))
	var parsed map[string]bool
	if err := json.Unmarshal(rec.Body.Bytes(), &parsed); err != nil {
		t.Fatalf("combined JSON failed to parse: %v (raw=%q)", err, rec.Body.String())
	}
	if !parsed["ok"] {
		t.Fatalf("parsed = %+v, want ok=true", parsed)
	}
}

func TestResponseKeepaliveNotStartedWhenFast(t *testing.T) {
	rec := httptest.NewRecorder()
	ka := newResponseKeepalive(rec, true)
	started := ka.Stop()
	if started {
		t.Fatal("expected keepalive not to start when stopped immediately")
	}
	if rec.Body.Len() != 0 {
		t.Fatalf("expected empty body, got %q", rec.Body.String())
	}
}
