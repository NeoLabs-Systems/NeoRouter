package auth

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/NeoLabs-Systems/neolabs-go/account"
	"github.com/NeoLabs-Systems/neolabs-go/lockout"
	"github.com/NeoLabs-Systems/neolabs-go/passhash"
	"github.com/NeoLabs-Systems/neolabs-go/servicemail"
	"github.com/NeoLabs-Systems/neolabs-go/userid"
	"github.com/NeoLabs-Systems/neorouter/internal/httpserver"
)

// The account lifecycle of neolabs-go/account: password reset and email
// change by service mail, re-authentication, export, deletion and the session
// list. NeoRouter keeps its routes and its nested error envelope; this file
// holds the hooks into its users, second factor and bearer sessions.
//
// Mail links are built only from the configured public URL, never from the
// request's Host header, which the person asking could forge.

const (
	passwordResetPath = "/api/v1/auth/password/reset"
	emailConfirmPath  = "/api/v1/auth/email/confirm"
)

// newAccount assembles the shared handlers from the service's fields.
func (s *Service) newAccount() *account.Handlers {
	var mailer servicemail.Mailer
	if s.Mail.Enabled {
		mailer = s.Mailer
		if mailer == nil {
			mailer = servicemail.Sender{Cfg: s.Mail}
		}
	}
	directory := accountDirectory{s}
	recovery := &account.Recovery{
		DB: s.DB.W, Directory: directory, Mailer: mailer, PublicURL: s.Mail.PublicURL,
		ResetPath: passwordResetPath, ConfirmPath: emailConfirmPath,
		TTL:         time.Duration(s.Mail.TokenTTLHours * float64(time.Hour)),
		Messages:    accountMessages,
		SetPassword: s.resetPasswordTx,
		Sessions:    revoker{s},
		Changed:     s.accountChanged,
		Log:         s.log(),
	}
	// Without service mail an address cannot be proven, so it changes at once
	// (after the password) and stays unconfirmed.
	recovery.RequireChangeConfirmation = recovery.Enabled()
	deleter := &account.Deleter{
		DB: s.DB.W, Rule: account.KeepLastAdmin,
		OtherAdmins: func(ctx context.Context, tx *sql.Tx, id userid.ID) (int, error) {
			var n int
			err := tx.QueryRowContext(ctx,
				`SELECT COUNT(*) FROM users WHERE role = 'admin' AND disabled_at IS NULL AND id <> ?`, string(id)).Scan(&n)
			return n, err
		},
		Sessions: revoker{s},
		Log:      s.log(),
	}
	if s.RecordDeletion != nil {
		deleter.Steps = append(deleter.Steps, s.RecordDeletion)
	}
	deleter.Steps = append(deleter.Steps, account.DeleteWhere("id", "users"))
	if s.BeforeDelete != nil {
		deleter.Before = []func(context.Context, *account.Deletion) error{func(ctx context.Context, d *account.Deletion) error {
			s.BeforeDelete(ctx, string(d.Account.ID))
			return nil
		}}
	}
	return &account.Handlers{
		Directory: directory,
		Identify: func(r *http.Request) (userid.ID, bool) {
			caller, ok := FromContext(r.Context())
			if !ok || caller == nil {
				return "", false
			}
			return userid.ID(caller.UserID), true
		},
		CurrentSession: func(r *http.Request) string {
			if caller, ok := FromContext(r.Context()); ok && caller != nil {
				return caller.SessionID
			}
			return ""
		},
		WriteError: func(w http.ResponseWriter, r *http.Request, err error) {
			httpserver.WriteError(w, r, s.log(), accountFailure(err))
		},
		Log:        s.log(),
		Reauth:     &account.Reauth{Lockout: lockout.Store{DB: s.DB.W, Now: s.now}, Verifier: accountVerifier{s}},
		Recovery:   recovery,
		Pages:      account.AuthPages{Brand: "NeoRouter", ResetPath: passwordResetPath, ConfirmPath: emailConfirmPath},
		MinLatency: 600 * time.Millisecond,
		AnonymousMessage: func(*http.Request, string) string {
			return "If that account has an email address, NeoRouter will send a password reset link."
		},
		Exporter: s.Exporter,
		Deleter:  deleter,
		Sessions: sessionList{s},
	}
}

