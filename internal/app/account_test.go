package app

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// accountRequest sends a management request as a session, optionally acting
// in another account's space.
func accountRequest(t *testing.T, a *App, method, target, body, token, space string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, target, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	if space != "" {
		req.Header.Set("X-NeoRouter-Space", space)
	}
	rec := httptest.NewRecorder()
	a.Handler.ServeHTTP(rec, req)
	return rec
}

// registerAccount creates an account and returns its id and session token.
func registerAccount(t *testing.T, a *App, username string) (id, token string) {
	t.Helper()
	rec := postJSON(t, a, "/api/v1/auth/register",
		`{"username":"`+username+`","email":"`+username+`@example.com","password":"correct horse battery staple"}`, "")
	if rec.Code != http.StatusCreated {
		t.Fatalf("register %s = %d %s", username, rec.Code, rec.Body)
	}
	var body struct {
		User    struct{ ID string }    `json:"user"`
		Session struct{ Token string } `json:"session"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	return body.User.ID, body.Session.Token
}

// A team member working in the owner's space still exports and deletes only
// their own account, and the owner's account cannot be deleted from there.
func TestAccountRoutesActOnTheCallerInAnySpace(t *testing.T) {
	a := openApp(t)
	ownerID, ownerToken := registerAccount(t, a, "owner")
	if rec := accountRequest(t, a, "PATCH", "/api/v1/admin/settings", `{"registrationOpen":true}`, ownerToken, ""); rec.Code != http.StatusOK {
		t.Fatalf("open registration = %d %s", rec.Code, rec.Body)
	}
	memberID, memberToken := registerAccount(t, a, "member")
	// The member is an admin too, so only the space rule stands in the way.
	if _, err := a.DB.W.Exec(`UPDATE users SET role = 'admin' WHERE id = ?`, memberID); err != nil {
		t.Fatal(err)
	}
	if _, err := a.DB.W.Exec(`INSERT INTO team_members (member_user_id, owner_user_id, permissions_json) VALUES (?, ?, '["usage"]')`,
		memberID, ownerID); err != nil {
		t.Fatal(err)
	}
	password := `"currentPassword":"correct horse battery staple"`

	export := accountRequest(t, a, "POST", "/api/v1/auth/account/export", "{"+password+"}", memberToken, ownerID)
	if export.Code != http.StatusOK || !strings.Contains(export.Body.String(), `"username":"member"`) ||
		strings.Contains(export.Body.String(), `"username":"owner"`) {
		t.Fatalf("export in the owner's space = %d %s", export.Code, export.Body)
	}
	sessions := accountRequest(t, a, "GET", "/api/v1/auth/sessions", "", memberToken, ownerID)
	var list struct{ Sessions []map[string]any }
	if err := json.Unmarshal(sessions.Body.Bytes(), &list); err != nil || len(list.Sessions) != 1 {
		t.Fatalf("sessions in the owner's space = %d %s", sessions.Code, sessions.Body)
	}

	adminDelete := accountRequest(t, a, "DELETE", "/api/v1/admin/users/"+ownerID, "", memberToken, ownerID)
	if adminDelete.Code != http.StatusForbidden || !strings.Contains(adminDelete.Body.String(), "OWN_SPACE_ONLY") {
		t.Fatalf("deleting the owner from their space = %d %s", adminDelete.Code, adminDelete.Body)
	}

	self := accountRequest(t, a, "POST", "/api/v1/auth/account/delete", "{"+password+"}", memberToken, ownerID)
	if self.Code != http.StatusNoContent {
		t.Fatalf("delete in the owner's space = %d %s", self.Code, self.Body)
	}
	var owners, members int
	a.DB.R.QueryRow(`SELECT COUNT(*) FROM users WHERE id = ?`, ownerID).Scan(&owners)
	a.DB.R.QueryRow(`SELECT COUNT(*) FROM users WHERE id = ?`, memberID).Scan(&members)
	if owners != 1 || members != 0 {
		t.Fatalf("owner rows %d, member rows %d: only the caller goes", owners, members)
	}
	var audit string
	if err := a.DB.R.QueryRow(`SELECT detail_json FROM team_audit WHERE action = 'account.deleted'`).Scan(&audit); err != nil ||
		!strings.Contains(audit, `"member"`) {
		t.Fatalf("deletion audit %q: %v", audit, err)
	}
	if me := accountRequest(t, a, "GET", "/api/v1/auth/me", "", ownerToken, ""); me.Code != http.StatusOK {
		t.Fatalf("the owner is still signed in = %d", me.Code)
	}
}
