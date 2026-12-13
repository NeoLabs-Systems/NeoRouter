package routerkeys

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/NeoLabs-Systems/neorouter/internal/httpserver"
)

// fakeExtensions knows "mail" (on, refuses {"bad":true}) and "paused" (off).
type fakeExtensions struct{}

func (fakeExtensions) NormalizeKeyAccess(_ context.Context, _ string, id string, raw json.RawMessage) (json.RawMessage, error) {
	if string(raw) == "null" {
		return nil, nil
	}
	switch id {
	case "mail":
		if string(raw) == `{"bad":true}` {
			return nil, httpserver.New(http.StatusBadRequest, "VALIDATION_ERROR", "access.mail: bad")
		}
		if string(raw) == `{}` {
			return nil, nil
		}
		return raw, nil
	case "paused":
		return nil, httpserver.New(http.StatusForbidden, "EXTENSION_OFF", "off")
	}
	return nil, httpserver.New(http.StatusBadRequest, "VALIDATION_ERROR", "access."+id+": Unknown extension")
}

func (fakeExtensions) PublicKeyAccess(_ context.Context, _ string, stored map[string]json.RawMessage) map[string]json.RawMessage {
	out := map[string]json.RawMessage{}
	if raw, ok := stored["mail"]; ok {
		out["mail"] = raw
	}
	return out
}

func TestExtensionAccessRoundTrips(t *testing.T) {
	keys := newKeys(t)
	keys.Extensions = fakeExtensions{}

	rec := call(t, keys, "POST", "/api/v1/keys", `{"name":"plain"}`)
	key := decode[map[string]any](t, rec)["key"].(map[string]any)
	if access := key["access"].(map[string]any); len(access) != 0 {
		t.Fatalf("new key access = %v", access)
	}
	id := key["id"].(string)

	rec = call(t, keys, "PATCH", "/api/v1/keys/"+id, `{"access":{"mail":{"mode":"all"}}}`)
	if rec.Code != 200 {
		t.Fatalf("patch = %d %s", rec.Code, rec.Body)
	}
	if got := decode[map[string]any](t, rec)["key"].(map[string]any)["access"].(map[string]any)["mail"]; got == nil {
		t.Fatal("access.mail missing from the answer")
	}
	row, _ := keys.Row("u", id)
	if string(row.ExtensionAccess("mail")) != `{"mode":"all"}` {
		t.Fatalf("stored = %v", row.StoredAccess())
	}

	// The older mailAccess field still works and means access.mail.
	call(t, keys, "PATCH", "/api/v1/keys/"+id, `{"mailAccess":{"mode":"selected"}}`)
	if row, _ := keys.Row("u", id); string(row.ExtensionAccess("mail")) != `{"mode":"selected"}` {
		t.Fatalf("mailAccess alias stored %v", row.StoredAccess())
	}

	// A refused access changes nothing at all, not even the other fields.
	for body, code := range map[string]int{
		`{"name":"renamed","access":{"mail":{"bad":true}}}`: 400,
		`{"name":"renamed","access":{"paused":{"x":1}}}`:    403,
		`{"name":"renamed","access":{"nope":{"x":1}}}`:      400,
	} {
		if rec := call(t, keys, "PATCH", "/api/v1/keys/"+id, body); rec.Code != code {
			t.Errorf("%s = %d %s", body, rec.Code, rec.Body)
		}
	}
	if row, _ := keys.Row("u", id); row.Name != "plain" {
		t.Fatalf("refused access still renamed the key to %q", row.Name)
	}

	// Granting nothing, or null, removes the entry; the column goes back to NULL.
	call(t, keys, "PATCH", "/api/v1/keys/"+id, `{"access":{"mail":{}}}`)
	if row, _ := keys.Row("u", id); row.ExtensionAccessJSON != nil {
		t.Fatalf("empty grant stored %q", *row.ExtensionAccessJSON)
	}
	call(t, keys, "PATCH", "/api/v1/keys/"+id, `{"access":{"mail":{"mode":"all"}}}`)
	call(t, keys, "PATCH", "/api/v1/keys/"+id, `{"mailAccess":null}`)
	if row, _ := keys.Row("u", id); row.ExtensionAccess("mail") != nil {
		t.Fatal("null did not remove mail access")
	}
}

func TestExtensionsLeftOutKeepTheirAccess(t *testing.T) {
	keys := newKeys(t)
	keys.Extensions = fakeExtensions{}
	rec := call(t, keys, "POST", "/api/v1/keys", `{"name":"k","access":{"mail":{"mode":"all"}}}`)
	id := decode[map[string]any](t, rec)["key"].(map[string]any)["id"].(string)
	// Something stored for an extension that is now off (or gone) is kept when
	// the key is saved without it.
	if _, err := keys.DB.W.Exec(`UPDATE router_keys SET extension_access_json = '{"mail":{"mode":"all"},"paused":{"x":1}}' WHERE id = ?`, id); err != nil {
		t.Fatal(err)
	}
	call(t, keys, "PATCH", "/api/v1/keys/"+id, `{"name":"renamed","access":{"mail":{"mode":"selected"}}}`)
	row, _ := keys.Row("u", id)
	if string(row.ExtensionAccess("paused")) != `{"x":1}` || string(row.ExtensionAccess("mail")) != `{"mode":"selected"}` {
		t.Fatalf("stored = %v", row.StoredAccess())
	}
	// The API only shows what the extensions show.
	rec = call(t, keys, "GET", "/api/v1/keys", "")
	access := decode[map[string]any](t, rec)["keys"].([]any)[0].(map[string]any)["access"].(map[string]any)
	if len(access) != 1 || access["mail"] == nil {
		t.Fatalf("public access = %v", access)
	}
}

func TestPartnerKeysNeverReachExtensions(t *testing.T) {
	access := `{"mail":{"mode":"all"}}`
	peer := "peer"
	if (&Row{ExtensionAccessJSON: &access, PeerLinkID: &peer}).ExtensionAccess("mail") != nil {
		t.Fatal("a pool partner key reaches an extension")
	}
	if (&Row{ExtensionAccessJSON: &access}).ExtensionAccess("mail") == nil {
		t.Fatal("a normal key lost its access")
	}
}
