package routerkeys

import (
	"context"
	"net/http"
	"testing"

	"github.com/NeoLabs-Systems/neorouter/internal/httpserver"
)

func TestMailAccessIsOffByDefaultAndRoundTrips(t *testing.T) {
	keys := newKeys(t)
	keys.MailboxesOwned = func(_ context.Context, _ string, ids []string) error {
		for _, id := range ids {
			if id != "mb-1" {
				return httpserver.New(http.StatusBadRequest, "UNKNOWN_MAILBOX", "no")
			}
		}
		return nil
	}
	keys.MailboxExists = func(_, id string) bool { return id == "mb-1" }

	rec := call(t, keys, "POST", "/api/v1/keys", `{"name":"plain"}`)
	created := decode[map[string]any](t, rec)
	key := created["key"].(map[string]any)
	if key["mailAccess"] != nil {
		t.Fatalf("new key mail access = %v", key["mailAccess"])
	}
	id := key["id"].(string)

	rec = call(t, keys, "PATCH", "/api/v1/keys/"+id,
		`{"mailAccess":{"mode":"selected","mailboxes":[{"id":"mb-1","permissions":["send","read","read"]}]}}`)
	if rec.Code != 200 {
		t.Fatalf("patch = %d %s", rec.Code, rec.Body)
	}
	row, err := keys.Row("u", id)
	if err != nil {
		t.Fatal(err)
	}
	access := row.MailAccess()
	if access == nil || !access.MailAllows("mb-1", MailRead) || !access.MailAllows("mb-1", MailSend) || access.MailAllows("mb-1", MailDelete) {
		t.Fatalf("stored access = %+v", access)
	}
	if got := access.MailPermissionsFor("mb-1"); len(got) != 2 || got[0] != MailRead {
		t.Fatalf("permissions are not normalized: %v", got)
	}

	for body, code := range map[string]int{
		`{"mailAccess":{"mode":"selected","mailboxes":[{"id":"someone-elses","permissions":["read"]}]}}`: 400,
		`{"mailAccess":{"mode":"all","permissions":["fly"]}}`:                                            400,
		`{"mailAccess":{"mode":"everything"}}`:                                                           400,
	} {
		if rec := call(t, keys, "PATCH", "/api/v1/keys/"+id, body); rec.Code != code {
			t.Errorf("%s = %d %s", body, rec.Code, rec.Body)
		}
	}

	// Granting nothing, or null, turns mail off.
	call(t, keys, "PATCH", "/api/v1/keys/"+id, `{"mailAccess":{"mode":"all","permissions":[]}}`)
	if row, _ := keys.Row("u", id); row.MailAccessJSON != nil {
		t.Fatalf("empty grant stored %q", *row.MailAccessJSON)
	}
	call(t, keys, "PATCH", "/api/v1/keys/"+id, `{"mailAccess":{"mode":"all","permissions":["read"]}}`)
	call(t, keys, "PATCH", "/api/v1/keys/"+id, `{"mailAccess":null}`)
	if row, _ := keys.Row("u", id); row.MailAccess() != nil {
		t.Fatal("null did not turn mail off")
	}
}

func TestDeletedMailboxesDropOutOfTheKeyView(t *testing.T) {
	keys := newKeys(t)
	keys.MailboxExists = func(_, id string) bool { return id == "kept" }
	rec := call(t, keys, "POST", "/api/v1/keys",
		`{"name":"k","mailAccess":{"mode":"selected","mailboxes":[{"id":"kept","permissions":["read"]},{"id":"gone","permissions":["read"]}]}}`)
	key := decode[map[string]any](t, rec)["key"].(map[string]any)
	boxes := key["mailAccess"].(map[string]any)["mailboxes"].([]any)
	if len(boxes) != 1 || boxes[0].(map[string]any)["id"] != "kept" {
		t.Fatalf("mailboxes = %v", boxes)
	}
}
