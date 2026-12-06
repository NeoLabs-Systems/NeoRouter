package auth

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/NeoLabs-Systems/neolabs-go/account"
	"github.com/NeoLabs-Systems/neolabs-go/httpx"
	"github.com/NeoLabs-Systems/neolabs-go/userid"
	"github.com/NeoLabs-Systems/neorouter/internal/httpserver"
)

// Routes registers the auth endpoints under /api/v1/auth. The sign-in endpoints
// are public, so the wiring mounts them before the API's session middleware;
// everything from /me on is wrapped here with Middleware.
//
// The account endpoints (export, export-keys, delete, email change, sessions)
// are the shared neolabs-go/account handlers; the export itself comes from the
// settings domain through Exporter and ExportKeys. Set every field before
// calling Routes.
func (s *Service) Routes(mux *http.ServeMux) {
	s.account = s.newAccount()
	signIn := func() *httpserver.SlidingWindow {
		return httpserver.NewSlidingWindow(httpserver.SlidingWindowOptions{
			Window: time.Minute, Limit: 10, Key: s.clientIP, Log: s.Log,
		})
	}
	registerLimit, loginLimit, loginTwoFactorLimit := signIn(), signIn(), signIn()
	// One limiter shared by the four second-factor endpoints, keyed by account.
	twoFactorLimit := httpserver.NewSlidingWindow(httpserver.SlidingWindowOptions{
		Window: time.Minute, Limit: 10, Key: s.userKey, Log: s.Log,
	})

	mux.Handle("GET /api/v1/auth/registration", http.HandlerFunc(s.registrationHandler))
	mux.Handle("POST /api/v1/auth/register", registerLimit.Middleware(http.HandlerFunc(s.registerHandler)))
	mux.Handle("POST /api/v1/auth/login", loginLimit.Middleware(http.HandlerFunc(s.loginHandler)))
	mux.Handle("POST /api/v1/auth/login/2fa", loginTwoFactorLimit.Middleware(http.HandlerFunc(s.loginTwoFactorHandler)))

	s.signInRoutes(mux)

	mux.Handle("GET /api/v1/auth/me", s.Middleware(http.HandlerFunc(s.meHandler)))
	mux.Handle("GET /api/v1/auth/2fa", s.Middleware(http.HandlerFunc(s.twoFactorStatusHandler)))
	mux.Handle("POST /api/v1/auth/2fa/setup", s.Middleware(twoFactorLimit.Middleware(http.HandlerFunc(s.setupHandler))))
	mux.Handle("POST /api/v1/auth/2fa/enable", s.Middleware(twoFactorLimit.Middleware(http.HandlerFunc(s.enableHandler))))
	mux.Handle("POST /api/v1/auth/2fa/disable", s.Middleware(twoFactorLimit.Middleware(http.HandlerFunc(s.disableHandler))))
	mux.Handle("POST /api/v1/auth/2fa/recovery-codes", s.Middleware(twoFactorLimit.Middleware(http.HandlerFunc(s.recoveryCodesHandler))))
	mux.Handle("POST /api/v1/auth/logout", s.Middleware(http.HandlerFunc(s.logoutHandler)))
	mux.Handle("PUT /api/v1/auth/browser-session", s.Middleware(http.HandlerFunc(s.browserSessionHandler)))
	mux.Handle("DELETE /api/v1/auth/browser-session", http.HandlerFunc(s.clearBrowserSessionHandler))
	mux.Handle("POST /api/v1/auth/logout-all", s.Middleware(s.account.SignOutEverywhere(false, nil)))
	mux.Handle("GET /api/v1/auth/sessions", s.Middleware(s.account.ListSessions()))
	mux.Handle("DELETE /api/v1/auth/sessions/{id}", s.Middleware(s.account.RevokeSession("id")))
	mux.Handle("PUT /api/v1/auth/password", s.Middleware(http.HandlerFunc(s.changePasswordHandler)))
	mux.Handle("PATCH /api/v1/auth/profile", s.Middleware(http.HandlerFunc(s.profileHandler)))

	// Your own account: export it, export the saved keys, delete it, change
	// its address. Each asks for the password again (and the code when 2FA is
	// on) and gets its own 5-per-minute limiter.
	accountLimit := func(h http.Handler) http.Handler {
		return s.Middleware(httpserver.NewSlidingWindow(httpserver.SlidingWindowOptions{
			Window: time.Minute, Limit: 5, Key: s.userKey, Log: s.Log,
		}).Middleware(h))
	}
	mux.Handle("POST /api/v1/auth/account/export", accountLimit(s.account.Export(true)))
	mux.Handle("POST /api/v1/auth/account/export-keys", accountLimit(http.HandlerFunc(s.exportKeysHandler)))
	mux.Handle("POST /api/v1/auth/account/delete", accountLimit(s.account.DeleteAccount(account.DeleteOptions{Reauth: true})))
	mux.Handle("PUT /api/v1/auth/email", accountLimit(s.account.ChangeEmail(s.emailDone)))
	mux.Handle("POST /api/v1/auth/email/resend", accountLimit(s.account.ResendEmail(s.emailDone)))
}

