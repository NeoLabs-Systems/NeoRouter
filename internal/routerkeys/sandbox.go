package routerkeys

import (
	"encoding/json"
	"fmt"
)

// SandboxAccess records whether a router key is permitted to start and operate
// cloud sandboxes. Existing keys store NULL (disabled) and must opt in.
type SandboxAccess struct {
	Enabled bool `json:"enabled"`
}

// ParseSandboxAccess reads a stored sandbox_access_json column; nil means
// sandboxes are disabled for the key.
func ParseSandboxAccess(stored *string) *SandboxAccess {
	if stored == nil || *stored == "" {
		return nil
	}
	var access SandboxAccess
	if err := json.Unmarshal([]byte(*stored), &access); err != nil {
		return nil
	}
	if !access.Enabled {
		return nil
	}
	return &access
}

// SandboxAccess returns the key's sandbox permission, or nil when disabled.
// Keys belonging to pool partners never get sandbox access, whatever is stored.
func (r *Row) SandboxAccess() *SandboxAccess {
	if r == nil || r.PeerLinkID != nil {
		return nil
	}
	return ParseSandboxAccess(r.SandboxAccessJSON)
}

// AllowSandboxes reports whether this router key may use sandboxes.
func (r *Row) AllowSandboxes() bool {
	if r == nil || r.PeerLinkID != nil {
		return false
	}
	if sa := r.ServiceAccess(); sa != nil {
		if entry, ok := sa[ServiceSandbox]; ok {
			return entry.Enabled && (entry.AllowFree || entry.AllowPlan || entry.AllowPaid)
		}
	}
	access := r.SandboxAccess()
	return access != nil && access.Enabled
}

// encodeSandboxAccess turns an opt-in boolean into the stored column: NULL when
// disabled, JSON when enabled.
func encodeSandboxAccess(enabled bool) (any, error) {
	if !enabled {
		return nil, nil
	}
	encoded, err := json.Marshal(SandboxAccess{Enabled: true})
	if err != nil {
		return nil, fmt.Errorf("routerkeys: encode sandbox access: %w", err)
	}
	return string(encoded), nil
}
