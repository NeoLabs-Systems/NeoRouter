package routerkeys

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
)

// ExtensionAccess checks and shows the rights a key holds on extensions
// (internal/extensions). The keys store keeps each extension's access as
// opaque JSON under the extension's id in extension_access_json.
type ExtensionAccess interface {
	// NormalizeKeyAccess checks an access for one extension and returns what
	// to store; nil means none.
	NormalizeKeyAccess(ctx context.Context, ownerID, id string, raw json.RawMessage) (json.RawMessage, error)
	// PublicKeyAccess is the stored access as the keys API shows it.
	PublicKeyAccess(ctx context.Context, ownerID string, stored map[string]json.RawMessage) map[string]json.RawMessage
}

// maxAccessEntries caps how many extensions one request may set.
const maxAccessEntries = 32

// StoredAccess is every extension access the row holds.
func (r *Row) StoredAccess() map[string]json.RawMessage {
	out := map[string]json.RawMessage{}
	if r == nil || r.ExtensionAccessJSON == nil || *r.ExtensionAccessJSON == "" {
		return out
	}
	if err := json.Unmarshal([]byte(*r.ExtensionAccessJSON), &out); err != nil {
		return map[string]json.RawMessage{}
	}
	return out
}

// ExtensionAccess is the row's access on one extension, nil when it has none.
// Keys of pool partners never reach an extension, whatever is stored.
func (r *Row) ExtensionAccess(id string) json.RawMessage {
	if r == nil || r.PeerLinkID != nil {
		return nil
	}
	raw, ok := r.StoredAccess()[id]
	if !ok || len(raw) == 0 || string(raw) == "null" {
		return nil
	}
	return raw
}

// requestedAccess is what a request asks to change, per extension: the
// generic "access" object plus the older "mailAccess" field, kept so clients
// written before extensions existed still work.
func (in *Input) requestedAccess() map[string]json.RawMessage {
	out := map[string]json.RawMessage{}
	if in.Access.Value != nil {
		for id, raw := range *in.Access.Value {
			out[id] = raw
		}
	}
	if in.MailAccess.Set {
		if in.MailAccess.Value == nil {
			out["mail"] = json.RawMessage("null")
		} else {
			out["mail"] = *in.MailAccess.Value
		}
	}
	return out
}

// validateAccess checks the shape of the access a request sends.
func validateAccess(in *Input) error {
	requested := in.requestedAccess()
	if len(requested) > maxAccessEntries {
		return validationError("access", fmt.Sprintf("Object must contain at most %d key(s)", maxAccessEntries))
	}
	for id := range requested {
		if err := checkText("access", id, 1, 64); err != nil {
			return err
		}
	}
	return nil
}

// mergeAccess applies a request's access changes to what a key already holds
// and returns the column value (NULL when nothing is left). Extensions the
// request leaves out keep their access, also while they are switched off.
func (k *Keys) mergeAccess(ownerID string, current map[string]json.RawMessage, in Input) (any, bool, error) {
	requested := in.requestedAccess()
	if len(requested) == 0 {
		return nil, false, nil
	}
	ids := make([]string, 0, len(requested))
	for id := range requested {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		var normalized json.RawMessage
		if k.Extensions == nil {
			if string(requested[id]) != "null" {
				return nil, false, validationError("access."+id, "Unknown extension")
			}
		} else {
			var err error
			if normalized, err = k.Extensions.NormalizeKeyAccess(context.Background(), ownerID, id, requested[id]); err != nil {
				return nil, false, err
			}
		}
		if normalized == nil {
			delete(current, id)
		} else {
			current[id] = normalized
		}
	}
	if len(current) == 0 {
		return nil, true, nil
	}
	encoded, err := json.Marshal(current)
	if err != nil {
		return nil, false, fmt.Errorf("routerkeys: encode access: %w", err)
	}
	return string(encoded), true, nil
}

// publicAccess is the key's access as the keys API shows it.
func (k *Keys) publicAccess(row *Row) map[string]json.RawMessage {
	stored := row.StoredAccess()
	if k.Extensions == nil || len(stored) == 0 || row.PeerLinkID != nil {
		return map[string]json.RawMessage{}
	}
	return k.Extensions.PublicKeyAccess(context.Background(), row.UserID, stored)
}
