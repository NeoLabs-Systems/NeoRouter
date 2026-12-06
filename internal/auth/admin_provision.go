package auth

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"strings"

	"github.com/NeoLabs-Systems/neolabs-go/account"
	"github.com/NeoLabs-Systems/neolabs-go/passhash"
	"github.com/NeoLabs-Systems/neolabs-go/userid"
	"github.com/NeoLabs-Systems/neorouter/internal/httpserver"
	"github.com/google/uuid"
)

func (s *Service) adminProvisionHandlers() *account.AdminHandlers {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.adminHandlers != nil {
		return s.adminHandlers
	}
	prov := &account.AdminProvisioner{
		DB:            s.DB.W,
		Directory:     accountDirectory{s},
		Revoker:       revoker{s},
		RequireEmail:  true,
		PublicURL:     s.cfg().PublicURL,
		LoginLinkPath: "/app/",
		Now:           s.now,
		Log:           s.log(),
		HashPassword: func(password string) (string, error) {
			return passhash.Hash(password, s.hashCost(passhash.DefaultCost))
		},
		ValidatePassword: func(password string, in account.CreateUserInput) error {
			return ValidateNewPassword(password, in.Username, in.Email)
		},
		InsertUser: func(ctx context.Context, in account.CreateUserInput, hash string, mustChange bool) (account.Account, any, error) {
			role := "user"
			if in.Admin {
				role = "admin"
			}
			mustFlag := 0
			if mustChange {
				mustFlag = 1
			}
			id := uuid.NewString()
			tx, err := s.DB.W.BeginTx(ctx, nil)
			if err != nil {
				return account.Account{}, nil, fmt.Errorf("auth: begin admin create: %w", err)
			}
			defer tx.Rollback()
			var exists int
			if err := tx.QueryRowContext(ctx, `SELECT 1 FROM users WHERE username = ?`, in.Username).Scan(&exists); err == nil {
				return account.Account{}, nil, account.ErrUsernameTaken
			} else if err != sql.ErrNoRows {
				return account.Account{}, nil, fmt.Errorf("auth: check username: %w", err)
			}
			if err := tx.QueryRowContext(ctx, `SELECT 1 FROM users WHERE email = ?`, in.Email).Scan(&exists); err == nil {
				return account.Account{}, nil, account.ErrEmailTaken
			} else if err != sql.ErrNoRows {
				return account.Account{}, nil, fmt.Errorf("auth: check email: %w", err)
			}
			if _, err := tx.ExecContext(ctx,
				`INSERT INTO users (id, username, email, display_name, password_hash, role, must_change_password)
				 VALUES (?, ?, ?, ?, ?, ?, ?)`,
				id, in.Username, in.Email, in.DisplayName, hash, role, mustFlag); err != nil {
				return account.Account{}, nil, fmt.Errorf("auth: admin insert user: %w", err)
			}
			if err := tx.Commit(); err != nil {
				return account.Account{}, nil, fmt.Errorf("auth: admin commit user: %w", err)
			}
			row, err := s.findUser(ctx, s.DB.R, id)
			if err != nil {
				return account.Account{}, nil, err
			}
			pub := publicUser(row)
			return account.Account{
				ID:       userid.ID(pub.ID),
				Username: pub.Username,
				Email:    pub.Email,
				Admin:    pub.Role == "admin",
			}, pub, nil
		},
		SetPassword: func(ctx context.Context, id userid.ID, hash string, mustChange bool) error {
			mustFlag := 0
			if mustChange {
				mustFlag = 1
			}
			res, err := s.DB.W.ExecContext(ctx,
				`UPDATE users SET password_hash = ?, must_change_password = ?, updated_at = strftime('%Y-%m-%dT%H:%M:%fZ','now') WHERE id = ?`,
				hash, mustFlag, string(id))
			if err != nil {
				return fmt.Errorf("auth: admin set password: %w", err)
			}
			changed, err := res.RowsAffected()
			if err != nil {
				return err
			}
			if changed == 0 {
				return account.ErrNotFound
			}
			return nil
		},
		OnAudit: func(ctx context.Context, ev account.AdminEvent) {
			if s.OnAdminAudit != nil {
				s.OnAdminAudit(ctx, ev)
			}
		},
	}
	s.adminHandlers = &account.AdminHandlers{
		Provisioner: prov,
		Identify: func(r *http.Request) (userid.ID, bool) {
			caller, ok := FromContext(r.Context())
			if !ok || caller == nil {
				return "", false
			}
			return userid.ID(caller.UserID), true
		},
		WriteError: func(w http.ResponseWriter, r *http.Request, err error) {
			httpserver.WriteError(w, r, s.log(), accountFailure(err))
		},
		Origin: s.baseURL,
		CreateSession: func(ctx context.Context, r *http.Request, a account.Account) (any, error) {
			user, err := s.findUser(ctx, s.DB.R, string(a.ID))
			if err != nil {
				return nil, err
			}
			if user == nil {
				return nil, account.ErrLoginLinkInvalid
			}
			if user.DisabledAt.Valid {
				return nil, account.ErrAccountDisabled
			}
			// Keep 2FA required when enabled on the account.
			enabled, err := s.twoFactorEnabled(ctx, user.ID)
			if err != nil {
				return nil, err
			}
			if enabled {
				challenge, err := s.createChallenge(user.ID)
				if err != nil {
					return nil, err
				}
				return map[string]any{"twoFactorRequired": true, "challenge": challenge}, nil
			}
			return s.completeLogin(ctx, user, s.requestContext(r))
		},
		Log: s.log(),
	}
	return s.adminHandlers
}

// AdminCreateUser serves POST /api/v1/admin/users with an optional AfterCreate
// hook (used by boot.go to attach teamPermissions and return the full user list).
func (s *Service) AdminCreateUser(
	afterCreate func(ctx context.Context, r *http.Request, actorID userid.ID, res *account.CreateUserResult, raw map[string]any) (any, error),
) http.Handler {
	base := *s.adminProvisionHandlers()
	base.AfterCreate = afterCreate
	return base.CreateUser()
}

// AdminResetPassword serves POST /api/v1/admin/users/{id}/reset-password.
func (s *Service) AdminResetPassword() http.Handler {
	return s.adminProvisionHandlers().ResetPassword()
}

// AdminCreateLoginLink serves POST /api/v1/admin/users/{id}/login-link.
func (s *Service) AdminCreateLoginLink() http.Handler {
	return s.adminProvisionHandlers().CreateLoginLink()
}

// RedeemLoginLink serves POST /api/v1/auth/login-link.
func (s *Service) RedeemLoginLink() http.HandlerFunc {
	return s.adminProvisionHandlers().RedeemLoginLink()
}

// isPasswordChangeAllowedPath returns true for endpoints a user with
// mustChangePassword=true may still reach.
func isPasswordChangeAllowedPath(path string) bool {
	switch strings.TrimRight(path, "/") {
	case "/api/v1/auth/me", "/api/v1/auth/password", "/api/v1/auth/logout", "/api/v1/info":
		return true
	default:
		return false
	}
}