// userKey is the rate limiter's default key, req.auth?.userId || req.ip.
func (s *Service) userKey(r *http.Request) string {
	if caller, ok := FromContext(r.Context()); ok && caller != nil {
		return caller.UserID
	}
	return s.clientIP(r)
}

type meResponse struct {
	User      PublicUser      `json:"user"`
	TwoFactor TwoFactorStatus `json:"twoFactor"`
	// PendingEmail is the new address waiting for its confirmation link.
	PendingEmail *string `json:"pendingEmail"`
}

type profileResponse struct {
	User PublicUser `json:"user"`
}

type twoFactorRequiredResponse struct {
	TwoFactorRequired bool   `json:"twoFactorRequired"`
	Challenge         string `json:"challenge"`
}

func (s *Service) registrationHandler(w http.ResponseWriter, r *http.Request) {
	status, err := s.RegistrationStatus(r.Context())
	if err != nil {
		httpserver.WriteError(w, r, s.log(), err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, status)
}

func (s *Service) registerHandler(w http.ResponseWriter, r *http.Request) {
	decoded, ok := readBody(w, r)
	if !ok {
		return
	}
	v := &validation{body: decoded}
	input := RegisterInput{
		Username:    v.str("username", 3, 64),
		Email:       v.email("email"),
		Password:    v.str("password", MinPassword, 1024),
		DisplayName: v.strOptional("displayName", 80),
	}
	if err := v.err(); err != nil {
		httpserver.WriteError(w, r, s.log(), err)
		return
	}
	result, err := s.Register(r.Context(), input, s.requestContext(r))
	if err != nil {
		httpserver.WriteError(w, r, s.log(), err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, result)
}

func (s *Service) loginHandler(w http.ResponseWriter, r *http.Request) {
	decoded, ok := readBody(w, r)
	if !ok {
		return
	}
	// The shared NeoLabs client sends the account as "username".
	if _, ok := decoded["account"]; !ok {
		if alias, ok := decoded["username"]; ok {
			decoded["account"] = alias
		}
	}
	v := &validation{body: decoded}
	account := v.str("account", 1, 320)
	password := v.str("password", 1, 1024)
	if err := v.err(); err != nil {
		httpserver.WriteError(w, r, s.log(), err)
		return
	}
	outcome, err := s.Login(r.Context(), account, password, s.requestContext(r))
	if err != nil {
		httpserver.WriteError(w, r, s.log(), err)
		return
	}
	if outcome.TwoFactorRequired {
		httpx.WriteJSON(w, http.StatusOK, twoFactorRequiredResponse{
			TwoFactorRequired: true,
			Challenge:         outcome.Challenge,
		})
		return
	}
	httpx.WriteJSON(w, http.StatusOK, outcome.Result)
}

func (s *Service) loginTwoFactorHandler(w http.ResponseWriter, r *http.Request) {
	decoded, ok := readBody(w, r)
	if !ok {
		return
	}
	v := &validation{body: decoded}
	challenge := v.str("challenge", 10, 200)
	code := v.str("code", 6, 64)
	if err := v.err(); err != nil {
		httpserver.WriteError(w, r, s.log(), err)
		return
	}
	result, err := s.LoginWithTwoFactor(r.Context(), challenge, code, s.requestContext(r))
	if err != nil {
		httpserver.WriteError(w, r, s.log(), err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, result)
}

func (s *Service) meHandler(w http.ResponseWriter, r *http.Request) {
	caller, ok := FromContext(r.Context())
	if !ok {
		httpserver.WriteError(w, r, s.log(), httpserver.New(http.StatusUnauthorized,
			"AUTHENTICATION_REQUIRED", "A valid session is required."))
		return
	}
	status, err := s.TwoFactorStatus(r.Context(), caller.UserID)
	if err != nil {
		httpserver.WriteError(w, r, s.log(), err)
		return
	}
	pending, err := s.pendingEmail(r.Context(), caller.UserID)
	if err != nil {
		httpserver.WriteError(w, r, s.log(), err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, meResponse{User: caller.User, TwoFactor: status, PendingEmail: pending})
}

// pendingEmail is the address waiting for confirmation, nil when none.
func (s *Service) pendingEmail(ctx context.Context, userID string) (*string, error) {
	pending, err := s.account.Recovery.PendingEmail(ctx, userid.ID(userID))
	if err != nil || pending == "" {
		return nil, err
	}
	return &pending, nil
}

type emailResponse struct {
	User         PublicUser `json:"user"`
	PendingEmail *string    `json:"pendingEmail"`
}

// emailDone answers an email change or resend with the account and the
// address waiting for confirmation.
func (s *Service) emailDone(w http.ResponseWriter, r *http.Request, a account.Account, pending string) {
	user, err := s.findUser(r.Context(), s.DB.R, string(a.ID))
	if err != nil {
		httpserver.WriteError(w, r, s.log(), err)
		return
	}
	body := emailResponse{User: publicUser(user)}
	if pending != "" {
		body.PendingEmail = &pending
	}
	httpx.WriteJSON(w, http.StatusOK, body)
}

// exportKeysHandler serves POST /api/v1/auth/account/export-keys: the saved
// provider keys leave in plain text, so it needs the password and 2FA.
func (s *Service) exportKeysHandler(w http.ResponseWriter, r *http.Request) {
	decoded, ok := readBody(w, r)
	if !ok {
		return
	}
	v := &validation{body: decoded}
	password := v.str("currentPassword", 1, 1024)
	code := v.strOptional("code", 64)
	if err := v.err(); err != nil {
		httpserver.WriteError(w, r, s.log(), err)
		return
	}
	codeText := ""
	if code != nil {
		codeText = *code
	}
	userID := caller(r).UserID
	if err := s.account.Reauth.Confirm(r.Context(), userid.ID(userID), password, codeText, true); err != nil {
		httpserver.WriteError(w, r, s.log(), accountFailure(err))
		return
	}
	if s.ExportKeys == nil {
		httpserver.WriteError(w, r, s.log(), errors.New("auth: ExportKeys is not wired"))
		return
	}
	document, err := s.ExportKeys(r.Context(), userID)
	if err != nil {
		httpserver.WriteError(w, r, s.log(), err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	httpx.WriteJSON(w, http.StatusOK, document)
}

func (s *Service) twoFactorStatusHandler(w http.ResponseWriter, r *http.Request) {
	caller, ok := FromContext(r.Context())
	if !ok {
		httpserver.WriteError(w, r, s.log(), httpserver.New(http.StatusUnauthorized,
			"AUTHENTICATION_REQUIRED", "A valid session is required."))
		return
	}
	status, err := s.TwoFactorStatus(r.Context(), caller.UserID)
	if err != nil {
		httpserver.WriteError(w, r, s.log(), err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, status)
}

func (s *Service) setupHandler(w http.ResponseWriter, r *http.Request) {
	decoded, ok := readBody(w, r)
	if !ok {
		return
	}
	v := &validation{body: decoded}
	currentPassword := v.str("currentPassword", 1, 1024)
	if err := v.err(); err != nil {
		httpserver.WriteError(w, r, s.log(), err)
		return
	}
	caller, ok := FromContext(r.Context())
	if !ok {
		httpserver.WriteError(w, r, s.log(), httpserver.New(http.StatusUnauthorized,
			"AUTHENTICATION_REQUIRED", "A valid session is required."))
		return
	}
	setup, err := s.BeginSetup(r.Context(), caller.UserID, currentPassword)
	if err != nil {
		httpserver.WriteError(w, r, s.log(), err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, setup)
}

func (s *Service) enableHandler(w http.ResponseWriter, r *http.Request) {
	decoded, ok := readBody(w, r)
	if !ok {
		return
	}
	v := &validation{body: decoded}
	code := v.str("code", 6, 16)
	if err := v.err(); err != nil {
		httpserver.WriteError(w, r, s.log(), err)
		return
	}
	caller, ok := FromContext(r.Context())
	if !ok {
		httpserver.WriteError(w, r, s.log(), httpserver.New(http.StatusUnauthorized,
			"AUTHENTICATION_REQUIRED", "A valid session is required."))
		return
	}
	result, err := s.Enable(r.Context(), caller.UserID, code)
	if err != nil {
		httpserver.WriteError(w, r, s.log(), err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, result)
}

func (s *Service) disableHandler(w http.ResponseWriter, r *http.Request) {
	decoded, ok := readBody(w, r)
	if !ok {
		return
	}
	v := &validation{body: decoded}
	currentPassword := v.str("currentPassword", 1, 1024)
	code := v.str("code", 6, 64)
	if err := v.err(); err != nil {
		httpserver.WriteError(w, r, s.log(), err)
		return
	}
	caller, ok := FromContext(r.Context())
	if !ok {
		httpserver.WriteError(w, r, s.log(), httpserver.New(http.StatusUnauthorized,
			"AUTHENTICATION_REQUIRED", "A valid session is required."))
		return
	}
	result, err := s.Disable(r.Context(), caller.UserID, currentPassword, code)
	if err != nil {
		httpserver.WriteError(w, r, s.log(), err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, result)
}

func (s *Service) recoveryCodesHandler(w http.ResponseWriter, r *http.Request) {
	decoded, ok := readBody(w, r)
	if !ok {
		return
	}
	v := &validation{body: decoded}
	currentPassword := v.str("currentPassword", 1, 1024)
	code := v.str("code", 6, 64)
	if err := v.err(); err != nil {
		httpserver.WriteError(w, r, s.log(), err)
		return
	}
	caller, ok := FromContext(r.Context())
	if !ok {
		httpserver.WriteError(w, r, s.log(), httpserver.New(http.StatusUnauthorized,
			"AUTHENTICATION_REQUIRED", "A valid session is required."))
		return
	}
	result, err := s.RegenerateRecoveryCodes(r.Context(), caller.UserID, currentPassword, code)
	if err != nil {
		httpserver.WriteError(w, r, s.log(), err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, result)
}

func (s *Service) logoutHandler(w http.ResponseWriter, r *http.Request) {
	caller, ok := FromContext(r.Context())
	if !ok {
		httpserver.WriteError(w, r, s.log(), httpserver.New(http.StatusUnauthorized,
			"AUTHENTICATION_REQUIRED", "A valid session is required."))
		return
	}
	if err := s.Logout(r.Context(), caller.SessionID); err != nil {
		httpserver.WriteError(w, r, s.log(), err)
		return
	}
	browserCookie.Clear(w, r)
	w.WriteHeader(http.StatusNoContent)
}

func (s *Service) changePasswordHandler(w http.ResponseWriter, r *http.Request) {
	decoded, ok := readBody(w, r)
	if !ok {
		return
	}
	v := &validation{body: decoded}
	currentPassword := v.str("currentPassword", -1, -1)
	newPassword := v.str("newPassword", MinPassword, 1024)
	if err := v.err(); err != nil {
		httpserver.WriteError(w, r, s.log(), err)
		return
	}
	caller, ok := FromContext(r.Context())
	if !ok {
		httpserver.WriteError(w, r, s.log(), httpserver.New(http.StatusUnauthorized,
			"AUTHENTICATION_REQUIRED", "A valid session is required."))
		return
	}
	if err := s.ChangePassword(r.Context(), caller.UserID, currentPassword, newPassword); err != nil {
		httpserver.WriteError(w, r, s.log(), err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Service) profileHandler(w http.ResponseWriter, r *http.Request) {
	decoded, ok := readBody(w, r)
	if !ok {
		return
	}
	v := &validation{body: decoded}
	update := ProfileUpdate{
		DisplayName: v.strOptional("displayName", 80),
		Email:       v.emailOptional("email"),
	}
	if err := v.err(); err != nil {
		httpserver.WriteError(w, r, s.log(), err)
		return
	}
	caller, ok := FromContext(r.Context())
	if !ok {
		httpserver.WriteError(w, r, s.log(), httpserver.New(http.StatusUnauthorized,
			"AUTHENTICATION_REQUIRED", "A valid session is required."))
		return
	}
	user, err := s.UpdateProfile(r.Context(), caller.UserID, update)
	if err != nil {
		httpserver.WriteError(w, r, s.log(), err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, profileResponse{User: user})
}
