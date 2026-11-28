package mail

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/NeoLabs-Systems/neorouter/internal/httpserver"
	"github.com/google/uuid"
)

// Mailbox is one stored mailbox. The password stays sealed in Secret.
type Mailbox struct {
	ID              string
	UserID          string
	CreatedByUserID *string
	Name            string
	EmailAddress    string
	DisplayName     string
	Preset          string
	Username        string
	Secret          string
	IMAPHost        string
	IMAPPort        int
	IMAPSecurity    string
	SMTPHost        string
	SMTPPort        int
	SMTPSecurity    string
	SMTPUsername    *string
	SentFolder      *string
	TrashFolder     *string
	DraftsFolder    *string
	Enabled         bool
	PrivateAllowed  bool
	LastCheckedAt   *string
	LastError       *string
	CreatedAt       string
	UpdatedAt       string
}

// smtpUser is the login for sending: its own, or the IMAP one.
func (m *Mailbox) smtpUser() string {
	if m.SMTPUsername != nil && *m.SMTPUsername != "" {
		return *m.SMTPUsername
	}
	return m.Username
}

// savesSent reports whether the provider files sent mail on its own.
func (m *Mailbox) savesSent() bool {
	if preset := PresetByID(m.Preset); preset != nil {
		return preset.SavesSent
	}
	return false
}

// PublicMailbox is a mailbox as the management API shows it: never the
// password.
type PublicMailbox struct {
	ID            string  `json:"id"`
	Name          string  `json:"name"`
	EmailAddress  string  `json:"emailAddress"`
	DisplayName   string  `json:"displayName"`
	Preset        string  `json:"preset"`
	Username      string  `json:"username"`
	IMAPHost      string  `json:"imapHost"`
	IMAPPort      int     `json:"imapPort"`
	IMAPSecurity  string  `json:"imapSecurity"`
	SMTPHost      string  `json:"smtpHost"`
	SMTPPort      int     `json:"smtpPort"`
	SMTPSecurity  string  `json:"smtpSecurity"`
	SMTPUsername  *string `json:"smtpUsername"`
	SentFolder    *string `json:"sentFolder"`
	TrashFolder   *string `json:"trashFolder"`
	DraftsFolder  *string `json:"draftsFolder"`
	Enabled       bool    `json:"enabled"`
	LastCheckedAt *string `json:"lastCheckedAt"`
	LastError     *string `json:"lastError"`
	CreatedAt     string  `json:"createdAt"`
	UpdatedAt     string  `json:"updatedAt"`
}

// Public renders a mailbox for the management API.
func (m *Mailbox) Public() PublicMailbox {
	return PublicMailbox{
		ID: m.ID, Name: m.Name, EmailAddress: m.EmailAddress, DisplayName: m.DisplayName, Preset: m.Preset,
		Username: m.Username, IMAPHost: m.IMAPHost, IMAPPort: m.IMAPPort, IMAPSecurity: m.IMAPSecurity,
		SMTPHost: m.SMTPHost, SMTPPort: m.SMTPPort, SMTPSecurity: m.SMTPSecurity, SMTPUsername: m.SMTPUsername,
		SentFolder: m.SentFolder, TrashFolder: m.TrashFolder, DraftsFolder: m.DraftsFolder, Enabled: m.Enabled,
		LastCheckedAt: m.LastCheckedAt, LastError: m.LastError, CreatedAt: m.CreatedAt, UpdatedAt: m.UpdatedAt,
	}
}

const mailboxColumns = `id, user_id, created_by_user_id, name, email_address, display_name, preset, username,
	secret_encrypted, imap_host, imap_port, imap_security, smtp_host, smtp_port, smtp_security, smtp_username,
	sent_folder, trash_folder, drafts_folder, enabled, private_allowed, last_checked_at, last_error, created_at, updated_at`

func scanMailbox(scan func(...any) error) (*Mailbox, error) {
	var m Mailbox
	var createdBy, smtpUser, sent, trash, drafts, checked, lastErr sql.NullString
	if err := scan(&m.ID, &m.UserID, &createdBy, &m.Name, &m.EmailAddress, &m.DisplayName, &m.Preset, &m.Username,
		&m.Secret, &m.IMAPHost, &m.IMAPPort, &m.IMAPSecurity, &m.SMTPHost, &m.SMTPPort, &m.SMTPSecurity, &smtpUser,
		&sent, &trash, &drafts, &m.Enabled, &m.PrivateAllowed, &checked, &lastErr, &m.CreatedAt, &m.UpdatedAt); err != nil {
		return nil, err
	}
	m.CreatedByUserID = nullString(createdBy)
	m.SMTPUsername = nullString(smtpUser)
	m.SentFolder = nullString(sent)
	m.TrashFolder = nullString(trash)
	m.DraftsFolder = nullString(drafts)
	m.LastCheckedAt = nullString(checked)
	m.LastError = nullString(lastErr)
	return &m, nil
}