// PasswordResetEnabled reports whether reset links can be sent.
func (s *Service) PasswordResetEnabled() bool { return s.account.Recovery.Enabled() }

// Wait blocks until the mails being sent are done.
func (s *Service) Wait() { s.account.Recovery.Wait() }

// AdminDeleteAccount serves DELETE /api/v1/admin/users/{id} behind the admin
// guard: nobody deletes themselves here, and the last admin stays.
func (s *Service) AdminDeleteAccount() http.Handler {
	return s.account.AdminDeleteAccount(func(r *http.Request) (userid.ID, error) {
		return userid.ID(r.PathValue("id")), nil
	}, nil)
}

// accountFailure turns the shared refusals into NeoRouter's codes; errors of
// its own pass as they are.
func accountFailure(err error) error {
	var locked *lockout.LockedError
	if errors.As(err, &locked) {
		return confirmLocked(locked)
	}
	var known *httpserver.HttpError
	if errors.As(err, &known) {
		return err
	}
	switch {
	case errors.Is(err, account.ErrWrongPassword):
		return httpserver.New(http.StatusUnauthorized, "INVALID_PASSWORD", "The current password is incorrect.")
	case errors.Is(err, account.ErrWrongCode), errors.Is(err, account.ErrCodeRequired):
		return httpserver.New(http.StatusUnauthorized, "INVALID_TWO_FACTOR", "The code is not valid.")
	case errors.Is(err, account.ErrFactorRequired):
		return httpserver.New(http.StatusForbidden, "TWO_FACTOR_REQUIRED", "Turn on two-factor authentication first.")
	case errors.Is(err, account.ErrNotFound):
		return httpserver.New(http.StatusNotFound, "USER_NOT_FOUND", "This account does not exist.")
	case errors.Is(err, account.ErrUnauthorized):
		return httpserver.New(http.StatusUnauthorized, "AUTHENTICATION_REQUIRED", "A valid session is required.")
	case errors.Is(err, account.ErrBadRequest):
		return httpserver.New(http.StatusBadRequest, "VALIDATION_ERROR", "The request is not valid.")
	}
	var refusal *account.Error
	if errors.As(err, &refusal) {
		return httpserver.New(refusal.Status, refusal.Code, refusal.Message)
	}
	return err
}

// accountDirectory finds accounts in the users table.
type accountDirectory struct{ s *Service }

func toAccount(user *userRow, err error) (account.Account, error) {
	if err != nil {
		return account.Account{}, err
	}
	if user == nil {
		return account.Account{}, account.ErrNotFound
	}
	return account.Account{
		ID: userid.ID(user.ID), Username: user.Username, Email: user.Email,
		EmailVerified: user.EmailVerifiedAt.Valid,
		Admin:         user.Role == "admin" && !user.DisabledAt.Valid,
		Disabled:      user.DisabledAt.Valid,
	}, nil
}

func (d accountDirectory) Account(ctx context.Context, id userid.ID) (account.Account, error) {
	return toAccount(d.s.findUser(ctx, d.s.DB.R, string(id)))
}

func (d accountDirectory) Lookup(ctx context.Context, login string) (account.Account, error) {
	return toAccount(d.s.userByAccount(ctx, login))
}

// accountVerifier is the bare password and code check; account.Reauth counts
// the tries.
type accountVerifier struct{ s *Service }

func (v accountVerifier) Factors(ctx context.Context, id userid.ID) (account.Factors, error) {
	on, err := v.s.twoFactorEnabled(ctx, string(id))
	return account.Factors{Password: true, TwoFactor: on}, err
}

func (v accountVerifier) CheckPassword(ctx context.Context, id userid.ID, password string) (bool, error) {
	return v.s.passwordMatches(ctx, string(id), password)
}

func (v accountVerifier) CheckCode(ctx context.Context, id userid.ID, code string) (bool, error) {
	return v.s.matchCode(ctx, string(id), code)
}

// revoker ends every session of an account the way signing out everywhere
// does, which also withdraws pending second-factor steps and QR approvals.
type revoker struct{ s *Service }

func (r revoker) DestroyForUser(ctx context.Context, userID string) error {
	return r.s.LogoutAll(ctx, userID)
}

// sessionList lists and ends the bearer sessions in the sessionx store.
type sessionList struct{ s *Service }

func (l sessionList) store(ctx context.Context) (account.StoreSessions, error) {
	store, err := l.s.sessions(ctx)
	return account.StoreSessions{Store: store}, err
}

