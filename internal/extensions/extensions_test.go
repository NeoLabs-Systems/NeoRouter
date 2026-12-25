package extensions

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/NeoLabs-Systems/neorouter/internal/httpserver"
)

// memStore is the settings store in memory.
type memStore struct {
	global map[string]json.RawMessage
	user   map[string]json.RawMessage
}

func newStore() *memStore {
	return &memStore{global: map[string]json.RawMessage{}, user: map[string]json.RawMessage{}}
}

func (m *memStore) GetGlobal(_ context.Context, key string) (json.RawMessage, bool, error) {
	v, ok := m.global[key]
	return v, ok, nil
}

func (m *memStore) SetGlobal(_ context.Context, key string, value any) error {
	raw, _ := json.Marshal(value)
	m.global[key] = raw
	return nil
}

func (m *memStore) GetUserSetting(_ context.Context, userID, key string) (json.RawMessage, bool, error) {
	v, ok := m.user[userID+"/"+key]
	return v, ok, nil
}

func (m *memStore) SetUserSetting(_ context.Context, userID, key string, value any) error {
	raw, _ := json.Marshal(value)
	m.user[userID+"/"+key] = raw
	return nil
}

// echoAccess accepts any object and stores it as it came.
type echoAccess struct{}

func (echoAccess) NormalizeAccess(_ context.Context, _ string, raw json.RawMessage) (json.RawMessage, error) {
	return raw, nil
}

func (echoAccess) PublicAccess(_ context.Context, _ string, stored json.RawMessage) json.RawMessage {
	return stored
}

func newRegistry() *Registry {
	reg := New(newStore(), func(_ context.Context, userID string) bool { return userID == "admin" })
	reg.Register(
		&Extension{ID: "mail", Scope: Personal, KeyAccess: echoAccess{}, TeamPermissions: []string{"mail.view"},
			Status: func(context.Context, string) (map[string]any, error) { return map[string]any{"mailboxes": 2}, nil }},
		&Extension{ID: "local", Scope: Server, Default: AdminsOnly},
	)
	return reg
}

func codeOf(err error) string {
	var he *httpserver.HttpError
	if errors.As(err, &he) {
		return he.Code
	}
	return ""
}

func TestPersonalExtensionsStartOffAndFollowTheOwner(t *testing.T) {
	ctx := context.Background()
	reg := newRegistry()
	if reg.Active(ctx, "mail", "ada") {
		t.Fatal("a personal extension is on before anyone turned it on")
	}
	if err := reg.SetEnabled(ctx, "mail", "ada", true); err != nil {
		t.Fatal(err)
	}
	if !reg.Active(ctx, "mail", "ada") || reg.Active(ctx, "mail", "bob") {
		t.Fatal("turning mail on for ada changed someone else")
	}
	// Off for everyone pauses it; switching availability back restores it.
	if err := reg.SetAvailability(ctx, "mail", Off); err != nil {
		t.Fatal(err)
	}
	if reg.Active(ctx, "mail", "ada") {
		t.Fatal("mail still works after the admin turned it off")
	}
	if err := reg.SetEnabled(ctx, "mail", "bob", true); codeOf(err) != "EXTENSION_UNAVAILABLE" {
		t.Fatalf("turning on an unavailable extension = %v", err)
	}
	if err := reg.SetAvailability(ctx, "mail", Everyone); err != nil {
		t.Fatal(err)
	}
	if !reg.Active(ctx, "mail", "ada") {
		t.Fatal("ada's choice was lost while mail was off")
	}
}

func TestServerExtensionsStartOnAndCanBeLeftOut(t *testing.T) {
	ctx := context.Background()
	reg := newRegistry()
	if !reg.Active(ctx, "local", "admin") || reg.Active(ctx, "local", "ada") {
		t.Fatal("admins-only server extension is on for the wrong people")
	}
	if err := reg.SetEnabled(ctx, "local", "ada", true); codeOf(err) != "EXTENSION_UNAVAILABLE" {
		t.Fatalf("switching on what is not offered = %v", err)
	}
	if err := reg.SetEnabled(ctx, "local", "admin", false); err != nil || reg.Active(ctx, "local", "admin") {
		t.Fatalf("an admin could not leave a server extension out: %v", err)
	}
	if err := reg.SetAvailability(ctx, "local", Everyone); err != nil || !reg.Active(ctx, "local", "ada") {
		t.Fatalf("a server extension allowed for everyone is not on by default: %v", err)
	}
	if err := reg.SetAvailability(ctx, "local", "nobody"); codeOf(err) != "VALIDATION_ERROR" {
		t.Fatalf("bad availability = %v", err)
	}
	if err := reg.SetAvailability(ctx, "missing", Everyone); codeOf(err) != "EXTENSION_NOT_FOUND" {
		t.Fatalf("unknown extension = %v", err)
	}
}

