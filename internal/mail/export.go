package mail

import (
	"context"
	"fmt"
)

// ExportMailbox is one connected mailbox in the account export, without its
// password.
type ExportMailbox struct {
	ID            string  `json:"id"`
	Name          string  `json:"name"`
	EmailAddress  string  `json:"email_address"`
	DisplayName   string  `json:"display_name"`
	Preset        string  `json:"preset"`
	Username      string  `json:"username"`
	IMAPHost      string  `json:"imap_host"`
	IMAPPort      int     `json:"imap_port"`
	SMTPHost      string  `json:"smtp_host"`
	SMTPPort      int     `json:"smtp_port"`
	Enabled       bool    `json:"enabled"`
	CreatedAt     string  `json:"created_at"`
	LastCheckedAt *string `json:"last_checked_at"`
}

// export lists everything stored about a person's mailboxes. It is part of the
// account export whether or not Email is switched on: the data is still there.
func (s *Service) export(ctx context.Context, userID string) (any, error) {
	rows, err := s.DB.R.QueryContext(ctx, `SELECT id, name, email_address, display_name, preset, username, imap_host,
		imap_port, smtp_host, smtp_port, enabled, created_at, last_checked_at
		FROM mailboxes WHERE user_id = ? ORDER BY created_at`, userID)
	if err != nil {
		return nil, fmt.Errorf("mail: export mailboxes: %w", err)
	}
	defer rows.Close()
	out := []ExportMailbox{}
	for rows.Next() {
		var m ExportMailbox
		if err := rows.Scan(&m.ID, &m.Name, &m.EmailAddress, &m.DisplayName, &m.Preset, &m.Username, &m.IMAPHost,
			&m.IMAPPort, &m.SMTPHost, &m.SMTPPort, &m.Enabled, &m.CreatedAt, &m.LastCheckedAt); err != nil {
			return nil, fmt.Errorf("mail: export mailboxes: %w", err)
		}
		out = append(out, m)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("mail: export mailboxes: %w", err)
	}
	return out, nil
}
