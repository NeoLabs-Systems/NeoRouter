package auth_test

import (
	"context"
	"database/sql"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"testing"

	"github.com/NeoLabs-Systems/neolabs-go/account"
	"github.com/NeoLabs-Systems/neorouter/internal/auth"
)

func (h *harness) exists(userID string) bool {
	h.t.Helper()
	var n int
	if err := h.db.R.QueryRow(`SELECT COUNT(*) FROM users WHERE id = ?`, userID).Scan(&n); err != nil {
		h.t.Fatal(err)
	}
	return n == 1
}

func (h *harness) signedIn(token string) bool {
	return h.do("GET", "/api/v1/auth/me", nil, token).status == http.StatusOK
}

func TestAccountExportNeedsReauthAndIsADownload(t *testing.T) {
	h := newHarness(t)
	h.registerAdmin()
	export := func(body map[string]any, token string) response {
		return h.do("POST", "/api/v1/auth/account/export", body, token)
	}
	if anonymous := export(map[string]any{"currentPassword": h.password}, ""); anonymous.status != http.StatusUnauthorized {
		t.Fatalf("without a session: %d", anonymous.status)
	}
	for _, body := range []map[string]any{{}, {"currentPassword": "wrong-password"}} {
		if refused := export(body, h.token); refused.status != http.StatusUnauthorized || refused.code(t) != "INVALID_PASSWORD" {
			t.Fatalf("%v: %d %s", body, refused.status, refused.body)
		}
	}
	done := export(map[string]any{"currentPassword": h.password}, h.token)
	if done.status != http.StatusOK || done.header.Get("Cache-Control") != "no-store" ||
		!strings.HasPrefix(done.header.Get("Content-Disposition"), "attachment;") {
		t.Fatalf("export: %d %v %s", done.status, done.header, done.body)
	}
	if got := path(t, done.object(t), "userId"); got != h.adminID {
		t.Fatalf("export of %v, want %s", got, h.adminID)
	}

	// Another account exports itself, never the admin.
	memberToken, memberID := h.register("member")
	if own := h.do("POST", "/api/v1/auth/account/export", map[string]any{"currentPassword": h.password}, memberToken); path(t, own.object(t), "userId") != memberID {
		t.Fatalf("member export: %s", own.body)
	}

	secret := h.enableTwoFactorSecret()
	if noCode := export(map[string]any{"currentPassword": h.password}, h.token); noCode.code(t) != "INVALID_TWO_FACTOR" {
		t.Fatalf("2FA on without a code: %d %s", noCode.status, noCode.body)
	}
	if withCode := export(map[string]any{"currentPassword": h.password, "code": h.code(secret)}, h.token); withCode.status != http.StatusOK {
		t.Fatalf("2FA on with the code: %d %s", withCode.status, withCode.body)
	}
}

func TestExportKeysNeedsTwoFactor(t *testing.T) {
	var mu sync.Mutex
	var exported []string
	h := newHarness(t, func(s *auth.Service) {
		s.ExportKeys = func(_ context.Context, userID string) (any, error) {
			mu.Lock()
			defer mu.Unlock()
			exported = append(exported, userID)
			return map[string]any{"keys": []any{}}, nil
		}
	})
	h.registerAdmin()
	keys := func(code string) response {
		return h.do("POST", "/api/v1/auth/account/export-keys", map[string]any{"currentPassword": h.password, "code": code}, h.token)
	}
	if off := keys("123456"); off.status != http.StatusForbidden || off.code(t) != "TWO_FACTOR_REQUIRED" {
		t.Fatalf("without 2FA: %d %s", off.status, off.body)
	}
	secret := h.enableTwoFactorSecret()
	if wrong := keys("000000"); wrong.code(t) != "INVALID_TWO_FACTOR" {
		t.Fatalf("wrong code: %d %s", wrong.status, wrong.body)
	}
	done := keys(h.code(secret))
	if done.status != http.StatusOK || done.header.Get("Cache-Control") != "no-store" {
		t.Fatalf("export keys: %d %s", done.status, done.body)
	}
	mu.Lock()
	defer mu.Unlock()
	if len(exported) != 1 || exported[0] != h.adminID {
		t.Fatalf("exported %v", exported)
	}
}

// deletionLog records what the wiring's deletion hooks were asked to do.
type deletionLog struct {
	mu     sync.Mutex
	left   []string
	audits []*account.Deletion
}

func (l *deletionLog) configure(s *auth.Service) {
	s.BeforeDelete = func(_ context.Context, userID string) {
		l.mu.Lock()
		defer l.mu.Unlock()
		l.left = append(l.left, userID)
	}
	s.RecordDeletion = func(_ context.Context, _ *sql.Tx, d *account.Deletion) error {
		l.mu.Lock()
		defer l.mu.Unlock()
		l.audits = append(l.audits, d)
		return nil
	}
}

