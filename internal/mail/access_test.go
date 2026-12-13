package mail

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestKeyAccessIsNormalizedAndChecked(t *testing.T) {
	h := newHarness(t)
	ctx := context.Background()
	access := h.svc.KeyAccess()

	out, err := access.NormalizeAccess(ctx, "u-ada", json.RawMessage(
		`{"mode":"selected","mailboxes":[{"id":"`+h.box.ID+`","permissions":["send","read","read"]}]}`))
	if err != nil {
		t.Fatal(err)
	}
	if got := ParseAccess(out); got == nil || strings.Join(got.PermissionsFor(h.box.ID), ",") != "read,send" {
		t.Fatalf("normalized = %s", out)
	}
	for body, code := range map[string]string{
		`{"mode":"selected","mailboxes":[{"id":"someone-elses","permissions":["read"]}]}`: "UNKNOWN_MAILBOX",
		`{"mode":"all","permissions":["fly"]}`:                                            "VALIDATION_ERROR",
		`{"mode":"everything"}`:                                                           "VALIDATION_ERROR",
		`"text"`:                                                                          "VALIDATION_ERROR",
	} {
		if _, err := access.NormalizeAccess(ctx, "u-ada", json.RawMessage(body)); codeOf(err) != code {
			t.Errorf("%s = %v, want %s", body, err, code)
		}
	}
	// Bob cannot name Ada's mailbox.
	if _, err := access.NormalizeAccess(ctx, "u-bob", json.RawMessage(
		`{"mode":"selected","mailboxes":[{"id":"`+h.box.ID+`","permissions":["read"]}]}`)); err == nil {
		t.Fatal("bob's key got ada's mailbox")
	}
	// Granting nothing is no access.
	if out, err := access.NormalizeAccess(ctx, "u-ada", json.RawMessage(`{"mode":"all","permissions":[]}`)); err != nil || out != nil {
		t.Fatalf("empty grant = %s %v", out, err)
	}
	// Mailboxes that were removed drop out of what the keys API shows.
	shown := access.PublicAccess(ctx, "u-ada", json.RawMessage(
		`{"mode":"selected","mailboxes":[{"id":"`+h.box.ID+`","permissions":["read"]},{"id":"gone","permissions":["read"]}]}`))
	if got := ParseAccess(shown); got == nil || len(got.Mailboxes) != 1 {
		t.Fatalf("public = %s", shown)
	}
}

func TestMailAnswersNothingWhileTheExtensionIsOff(t *testing.T) {
	h := newHarness(t)
	on := false
	h.svc.Active = func(context.Context, string) bool { return on }
	h.svc.KeyAuth = fakeKeyAuth{row: keyRow(t, everything())}
	mux := http.NewServeMux()
	h.svc.APIRoutes(mux)
	h.svc.Space = func(*http.Request) (Space, bool) {
		return Space{OwnerID: "u-ada", ActorID: "u-ada", IsOwner: true}, true
	}
	h.svc.ManageRoutes(mux)

	for _, target := range []string{"/v1/mail/mailboxes", "/api/v1/mail/mailboxes"} {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest("GET", target, nil))
		if rec.Code != 403 || !strings.Contains(rec.Body.String(), "EXTENSION_OFF") {
			t.Fatalf("%s while off = %d %s", target, rec.Code, rec.Body)
		}
	}
	on = true
	for _, target := range []string{"/v1/mail/mailboxes", "/api/v1/mail/mailboxes"} {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest("GET", target, nil))
		if rec.Code != 200 {
			t.Fatalf("%s while on = %d %s", target, rec.Code, rec.Body)
		}
	}
}