func nullString(v sql.NullString) *string {
	if !v.Valid {
		return nil
	}
	out := v.String
	return &out
}

var errMailboxNotFound = httpserver.New(http.StatusNotFound, "MAILBOX_NOT_FOUND", "This mailbox does not exist.")

// Get reads one mailbox of a person.
func (s *Service) Get(ctx context.Context, userID, id string) (*Mailbox, error) {
	m, err := scanMailbox(s.DB.R.QueryRowContext(ctx,
		`SELECT `+mailboxColumns+` FROM mailboxes WHERE id = ? AND user_id = ?`, id, userID).Scan)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, errMailboxNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("mail: read mailbox: %w", err)
	}
	return m, nil
}

// List is every mailbox of a person, in the order they were added.
func (s *Service) List(ctx context.Context, userID string) ([]*Mailbox, error) {
	rows, err := s.DB.R.QueryContext(ctx,
		`SELECT `+mailboxColumns+` FROM mailboxes WHERE user_id = ? ORDER BY created_at, id`, userID)
	if err != nil {
		return nil, fmt.Errorf("mail: list mailboxes: %w", err)
	}
	defer rows.Close()
	out := []*Mailbox{}
	for rows.Next() {
		m, err := scanMailbox(rows.Scan)
		if err != nil {
			return nil, fmt.Errorf("mail: list mailboxes: %w", err)
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

// Owned refuses mailbox ids the person does not own; router keys use it.
func (s *Service) Owned(ctx context.Context, userID string, ids []string) error {
	for _, id := range ids {
		var found int
		err := s.DB.R.QueryRowContext(ctx, `SELECT 1 FROM mailboxes WHERE id = ? AND user_id = ?`, id, userID).Scan(&found)
		if errors.Is(err, sql.ErrNoRows) {
			return httpserver.New(http.StatusBadRequest, "UNKNOWN_MAILBOX", "One of the chosen mailboxes does not exist.")
		}
		if err != nil {
			return fmt.Errorf("mail: check mailbox: %w", err)
		}
	}
	return nil
}

// Exists reports whether a mailbox of the person exists.
func (s *Service) Exists(userID, id string) bool {
	var found int
	return s.DB.R.QueryRowContext(context.Background(),
		`SELECT 1 FROM mailboxes WHERE id = ? AND user_id = ?`, id, userID).Scan(&found) == nil
}

// Actor is who changes a mailbox: their role and whether they act in their own
// space. Only the instance admin, in their own space, may point a mailbox at a
// local or private server.
type Actor struct {
	UserID  string
	Role    string
	IsOwner bool
}

// mayReachPrivate decides, when servers are set, whether they may be local.
func (s *Service) mayReachPrivate(ctx context.Context, ownerID string, actor Actor) bool {
	if actor.Role != "admin" || !actor.IsOwner || s.IsAdmin == nil {
		return false
	}
	return s.IsAdmin(ctx, ownerID)
}

// allowPrivate is the address rule of a stored mailbox: allowed when it was set
// by the admin and its owner is still the admin, or the instance allows
// private servers for everyone.
func (s *Service) allowPrivate(ctx context.Context, m *Mailbox) bool {
	if s.AllowAllPrivate != nil && s.AllowAllPrivate() {
		return true
	}
	return m.PrivateAllowed && s.IsAdmin != nil && s.IsAdmin(ctx, m.UserID)
}

// CreateMailbox stores a new mailbox.
func (s *Service) CreateMailbox(ctx context.Context, ownerID string, actor Actor, in Input) (*Mailbox, error) {
	m, password, err := in.newMailbox()
	if err != nil {
		return nil, err
	}
	m.PrivateAllowed = s.mayReachPrivate(ctx, ownerID, actor)
	if err := s.assertDestinations(ctx, m); err != nil {
		return nil, err
	}
	sealed, err := s.Sealer.Seal(password)
	if err != nil {
		return nil, fmt.Errorf("mail: seal password: %w", err)
	}
	id := uuid.NewString()
	var createdBy any
	if actor.UserID != "" {
		createdBy = actor.UserID
	}
	if _, err := s.DB.W.ExecContext(ctx, `INSERT INTO mailboxes
		(id, user_id, created_by_user_id, name, email_address, display_name, preset, username, secret_encrypted,
		 imap_host, imap_port, imap_security, smtp_host, smtp_port, smtp_security, smtp_username,
		 sent_folder, trash_folder, drafts_folder, enabled, private_allowed)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		id, ownerID, createdBy, m.Name, m.EmailAddress, m.DisplayName, m.Preset, m.Username, sealed,
		m.IMAPHost, m.IMAPPort, m.IMAPSecurity, m.SMTPHost, m.SMTPPort, m.SMTPSecurity, m.SMTPUsername,
		m.SentFolder, m.TrashFolder, m.DraftsFolder, m.Enabled, m.PrivateAllowed); err != nil {
		return nil, fmt.Errorf("mail: create mailbox: %w", err)
	}
	return s.Get(ctx, ownerID, id)
}

// UpdateMailbox applies a patch. An empty or missing password keeps the stored one.
func (s *Service) UpdateMailbox(ctx context.Context, ownerID string, actor Actor, id string, in Input) (*Mailbox, error) {
	current, err := s.Get(ctx, ownerID, id)
	if err != nil {
		return nil, err
	}
	m, err := in.apply(current)
	if err != nil {
		return nil, err
	}
	// The address rule is decided again whenever a server changes.
	if m.IMAPHost != current.IMAPHost || m.SMTPHost != current.SMTPHost ||
		m.IMAPPort != current.IMAPPort || m.SMTPPort != current.SMTPPort {
		m.PrivateAllowed = s.mayReachPrivate(ctx, ownerID, actor)
		if err := s.assertDestinations(ctx, m); err != nil {
			return nil, err
		}
	}
	secret := current.Secret
	if in.Password != nil && *in.Password != "" {
		if secret, err = s.Sealer.Seal(*in.Password); err != nil {
			return nil, fmt.Errorf("mail: seal password: %w", err)
		}
	}
	if _, err := s.DB.W.ExecContext(ctx, `UPDATE mailboxes SET name = ?, email_address = ?, display_name = ?, preset = ?,
		username = ?, secret_encrypted = ?, imap_host = ?, imap_port = ?, imap_security = ?, smtp_host = ?, smtp_port = ?,
		smtp_security = ?, smtp_username = ?, sent_folder = ?, trash_folder = ?, drafts_folder = ?, enabled = ?,
		private_allowed = ?, updated_at = strftime('%Y-%m-%dT%H:%M:%fZ','now') WHERE id = ? AND user_id = ?`,
		m.Name, m.EmailAddress, m.DisplayName, m.Preset, m.Username, secret, m.IMAPHost, m.IMAPPort, m.IMAPSecurity,
		m.SMTPHost, m.SMTPPort, m.SMTPSecurity, m.SMTPUsername, m.SentFolder, m.TrashFolder, m.DraftsFolder, m.Enabled,
		m.PrivateAllowed, id, ownerID); err != nil {
		return nil, fmt.Errorf("mail: update mailbox: %w", err)
	}
	s.conns.forget(id)
	return s.Get(ctx, ownerID, id)
}

// DeleteMailbox removes a mailbox. Keys that named it simply lose it.
func (s *Service) DeleteMailbox(ctx context.Context, ownerID, id string) error {
	if _, err := s.Get(ctx, ownerID, id); err != nil {
		return err
	}
	if _, err := s.DB.W.ExecContext(ctx, `DELETE FROM mailboxes WHERE id = ? AND user_id = ?`, id, ownerID); err != nil {
		return fmt.Errorf("mail: delete mailbox: %w", err)
	}
	s.conns.forget(id)
	return nil
}

// recordCheck stores the outcome of a connection test or a failed login.
func (s *Service) recordCheck(ctx context.Context, id string, failure error) {
	var lastErr any
	if failure != nil {
		lastErr = failure.Error()
	}
	if _, err := s.DB.W.ExecContext(ctx, `UPDATE mailboxes SET last_checked_at = strftime('%Y-%m-%dT%H:%M:%fZ','now'),
		last_error = ? WHERE id = ?`, lastErr, id); err != nil && s.Log != nil {
		s.Log.Warn("mail: record check", "error", err)
	}
}

// password opens a mailbox's sealed password.
func (s *Service) password(m *Mailbox) (string, error) {
	plain, err := s.Sealer.Open(m.Secret)
	if err != nil {
		return "", fmt.Errorf("mail: open password: %w", err)
	}
	return plain, nil
}

// assertDestinations refuses local or private servers for a mailbox that may
// only reach public ones.
func (s *Service) assertDestinations(ctx context.Context, m *Mailbox) error {
	if m.PrivateAllowed || (s.AllowAllPrivate != nil && s.AllowAllPrivate()) {
		return nil
	}
	for _, host := range []string{m.IMAPHost, m.SMTPHost} {
		private, err := s.isPrivateHost(ctx, strings.TrimSpace(host))
		if err != nil {
			return httpserver.New(http.StatusBadRequest, "UNKNOWN_HOST", fmt.Sprintf("The server %s could not be found.", host))
		}
		if private {
			return httpserver.New(http.StatusBadRequest, "PRIVATE_ADDRESS",
				"This server is on a local or private network. Only the instance admin can use those.")
		}
	}
	return nil
}