func TestSelfDeleteNeedsReauthAndErasesOnlyTheCaller(t *testing.T) {
	log := &deletionLog{}
	h := newHarness(t, log.configure)
	h.registerAdmin()
	memberToken, memberID := h.register("member")
	second := h.signIn("member")
	remove := func(body map[string]any, token string) response {
		return h.do("POST", "/api/v1/auth/account/delete", body, token)
	}

	if wrong := remove(map[string]any{"currentPassword": "wrong-password"}, memberToken); wrong.code(t) != "INVALID_PASSWORD" || !h.exists(memberID) {
		t.Fatalf("wrong password: %d %s", wrong.status, wrong.body)
	}
	if done := remove(map[string]any{"currentPassword": h.password}, memberToken); done.status != http.StatusNoContent {
		t.Fatalf("delete: %d %s", done.status, done.body)
	}
	if h.exists(memberID) || h.signedIn(memberToken) || h.signedIn(second) {
		t.Fatal("the account and all its sessions are gone")
	}
	if !h.exists(h.adminID) || !h.signedIn(h.token) {
		t.Fatal("deleting one account leaves the others alone")
	}
	log.mu.Lock()
	if len(log.left) != 1 || log.left[0] != memberID || len(log.audits) != 1 || !log.audits[0].Self() {
		t.Fatalf("hooks: left %v, audits %d", log.left, len(log.audits))
	}
	log.mu.Unlock()

	// The only admin stays.
	if last := remove(map[string]any{"currentPassword": h.password}, h.token); last.status != http.StatusConflict || last.code(t) != "LAST_ADMIN" {
		t.Fatalf("last admin: %d %s", last.status, last.body)
	}
	if !h.exists(h.adminID) {
		t.Fatal("the last admin was deleted")
	}
}

func TestAdminDeleteGuards(t *testing.T) {
	log := &deletionLog{}
	h := newHarness(t, log.configure)
	h.registerAdmin()
	memberToken, memberID := h.register("member")
	_, otherID := h.register("other")
	adminDelete := func(id, token string) response { return h.do("DELETE", "/api/v1/admin/users/"+id, nil, token) }

	if plain := adminDelete(otherID, memberToken); plain.status != http.StatusForbidden || h.exists(otherID) == false {
		t.Fatalf("a plain user deleting someone: %d %s", plain.status, plain.body)
	}
	if missing := adminDelete("does-not-exist", h.token); missing.status != http.StatusNotFound || missing.code(t) != "USER_NOT_FOUND" {
		t.Fatalf("unknown account: %d %s", missing.status, missing.body)
	}
	if err := h.service.SetUserRole(h.context(), h.adminID, memberID, "admin"); err != nil {
		t.Fatal(err)
	}
	// Another admin may go while the actor remains an admin.
	if done := adminDelete(memberID, h.token); done.status != http.StatusNoContent || h.exists(memberID) || h.signedIn(memberToken) {
		t.Fatalf("delete another admin: %d %s", done.status, done.body)
	}
	log.mu.Lock()
	defer log.mu.Unlock()
	if len(log.audits) != 1 || string(log.audits[0].Actor) != h.adminID {
		t.Fatalf("the audit names the admin: %+v", log.audits)
	}
}

func TestSessionsListAndRevokeOnlyYourOwn(t *testing.T) {
	h := newHarness(t)
	h.registerAdmin()
	other := h.signIn("admin")
	memberToken, _ := h.register("member")

	list := h.do("GET", "/api/v1/auth/sessions", nil, h.token)
	sessions, _ := path(t, list.object(t), "sessions").([]any)
	if list.status != http.StatusOK || len(sessions) != 2 {
		t.Fatalf("sessions: %d %s", list.status, list.body)
	}
	var current, otherID string
	for i := range sessions {
		id, _ := path(t, sessions[i], "id").(string)
		if path(t, sessions[i], "current") == true {
			current = id
		} else {
			otherID = id
		}
		if path(t, sessions[i], "createdAt") == nil {
			t.Fatalf("a new session carries createdAt: %s", list.body)
		}
	}
	if current == "" || otherID == "" {
		t.Fatalf("one current, one other: %s", list.body)
	}
	memberList := h.do("GET", "/api/v1/auth/sessions", nil, memberToken)
	if n := len(path(t, memberList.object(t), "sessions").([]any)); n != 1 {
		t.Fatalf("the member sees only their own session, got %d", n)
	}

	if foreign := h.do("DELETE", "/api/v1/auth/sessions/"+otherID, nil, memberToken); foreign.status != http.StatusNotFound || !h.signedIn(other) {
		t.Fatalf("revoking another account's session: %d %s", foreign.status, foreign.body)
	}
	if own := h.do("DELETE", "/api/v1/auth/sessions/"+current, nil, h.token); own.status != http.StatusBadRequest || own.code(t) != "CURRENT_SESSION" {
		t.Fatalf("revoking the current session: %d %s", own.status, own.body)
	}
	revoked := h.do("DELETE", "/api/v1/auth/sessions/"+otherID, nil, h.token)
	if revoked.status != http.StatusOK || h.signedIn(other) || !h.signedIn(h.token) {
		t.Fatalf("revoke: %d %s", revoked.status, revoked.body)
	}
	if left := path(t, revoked.object(t), "sessions").([]any); len(left) != 1 {
		t.Fatalf("the answer lists what is left: %s", revoked.body)
	}
}

