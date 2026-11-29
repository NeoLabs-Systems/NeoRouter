package auth_test

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// TestBrowserSessionCookie covers the cookie the landing page reads to send a
// signed-in visitor to the app: set from a live session, cleared on sign-out,
// and worth nothing once the session or the account is gone.
func TestBrowserSessionCookie(t *testing.T) {
	h := newHarness(t)
	h.registerAdmin()

	signedIn := func(cookie *http.Cookie) bool {
		r := httptest.NewRequest(http.MethodGet, "/", nil)
		if cookie != nil {
			r.AddCookie(cookie)
		}
		return h.service.SignedIn(r)
	}
	cookieOf := func(res response) *http.Cookie {
		t.Helper()
		parsed := (&http.Response{Header: res.header}).Cookies()
		if len(parsed) != 1 || parsed[0].Name != "neorouter.sid" {
			t.Fatalf("cookies: %v", parsed)
		}
		return parsed[0]
	}

	if refused := h.do("PUT", "/api/v1/auth/browser-session", nil, ""); refused.status != http.StatusUnauthorized {
		t.Fatalf("without a session: %d %s", refused.status, refused.body)
	}
	set := h.do("PUT", "/api/v1/auth/browser-session", nil, h.token)
	if set.status != http.StatusNoContent {
		t.Fatalf("set: %d %s", set.status, set.body)
	}
	cookie := cookieOf(set)
	if cookie.Value != h.token || !cookie.HttpOnly || cookie.SameSite != http.SameSiteLaxMode || cookie.MaxAge <= 0 {
		t.Fatalf("cookie: %+v", cookie)
	}
	if !signedIn(cookie) {
		t.Fatal("a live session's cookie is signed in")
	}
	if signedIn(nil) || signedIn(&http.Cookie{Name: "neorouter.sid", Value: "nrs_forged"}) {
		t.Fatal("no cookie or a forged one is not signed in")
	}

	// The API itself never accepts the cookie.
	r := httptest.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
	r.AddCookie(cookie)
	w := httptest.NewRecorder()
	h.handler.ServeHTTP(w, r)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("cookie used as a credential: %d", w.Code)
	}

	if _, err := h.db.W.Exec(`UPDATE users SET disabled_at = '2026-01-01T00:00:00.000Z' WHERE id = ?`, h.adminID); err != nil {
		t.Fatalf("disable account: %v", err)
	}
	if signedIn(cookie) {
		t.Fatal("a disabled account is not signed in")
	}
	if _, err := h.db.W.Exec(`UPDATE users SET disabled_at = NULL WHERE id = ?`, h.adminID); err != nil {
		t.Fatalf("enable account: %v", err)
	}

	logout := h.do("POST", "/api/v1/auth/logout", nil, h.token)
	if logout.status != http.StatusNoContent || cookieOf(logout).MaxAge >= 0 {
		t.Fatalf("logout clears the cookie: %d %v", logout.status, logout.header)
	}
	if signedIn(cookie) {
		t.Fatal("an ended session is not signed in")
	}
	clear := h.do("DELETE", "/api/v1/auth/browser-session", nil, "")
	if clear.status != http.StatusNoContent || cookieOf(clear).MaxAge >= 0 {
		t.Fatalf("clear: %d %v", clear.status, clear.header)
	}
}
