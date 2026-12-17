package app

import (
	"encoding/json"
	"net/http"
	"testing"
)

func TestAdminUserProvisioningTeamAttachmentAndRecovery(t *testing.T) {
	a := openApp(t)
	ownerID, ownerToken := registerAccount(t, a, "owner")

	// Registration stays CLOSED; admin creates a collaborator directly into their team with "keys" preset.
	createRec := accountRequest(t, a, http.MethodPost, "/api/v1/admin/users",
		`{"username":"collab","email":"collab@example.com","displayName":"Collab User","teamPreset":"keys"}`,
		ownerToken, "")
	if createRec.Code != http.StatusCreated {
		t.Fatalf("admin create user = %d %s", createRec.Code, createRec.Body)
	}
	var created struct {
		User struct {
			ID                 string `json:"id"`
			Username           string `json:"username"`
			MustChangePassword bool   `json:"mustChangePassword"`
		} `json:"user"`
		TemporaryPassword  string `json:"temporaryPassword"`
		MustChangePassword bool   `json:"mustChangePassword"`
	}
	if err := json.Unmarshal(createRec.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}
	if created.TemporaryPassword == "" || !created.MustChangePassword || !created.User.MustChangePassword {
		t.Fatalf("expected temporaryPassword + mustChangePassword=true, got %+v", created)
	}

	// Collaborator signs in with the temporary password.
	loginRec := postJSON(t, a, "/api/v1/auth/login",
		`{"account":"collab","password":`+mustQuoteJSON(created.TemporaryPassword)+`}`, "")
	if loginRec.Code != http.StatusOK {
		t.Fatalf("login with temp password = %d %s", loginRec.Code, loginRec.Body)
	}
	var loginBody struct {
		Session struct{ Token string } `json:"session"`
	}
	_ = json.Unmarshal(loginRec.Body.Bytes(), &loginBody)

	// Blocked from normal API routes until password is changed.
	if rec := accountRequest(t, a, http.MethodGet, "/api/v1/keys", "", loginBody.Session.Token, ownerID); rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 PASSWORD_CHANGE_REQUIRED on /api/v1/keys, got %d %s", rec.Code, rec.Body)
	}
	// Allowed on /api/v1/auth/me.
	if rec := accountRequest(t, a, http.MethodGet, "/api/v1/auth/me", "", loginBody.Session.Token, ""); rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on /api/v1/auth/me, got %d %s", rec.Code, rec.Body)
	}
	// Change password clears mustChangePassword.
	newPw := "Mountain!River#2026"
	if rec := accountRequest(t, a, http.MethodPut, "/api/v1/auth/password",
		`{"currentPassword":`+mustQuoteJSON(created.TemporaryPassword)+`,"newPassword":`+mustQuoteJSON(newPw)+`}`,
		loginBody.Session.Token, ""); rec.Code != http.StatusNoContent {
		t.Fatalf("change password = %d %s", rec.Code, rec.Body)
	}

	// Sign in with new password and access owner's space via direct team attachment.
	login2 := postJSON(t, a, "/api/v1/auth/login",
		`{"account":"collab","password":`+mustQuoteJSON(newPw)+`}`, "")
	if login2.Code != http.StatusOK {
		t.Fatalf("login with new password = %d %s", login2.Code, login2.Body)
	}
	var login2Body struct {
		Session struct{ Token string } `json:"session"`
	}
	_ = json.Unmarshal(login2.Body.Bytes(), &login2Body)

	if rec := accountRequest(t, a, http.MethodGet, "/api/v1/keys", "", login2Body.Session.Token, ownerID); rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on owner's /api/v1/keys after direct team attach, got %d %s", rec.Code, rec.Body)
	}

	// A team Keys preset does not turn the collaborator into a cluster admin.
	for _, space := range []string{"", ownerID} {
		for _, path := range []string{"/api/v1/admin/users", "/api/v1/admin/settings"} {
			if rec := accountRequest(t, a, http.MethodGet, path, "", login2Body.Session.Token, space); rec.Code != http.StatusForbidden {
				t.Errorf("team collaborator reading %s (space %q): got %d, want 403", path, space, rec.Code)
			}
		}
	}

	// Admin resets collaborator's password -> revokes active session.
	resetRec := accountRequest(t, a, http.MethodPost, "/api/v1/admin/users/"+created.User.ID+"/reset-password", `{}`, ownerToken, "")
	if resetRec.Code != http.StatusOK {
		t.Fatalf("admin reset password = %d %s", resetRec.Code, resetRec.Body)
	}
	if rec := accountRequest(t, a, http.MethodGet, "/api/v1/auth/me", "", login2Body.Session.Token, ""); rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected revoked session (401), got %d %s", rec.Code, rec.Body)
	}

	// Admin mints one-time login link -> redeems once, fails on second use.
	linkRec := accountRequest(t, a, http.MethodPost, "/api/v1/admin/users/"+created.User.ID+"/login-link", `{}`, ownerToken, "")
	if linkRec.Code != http.StatusCreated {
		t.Fatalf("admin create login link = %d %s", linkRec.Code, linkRec.Body)
	}
	var linkBody struct {
		Token string `json:"token"`
		Link  string `json:"link"`
	}
	_ = json.Unmarshal(linkRec.Body.Bytes(), &linkBody)

	redeem1 := postJSON(t, a, "/api/v1/auth/login-link", `{"token":`+mustQuoteJSON(linkBody.Token)+`}`, "")
	if redeem1.Code != http.StatusOK {
		t.Fatalf("redeem login link = %d %s", redeem1.Code, redeem1.Body)
	}
	redeem2 := postJSON(t, a, "/api/v1/auth/login-link", `{"token":`+mustQuoteJSON(linkBody.Token)+`}`, "")
	if redeem2.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 on second redeem, got %d %s", redeem2.Code, redeem2.Body)
	}
}

func mustQuoteJSON(s string) string {
	b, _ := json.Marshal(s)
	return string(b)
}
