package routerkeys

import (
	"context"
	"encoding/json"
	"fmt"
)

// Mail permissions a key can hold on a mailbox.
const (
	MailRead     = "read"
	MailSend     = "send"
	MailOrganize = "organize"
	MailDelete   = "delete"
)

// MailPermissions lists every mail permission in display order.
var MailPermissions = []string{MailRead, MailSend, MailOrganize, MailDelete}

// Mail access modes. A key without mail access stores NULL.
const (
	MailModeAll      = "all"
	MailModeSelected = "selected"
)

// maxMailGrants caps how many mailboxes one key can name.
const maxMailGrants = 100

// MailAccess is which mailboxes a key may use and how: every mailbox of its
// owner with one set of permissions ("all"), or only the listed ones.
type MailAccess struct {
	Mode        string      `json:"mode"`
	Permissions []string    `json:"permissions,omitempty"`
	Mailboxes   []MailGrant `json:"mailboxes,omitempty"`
}

// MailGrant is one mailbox a key may use, with its permissions.
type MailGrant struct {
	ID          string   `json:"id"`
	Permissions []string `json:"permissions"`
}

// ParseMailAccess reads a stored mail_access_json; nil means no access.
func ParseMailAccess(stored *string) *MailAccess {
	if stored == nil || *stored == "" {
		return nil
	}
	var access MailAccess
	if err := json.Unmarshal([]byte(*stored), &access); err != nil {
		return nil
	}
	if access.Mode != MailModeAll && access.Mode != MailModeSelected {
		return nil
	}
	return &access
}

// MailAccess is the row's mail access, nil when it has none. Keys of pool
// partners never reach mail, whatever is stored; keys of connected apps do once
// the user allows it.
func (r *Row) MailAccess() *MailAccess {
	if r == nil || r.PeerLinkID != nil {
		return nil
	}
	return ParseMailAccess(r.MailAccessJSON)
}

// MailAllows reports whether the access grants perm on mailboxID.
func (a *MailAccess) MailAllows(mailboxID, perm string) bool {
	return contains(a.MailPermissionsFor(mailboxID), perm)
}

// MailPermissionsFor is what the access grants on one mailbox (nil: nothing).
func (a *MailAccess) MailPermissionsFor(mailboxID string) []string {
	if a == nil {
		return nil
	}
	if a.Mode == MailModeAll {
		return a.Permissions
	}
	for _, grant := range a.Mailboxes {
		if grant.ID == mailboxID {
			return grant.Permissions
		}
	}
	return nil
}

// MailboxIDs are the mailboxes a "selected" access names.
func (a *MailAccess) MailboxIDs() []string {
	if a == nil || a.Mode != MailModeSelected {
		return nil
	}
	ids := make([]string, 0, len(a.Mailboxes))
	for _, grant := range a.Mailboxes {
		ids = append(ids, grant.ID)
	}
	return ids
}

func contains(list []string, value string) bool {
	for _, item := range list {
		if item == value {
			return true
		}
	}
	return false
}

// normalizePermissions orders and de-duplicates permissions, refusing unknown
// ones.
func normalizePermissions(path string, perms []string) ([]string, error) {
	out := []string{}
	for _, known := range MailPermissions {
		if contains(perms, known) {
			out = append(out, known)
		}
	}
	for _, perm := range perms {
		if !contains(MailPermissions, perm) {
			return nil, validationError(path, fmt.Sprintf("Unknown mail permission '%s'", perm))
		}
	}
	return out, nil
}

// validateMailAccess checks the shape of a mail access body and normalizes it.
func validateMailAccess(access *MailAccess) error {
	if access == nil {
		return nil
	}
	switch access.Mode {
	case MailModeAll:
		perms, err := normalizePermissions("mailAccess.permissions", access.Permissions)
		if err != nil {
			return err
		}
		access.Permissions = perms
		access.Mailboxes = nil
	case MailModeSelected:
		if len(access.Mailboxes) > maxMailGrants {
			return validationError("mailAccess.mailboxes", fmt.Sprintf("Array must contain at most %d element(s)", maxMailGrants))
		}
		seen := map[string]bool{}
		grants := make([]MailGrant, 0, len(access.Mailboxes))
		for _, grant := range access.Mailboxes {
			if err := checkText("mailAccess.mailboxes.id", grant.ID, 1, 64); err != nil {
				return err
			}
			if seen[grant.ID] {
				continue
			}
			seen[grant.ID] = true
			perms, err := normalizePermissions("mailAccess.mailboxes.permissions", grant.Permissions)
			if err != nil {
				return err
			}
			if len(perms) > 0 {
				grants = append(grants, MailGrant{ID: grant.ID, Permissions: perms})
			}
		}
		access.Mailboxes = grants
		access.Permissions = nil
	default:
		mode := access.Mode
		return checkEnum("mailAccess.mode", &mode, MailModeAll, MailModeSelected)
	}
	return nil
}

// encodeMailAccess turns an access into the stored column: NULL for none or
// for an access that grants nothing.
func encodeMailAccess(access *MailAccess) (any, error) {
	if access == nil {
		return nil, nil
	}
	if access.Mode == MailModeAll && len(access.Permissions) == 0 {
		return nil, nil
	}
	if access.Mode == MailModeSelected && len(access.Mailboxes) == 0 {
		return nil, nil
	}
	encoded, err := json.Marshal(access)
	if err != nil {
		return nil, fmt.Errorf("routerkeys: encode mail access: %w", err)
	}
	return string(encoded), nil
}

// prepareMailAccess checks the mailboxes an access names belong to the owner
// and returns the column value.
func (k *Keys) prepareMailAccess(userID string, access *MailAccess) (any, error) {
	if access != nil && k.MailboxesOwned != nil {
		if ids := access.MailboxIDs(); len(ids) > 0 {
			if err := k.MailboxesOwned(context.Background(), userID, ids); err != nil {
				return nil, err
			}
		}
	}
	return encodeMailAccess(access)
}

// publicMailAccess is the access as the keys API shows it, without mailboxes
// that no longer exist.
func (k *Keys) publicMailAccess(row *Row) *MailAccess {
	access := ParseMailAccess(row.MailAccessJSON)
	if access == nil || access.Mode != MailModeSelected || k.MailboxExists == nil {
		return access
	}
	kept := access.Mailboxes[:0:0]
	for _, grant := range access.Mailboxes {
		if k.MailboxExists(row.UserID, grant.ID) {
			kept = append(kept, grant)
		}
	}
	access.Mailboxes = kept
	return access
}