func TestKeyAccessOnlyForActiveExtensions(t *testing.T) {
	ctx := context.Background()
	reg := newRegistry()
	raw := json.RawMessage(`{"mode":"all"}`)
	if _, err := reg.NormalizeKeyAccess(ctx, "ada", "mail", raw); codeOf(err) != "EXTENSION_OFF" {
		t.Fatalf("access while off = %v", err)
	}
	if out, err := reg.NormalizeKeyAccess(ctx, "ada", "mail", json.RawMessage("null")); err != nil || out != nil {
		t.Fatalf("clearing while off = %s %v", out, err)
	}
	if _, err := reg.NormalizeKeyAccess(ctx, "ada", "local", raw); codeOf(err) != "VALIDATION_ERROR" {
		t.Fatalf("access on an extension without key rights = %v", err)
	}
	_ = reg.SetEnabled(ctx, "mail", "ada", true)
	if out, err := reg.NormalizeKeyAccess(ctx, "ada", "mail", raw); err != nil || string(out) != string(raw) {
		t.Fatalf("access while on = %s %v", out, err)
	}
	stored := map[string]json.RawMessage{"mail": raw, "gone": raw}
	if public := reg.PublicKeyAccess(ctx, "ada", stored); len(public) != 1 || public["mail"] == nil {
		t.Fatalf("public access = %v", public)
	}
	_ = reg.SetEnabled(ctx, "mail", "ada", false)
	if public := reg.PublicKeyAccess(ctx, "ada", stored); len(public) != 0 {
		t.Fatalf("paused extension still shows access: %v", public)
	}
}