func (l sessionList) List(ctx context.Context, user userid.ID, current string) ([]account.Session, error) {
	store, err := l.store(ctx)
	if err != nil {
		return nil, err
	}
	return store.List(ctx, user, current)
}

func (l sessionList) Revoke(ctx context.Context, user userid.ID, id, current string) error {
	store, err := l.store(ctx)
	if err != nil {
		return err
	}
	return store.Revoke(ctx, user, id, current)
}

// RevokeAll keeping nothing is LogoutAll; keeping the caller ends the others.
func (l sessionList) RevokeAll(ctx context.Context, user userid.ID, keep string) error {
	if keep == "" {
		return l.s.LogoutAll(ctx, string(user))
	}
	store, err := l.store(ctx)
	if err != nil {
		return err
	}
	return store.RevokeAll(ctx, user, keep)
}

// resetPasswordTx stores the password a reset link sets, inside the
// transaction that spends the link: a refused password leaves the link
// usable.
func (s *Service) resetPasswordTx(ctx context.Context, tx *sql.Tx, id userid.ID, password string) error {
	user, err := s.findUser(ctx, tx, string(id))
	if err != nil {
		return err
	}
	if user == nil {
		return account.ErrResetLink
	}
	if err := ValidateNewPassword(password, user.Username, user.Email); err != nil {
		var refusal *httpserver.HttpError
		if errors.As(err, &refusal) {
			return &account.Error{Status: refusal.Status, Code: refusal.Code, Message: refusal.Message}
		}
		return err
	}
	hash, err := passhash.Hash(password, s.hashCost(passhash.DefaultCost))
	if err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx,
		`UPDATE users SET password_hash = ?, updated_at = strftime('%Y-%m-%dT%H:%M:%fZ','now') WHERE id = ?`,
		hash, user.ID); err != nil {
		return fmt.Errorf("auth: update password: %w", err)
	}
	return nil
}

// accountChanged lifts the lockout of an account whose password was reset.
func (s *Service) accountChanged(ctx context.Context, e account.Event) {
	if e.Kind != account.PasswordReset {
		return
	}
	store := lockout.Store{DB: s.DB.W}
	for _, key := range []string{lockout.ConfirmKey(string(e.Account.ID)), signInKey(string(e.Account.ID))} {
		if err := store.Clear(ctx, key, ""); err != nil {
			s.log().Error("auth: lockout not lifted after password reset", "error", err)
		}
	}
}

// accountMessages word the account emails.
var accountMessages = account.Messages{
	Reset: func(a account.Account, link string) servicemail.Message {
		return servicemail.Message{
			Subject: "Reset your NeoRouter password", Title: "Reset your password",
			Intro:     "Use this link to set a new password for " + a.Username + ". Ignore this email if you did not request a reset.",
			ActionURL: link, ActionLabel: "Reset password",
			Details: []servicemail.Detail{{Label: "Account", Value: a.Username}},
		}
	},
	Signup: func(a account.Account, link string) servicemail.Message {
		return servicemail.Message{
			Subject: "Confirm your NeoRouter email", Title: "Confirm your email",
			Intro:     "Use this link to confirm " + a.Email + " as the address of " + a.Username + ".",
			ActionURL: link, ActionLabel: "Confirm email",
			Details: []servicemail.Detail{{Label: "Account", Value: a.Username}},
		}
	},
	Change: func(a account.Account, email, link string) servicemail.Message {
		return servicemail.Message{
			Subject: "Confirm your new NeoRouter email", Title: "Confirm your new email",
			Intro:     "Use this link to make " + email + " the address of " + a.Username + ". Ignore this email if you did not ask for it.",
			ActionURL: link, ActionLabel: "Confirm email",
			Details: []servicemail.Detail{{Label: "Account", Value: a.Username}, {Label: "New address", Value: email}},
		}
	},
	ChangeRequested: func(a account.Account, email string) servicemail.Message {
		return servicemail.Message{
			Subject: "Your NeoRouter email is being changed", Title: "Email change requested",
			Intro: "Someone signed in as " + a.Username + " asked to change the account's address to " + email +
				". It changes once the link sent there is opened. If this was not you, change your password.",
			Details: []servicemail.Detail{{Label: "Account", Value: a.Username}, {Label: "New address", Value: email}},
		}
	},
}
