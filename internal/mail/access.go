package mail

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/NeoLabs-Systems/neorouter/internal/extensions"
	"github.com/NeoLabs-Systems/neorouter/internal/httpserver"
)

// Mail permissions a key can hold on a mailbox.
const (
	PermRead     = "read"
	PermSend     = "send"
	PermOrganize = "organize"
	PermDelete   = "delete"
)

// Permissions lists every mail permission in display order.
var Permissions = []string{PermRead, PermSend, PermOrganize, PermDelete}

// Access modes.
const (
	ModeAll      = "all"
	ModeSelected = "selected"
)

// maxGrants caps how many mailboxes one key can name.
const maxGrants = 100

// Access is which mailboxes a key may use and how: every mailbox of its owner
// with one set of permissions ("all"), or only the listed ones. It is what the
// mail extension stores on a router key under "mail".
type Access struct {
	Mode        string   `json:"mode"`
	Permissions []string `json:"permissions,omitempty"`
	Mailboxes   []Grant  `json:"mailboxes,omitempty"`
}

// Grant is one mailbox a key may use, with its permissions.
type Grant struct {
	ID          string   `json:"id"`
	Permissions []string `json:"permissions"`
}

// ParseAccess reads a stored access; nil means no access.
func ParseAccess(raw json.RawMessage) *Access {
	if len(raw) == 0 || string(raw) == "null" {
		return nil
	}
	var access Access
	if err := json.Unmarshal(raw, &access); err != nil {
		return nil
	}
	if access.Mode != ModeAll && access.Mode != ModeSelected {
		return nil
	}
	return &access
}

// Allows reports whether the access grants perm on mailboxID.
func (a *Access) Allows(mailboxID, perm string) bool {
	return contains(a.PermissionsFor(mailboxID), perm)
}

// PermissionsFor is what the access grants on one mailbox (nil: nothing).
func (a *Access) PermissionsFor(mailboxID string) []string {
	if a == nil {
		return nil
	}
	if a.Mode == ModeAll {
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
func (a *Access) MailboxIDs() []string {
	if a == nil || a.Mode != ModeSelected {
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

func accessError(path, message string) error {
	return httpserver.New(http.StatusBadRequest, "VALIDATION_ERROR", "access.mail."+path+": "+message)
}

// normalizePermissions orders and de-duplicates permissions, refusing unknown
// ones.
func normalizePermissions(path string, perms []string) ([]string, error) {
	for _, perm := range perms {
		if !contains(Permissions, perm) {
			return nil, accessError(path, fmt.Sprintf("Unknown mail permission '%s'", perm))
		}
	}
	out := []string{}
	for _, known := range Permissions {
		if contains(perms, known) {
			out = append(out, known)
		}
	}
	return out, nil
}

// normalize checks the shape of an access and normalizes it; nil means the
// access grants nothing.
func normalize(access *Access) (*Access, error) {
	switch access.Mode {
	case ModeAll:
		perms, err := normalizePermissions("permissions", access.Permissions)
		if err != nil {
			return nil, err
		}
		if len(perms) == 0 {
			return nil, nil
		}
		return &Access{Mode: ModeAll, Permissions: perms}, nil
	case ModeSelected:
		if len(access.Mailboxes) > maxGrants {
			return nil, accessError("mailboxes", fmt.Sprintf("Array must contain at most %d element(s)", maxGrants))
		}
		seen := map[string]bool{}
		grants := make([]Grant, 0, len(access.Mailboxes))
		for _, grant := range access.Mailboxes {
			if len(grant.ID) < 1 || len(grant.ID) > 64 {
				return nil, accessError("mailboxes.id", "String must contain between 1 and 64 character(s)")
			}
			if seen[grant.ID] {
				continue
			}
			seen[grant.ID] = true
			perms, err := normalizePermissions("mailboxes.permissions", grant.Permissions)
			if err != nil {
				return nil, err
			}
			if len(perms) > 0 {
				grants = append(grants, Grant{ID: grant.ID, Permissions: perms})
			}
		}
		if len(grants) == 0 {
			return nil, nil
		}
		return &Access{Mode: ModeSelected, Mailboxes: grants}, nil
	}
	return nil, accessError("mode", fmt.Sprintf("Invalid enum value. Expected 'all' | 'selected', received '%s'", access.Mode))
}

// keyAccess is the mail extension's router-key rights
// (extensions.KeyAccess).
type keyAccess struct{ s *Service }

// KeyAccess is the hook the extension registry calls for router keys.
func (s *Service) KeyAccess() keyAccess { return keyAccess{s: s} }

// NormalizeAccess checks the access and that every mailbox it names belongs to
// the owner.
func (k keyAccess) NormalizeAccess(ctx context.Context, ownerID string, raw json.RawMessage) (json.RawMessage, error) {
	var in Access
	if err := json.Unmarshal(raw, &in); err != nil {
		return nil, accessError("mode", "Expected object")
	}
	access, err := normalize(&in)
	if err != nil || access == nil {
		return nil, err
	}
	if ids := access.MailboxIDs(); len(ids) > 0 {
		if err := k.s.Owned(ctx, ownerID, ids); err != nil {
			return nil, err
		}
	}
	return json.Marshal(access)
}

// PublicAccess drops mailboxes that no longer exist.
func (k keyAccess) PublicAccess(_ context.Context, ownerID string, stored json.RawMessage) json.RawMessage {
	access := ParseAccess(stored)
	if access == nil {
		return nil
	}
	if access.Mode == ModeSelected {
		kept := access.Mailboxes[:0:0]
		for _, grant := range access.Mailboxes {
			if k.s.Exists(ownerID, grant.ID) {
				kept = append(kept, grant)
			}
		}
		access.Mailboxes = kept
	}
	out, err := json.Marshal(access)
	if err != nil {
		return nil
	}
	return out
}

// Extension is the mail extension as the extension registry knows it:
// personal (everyone connects their own mailboxes), available to everyone
// until an admin says otherwise, with router-key rights, team rights, its own
// endpoints (the MCP server among them), export block and docs chapter.
func (s *Service) Extension() *extensions.Extension {
	return &extensions.Extension{
		ID:              ExtensionID,
		Scope:           extensions.Personal,
		Default:         extensions.Everyone,
		KeyAccess:       s.KeyAccess(),
		TeamPermissions: []string{"mail.view", "mail.manage", "mail.delete"},
		KeyRoutes:       s.APIRoutes,
		Routes: func(mux *http.ServeMux) {
			s.ManageRoutes(mux)
			s.PlaygroundRoutes(mux)
		},
		Export:  &extensions.Export{Key: "mailboxes", Read: s.export},
		APIDocs: APIDocs,
		Status: func(ctx context.Context, ownerID string) (map[string]any, error) {
			list, err := s.List(ctx, ownerID)
			if err != nil {
				return nil, err
			}
			return map[string]any{"mailboxes": len(list)}, nil
		},
	}
}