func serve(t *testing.T, rt *Routes, admin bool, method, target, body string) (int, map[string]any) {
	t.Helper()
	mux := http.NewServeMux()
	rt.Mount(mux)
	if admin {
		rt.AdminRoutes(mux)
	}
	req := httptest.NewRequest(method, target, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	var out map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	return rec.Code, out
}

func ids(body map[string]any) []string {
	out := []string{}
	for _, item := range body["extensions"].([]any) {
		out = append(out, item.(map[string]any)["id"].(string))
	}
	return out
}

func TestTheListDependsOnWhoAsks(t *testing.T) {
	reg := newRegistry()
	as := func(owner, actor string, perms ...string) *Routes {
		return &Routes{Registry: reg, Space: func(*http.Request) (Space, bool) {
			return Space{OwnerID: owner, ActorID: actor, Can: func(p string) bool {
				for _, have := range perms {
					if have == p {
						return true
					}
				}
				return owner == actor
			}}, true
		}}
	}
	// An admin sees every extension with its availability.
	code, body := serve(t, as("admin", "admin"), true, "GET", "/api/v1/extensions", "")
	if code != 200 || body["isAdmin"] != true || len(ids(body)) != 2 {
		t.Fatalf("admin list = %d %v", code, body)
	}
	if first := body["extensions"].([]any)[0].(map[string]any); first["availability"] == nil {
		t.Fatalf("admin does not see availability: %v", first)
	}
	// Anyone else sees what the server offers them, without availability.
	_, body = serve(t, as("ada", "ada"), false, "GET", "/api/v1/extensions", "")
	if got := ids(body); len(got) != 1 || got[0] != "mail" || body["isAdmin"] != false {
		t.Fatalf("user list = %v", body)
	}
	if first := body["extensions"].([]any)[0].(map[string]any); first["availability"] != nil || first["status"] != nil {
		t.Fatalf("user sees admin fields or a status while off: %v", first)
	}
	// Turning mail on answers the new list, with its status.
	code, body = serve(t, as("ada", "ada"), false, "PATCH", "/api/v1/extensions/mail", `{"enabled":true}`)
	if code != 200 || body["extensions"].([]any)[0].(map[string]any)["status"] == nil {
		t.Fatalf("enable = %d %v", code, body)
	}
	// A team member sees it only with the view right, and cannot switch it.
	if _, body = serve(t, as("ada", "bob"), false, "GET", "/api/v1/extensions", ""); len(ids(body)) != 0 {
		t.Fatalf("member without mail.view sees %v", ids(body))
	}
	if _, body = serve(t, as("ada", "bob", "mail.view"), false, "GET", "/api/v1/extensions", ""); len(ids(body)) != 1 || body["canManage"] != false {
		t.Fatalf("member with mail.view = %v", body)
	}
	if code, _ = serve(t, as("ada", "bob", "mail.view"), false, "PATCH", "/api/v1/extensions/mail", `{"enabled":false}`); code != 403 {
		t.Fatalf("member switched the owner's extension: %d", code)
	}
	// The admin route changes who may use it.
	code, body = serve(t, as("admin", "admin"), true, "PATCH", "/api/v1/admin/extensions/mail", `{"availability":"off"}`)
	if code != 200 || reg.Availability(context.Background(), "mail") != Off {
		t.Fatalf("availability = %d %v", code, body)
	}
	if _, body = serve(t, as("ada", "ada"), false, "GET", "/api/v1/extensions", ""); len(ids(body)) != 0 {
		t.Fatalf("user still sees an extension that is off: %v", ids(body))
	}
}

func TestGuardRefusesWhileOff(t *testing.T) {
	reg := newRegistry()
	handler := reg.Guard("mail", func(*http.Request) string { return "ada" }, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	if rec.Code != 403 || !strings.Contains(rec.Body.String(), "EXTENSION_OFF") {
		t.Fatalf("guard while off = %d %s", rec.Code, rec.Body)
	}
	_ = reg.SetEnabled(context.Background(), "mail", "ada", true)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	if rec.Code != http.StatusNoContent {
		t.Fatalf("guard while on = %d", rec.Code)
	}
}

// A fixed extension with its own switch, which a member may flip, and one
// without any switch.
func hookedRegistry(on map[string]bool, changed *int) *Registry {
	reg := New(newStore(), func(context.Context, string) bool { return false })
	reg.Register(
		&Extension{ID: "shield", Fixed: true, TeamPermissions: []string{"processing.view"}, SwitchRight: "processing.edit",
			Switch: &Switch{
				On:  func(_ context.Context, ownerID string) bool { return on[ownerID] },
				Set: func(_ context.Context, ownerID string, value bool) error { on[ownerID] = value; return nil },
			}},
		&Extension{ID: "filter", Scope: Server, NoSwitch: true, Default: Off, APIDocs: "## Filter",
			OnAvailability: func(context.Context) { *changed++ }},
	)
	return reg
}

func TestAFixedExtensionStaysAvailableAndKeepsItsOwnSwitch(t *testing.T) {
	ctx := context.Background()
	on := map[string]bool{}
	var changed int
	reg := hookedRegistry(on, &changed)
	if err := reg.SetAvailability(ctx, "shield", Off); codeOf(err) != "VALIDATION_ERROR" {
		t.Fatalf("turning off a fixed extension = %v", err)
	}
	if reg.Active(ctx, "shield", "ada") {
		t.Fatal("the switch the extension keeps says off")
	}
	if err := reg.SetEnabled(ctx, "shield", "ada", true); err != nil || !on["ada"] || !reg.Active(ctx, "shield", "ada") {
		t.Fatalf("the switch was not kept by the extension: %v %v", err, on)
	}
}

func TestAnExtensionWithoutASwitchFollowsAvailability(t *testing.T) {
	ctx := context.Background()
	var changed int
	reg := hookedRegistry(map[string]bool{}, &changed)
	if reg.Active(ctx, "filter", "ada") || len(reg.APIDocs(ctx)) != 0 {
		t.Fatal("an extension that is off must not work or be documented")
	}
	if err := reg.SetAvailability(ctx, "filter", Everyone); err != nil || changed != 1 {
		t.Fatalf("availability hook ran %d times: %v", changed, err)
	}
	if !reg.Active(ctx, "filter", "ada") || len(reg.APIDocs(ctx)) != 1 {
		t.Fatal("the extension did not come on with availability")
	}
	if err := reg.SetEnabled(ctx, "filter", "ada", false); codeOf(err) != "VALIDATION_ERROR" {
		t.Fatalf("switching an extension without a switch = %v", err)
	}
}

func TestAMemberWithTheSwitchRightMayFlipIt(t *testing.T) {
	on := map[string]bool{}
	var changed int
	reg := hookedRegistry(on, &changed)
	member := func(perms ...string) *Routes {
		return &Routes{Registry: reg, Space: func(*http.Request) (Space, bool) {
			return Space{OwnerID: "ada", ActorID: "bob", Can: func(p string) bool {
				for _, have := range perms {
					if have == p {
						return true
					}
				}
				return false
			}}, true
		}}
	}
	if code, _ := serve(t, member("processing.view"), false, "PATCH", "/api/v1/extensions/shield", `{"enabled":true}`); code != 403 {
		t.Fatalf("a viewer flipped the switch: %d", code)
	}
	code, body := serve(t, member("processing.view", "processing.edit"), false, "PATCH", "/api/v1/extensions/shield", `{"enabled":true}`)
	if code != 200 || !on["ada"] {
		t.Fatalf("an editor could not flip the switch: %d %v", code, body)
	}
}

func TestCapabilitiesGoWithTheirExtension(t *testing.T) {
	ctx := context.Background()
	reg := New(newStore(), func(context.Context, string) bool { return false })
	reg.Register(&Extension{ID: "weather", Scope: Server, Default: Everyone, Capabilities: []string{"weather"}})
	if reg.CapabilityOff(ctx, "weather", "ada") || reg.CapabilityOff(ctx, "chat", "ada") {
		t.Fatal("capabilities are listed while their extension is on")
	}
	if err := reg.SetAvailability(ctx, "weather", Off); err != nil {
		t.Fatal(err)
	}
	if !reg.CapabilityOff(ctx, "weather", "ada") || reg.CapabilityOff(ctx, "chat", "ada") {
		t.Fatal("only the extension's own capability goes with it")
	}
}