func TestEmailChangeNeedsPasswordAndConfirmationLink(t *testing.T) {
	box := &mailbox{}
	h := newHarness(t, withMail(box))
	h.registerAdmin()
	h.register("other")
	change := func(body map[string]any) response { return h.do("PUT", "/api/v1/auth/email", body, h.token) }

	if refused := change(map[string]any{"email": "new@example.test"}); refused.code(t) != "INVALID_PASSWORD" {
		t.Fatalf("without the password: %d %s", refused.status, refused.body)
	}
	if taken := change(map[string]any{"email": "other@example.test", "currentPassword": h.password}); taken.status != http.StatusConflict || taken.code(t) != "EMAIL_TAKEN" {
		t.Fatalf("taken: %d %s", taken.status, taken.body)
	}
	pending := change(map[string]any{"email": "New@Example.test", "currentPassword": h.password})
	if pending.status != http.StatusOK || path(t, pending.object(t), "pendingEmail") != "new@example.test" ||
		path(t, pending.object(t), "user", "email") != "admin@example.test" {
		t.Fatalf("change: %d %s", pending.status, pending.body)
	}
	if me := h.do("GET", "/api/v1/auth/me", nil, h.token); path(t, me.object(t), "pendingEmail") != "new@example.test" {
		t.Fatalf("me: %s", me.body)
	}
	h.service.Wait()
	box.mu.Lock()
	var link *url.URL
	notified := false
	for _, message := range box.sent {
		if message.ActionURL != "" {
			link, _ = url.Parse(message.ActionURL)
		} else if strings.Contains(message.Intro, "new@example.test") {
			notified = true
		}
	}
	box.mu.Unlock()
	if link == nil || link.Host != "router.example.test" || link.Path != "/api/v1/auth/email/confirm" || !notified {
		t.Fatalf("mails: link %v, old address told %v", link, notified)
	}

	token := link.Query().Get("token")
	if page := h.do("GET", link.RequestURI(), nil, ""); page.status != http.StatusOK || !strings.Contains(string(page.body), `method="post"`) {
		t.Fatalf("confirm page: %d", page.status)
	}
	if me := h.do("GET", "/api/v1/auth/me", nil, h.token); path(t, me.object(t), "user", "email") != "admin@example.test" {
		t.Fatal("opening the link changed the address")
	}
	if done := h.postForm(link.Path, url.Values{"token": {token}}); done.status != http.StatusOK {
		t.Fatalf("confirm: %d %s", done.status, done.body)
	}
	me := h.do("GET", "/api/v1/auth/me", nil, h.token).object(t)
	if path(t, me, "user", "email") != "new@example.test" || path(t, me, "user", "emailVerified") != true || path(t, me, "pendingEmail") != nil {
		t.Fatalf("after confirming: %v", me)
	}
}

func TestEmailChangeWithoutMailIsImmediateAndUnconfirmed(t *testing.T) {
	h := newHarness(t)
	h.registerAdmin()
	done := h.do("PUT", "/api/v1/auth/email", map[string]any{"email": "new@example.test", "currentPassword": h.password}, h.token)
	if done.status != http.StatusOK || path(t, done.object(t), "pendingEmail") != nil ||
		path(t, done.object(t), "user", "email") != "new@example.test" || path(t, done.object(t), "user", "emailVerified") != false {
		t.Fatalf("change: %d %s", done.status, done.body)
	}
	if resend := h.do("POST", "/api/v1/auth/email/resend", nil, h.token); resend.code(t) != "EMAIL_NOT_CONFIGURED" {
		t.Fatalf("resend without mail: %d %s", resend.status, resend.body)
	}
}
