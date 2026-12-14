// Package extensions is NeoRouter's add-on system: optional features that sit
// beside the core app instead of in it. Each one lives on the Extensions page
// with everything it needs, and reaches the rest of the app only through the
// hooks it registers here (router key rights, team rights, a status line).
//
// An extension works on up to three levels:
//
//   - Availability (admins): whether people on this server may use it at all:
//     everyone, admins only, or off.
//   - Server setup (admins): settings that hold for everyone. A server
//     extension is on for everyone once it is available.
//   - Personal (each person): a personal extension is switched on by each
//     person for their own space and set up there.
//
// Turning an extension off pauses it: its data and the key rights that point
// at it stay stored and come back when it is switched on again.
package extensions

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"sort"
	"sync"

	"github.com/NeoLabs-Systems/neorouter/internal/httpserver"
)

// Scope says who sets an extension up.
type Scope string

const (
	// Personal extensions are switched on and set up by each person.
	Personal Scope = "personal"
	// Server extensions are set up once by an admin and hold for everyone.
	Server Scope = "server"
)

// Availability is who on the server may use an extension.
type Availability string

const (
	Everyone   Availability = "everyone"
	AdminsOnly Availability = "admins"
	Off        Availability = "off"
)

// Valid reports whether a is one of the known values.
func (a Availability) Valid() bool {
	return a == Everyone || a == AdminsOnly || a == Off
}

// KeyAccess lets router keys hold rights on an extension (which mailboxes a
// key may read, for instance). The access is the extension's own JSON: the
// keys store keeps it opaque, under the extension's id.
type KeyAccess interface {
	// NormalizeAccess checks an access a person wants to give one of their
	// keys and returns what to store; nil (or JSON null) means no access.
	NormalizeAccess(ctx context.Context, ownerID string, raw json.RawMessage) (json.RawMessage, error)
	// PublicAccess is a stored access as the keys API shows it, for example
	// without resources that no longer exist.
	PublicAccess(ctx context.Context, ownerID string, stored json.RawMessage) json.RawMessage
}

// Extension is one registered extension.
type Extension struct {
	// ID is the stable identifier ("mail"); the app keys its UI by it.
	ID    string
	Scope Scope
	// Default is the availability until an admin changes it.
	Default Availability
	// KeyAccess, when set, lets router keys hold rights on the extension.
	KeyAccess KeyAccess
	// TeamPermissions are the team rights the extension brings ("mail.view",
	// …). The first one is the right to see it in someone else's space.
	TeamPermissions []string
	// Status is a short machine-readable summary of the owner's setup for the
	// extension card, such as {"mailboxes": 2}. Optional.
	Status func(ctx context.Context, ownerID string) (map[string]any, error)
	// ManagedAccountID, when set, returns the provider_accounts id managed by
	// this extension (empty if not set up yet). While the extension is active
	// for a space owner, the catalog shares that connection's models into their
	// space; while off, the connection is hidden even from its backing owner.
	ManagedAccountID func(ctx context.Context) string
}

// Store is the settings store the registry keeps its switches in
// (internal/settings).
type Store interface {
	GetGlobal(ctx context.Context, key string) (json.RawMessage, bool, error)
	SetGlobal(ctx context.Context, key string, value any) error
	GetUserSetting(ctx context.Context, userID, key string) (json.RawMessage, bool, error)
	SetUserSetting(ctx context.Context, userID, key string, value any) error
}

// Registry holds every extension and answers whether one is on for a person.
type Registry struct {
	Store Store
	// IsAdmin reports whether an account is an instance admin.
	IsAdmin func(ctx context.Context, userID string) bool

	mu   sync.RWMutex
	list []*Extension
	byID map[string]*Extension
}

// New builds an empty registry.
func New(store Store, isAdmin func(ctx context.Context, userID string) bool) *Registry {
	return &Registry{Store: store, IsAdmin: isAdmin, byID: map[string]*Extension{}}
}

// Register adds extensions; a second extension with the same id panics, since
// that is a wiring mistake.
func (r *Registry) Register(exts ...*Extension) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, ext := range exts {
		if ext == nil || ext.ID == "" {
			panic("extensions: extension without id")
		}
		if _, dup := r.byID[ext.ID]; dup {
			panic("extensions: duplicate extension " + ext.ID)
		}
		if ext.Scope == "" {
			ext.Scope = Personal
		}
		if !ext.Default.Valid() {
			ext.Default = Everyone
		}
		r.byID[ext.ID] = ext
		r.list = append(r.list, ext)
	}
	sort.SliceStable(r.list, func(i, j int) bool { return r.list[i].ID < r.list[j].ID })
}

// Get returns a registered extension, or nil.
func (r *Registry) Get(id string) *Extension {
	if r == nil {
		return nil
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.byID[id]
}

// All lists the extensions in a stable order.
func (r *Registry) All() []*Extension {
	if r == nil {
		return nil
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	return append([]*Extension(nil), r.list...)
}

func availabilityKey(id string) string { return "extension." + id + ".availability" }
func enabledKey(id string) string      { return "extension." + id + ".enabled" }

// Availability is who may use an extension on this server.
func (r *Registry) Availability(ctx context.Context, id string) Availability {
	ext := r.Get(id)
	if ext == nil {
		return Off
	}
	raw, found, err := r.Store.GetGlobal(ctx, availabilityKey(id))
	if err != nil || !found {
		return ext.Default
	}
	var value Availability
	if json.Unmarshal(raw, &value) != nil || !value.Valid() {
		return ext.Default
	}
	return value
}

// SetAvailability stores who may use an extension.
func (r *Registry) SetAvailability(ctx context.Context, id string, value Availability) error {
	if r.Get(id) == nil {
		return ErrUnknown
	}
	if !value.Valid() {
		return httpserver.New(http.StatusBadRequest, "VALIDATION_ERROR", "availability: Expected 'everyone' | 'admins' | 'off'")
	}
	return r.Store.SetGlobal(ctx, availabilityKey(id), string(value))
}

// Available reports whether a person may use an extension on this server.
func (r *Registry) Available(ctx context.Context, id, userID string) bool {
	switch r.Availability(ctx, id) {
	case Everyone:
		return true
	case AdminsOnly:
		return r.IsAdmin != nil && r.IsAdmin(ctx, userID)
	}
	return false
}

// Enabled reports whether the owner switched a personal extension on. A
// server extension has no personal switch: it is on wherever it is available.
func (r *Registry) Enabled(ctx context.Context, id, ownerID string) bool {
	ext := r.Get(id)
	if ext == nil {
		return false
	}
	// A server extension is set up for everyone, so it starts on; a
	// personal one starts off. Either way the person may switch it.
	raw, found, err := r.Store.GetUserSetting(ctx, ownerID, enabledKey(id))
	if err != nil || !found {
		return ext.Scope == Server
	}
	var on bool
	return json.Unmarshal(raw, &on) == nil && on
}

// SetEnabled switches an extension on or off for its owner's space. For a
// server extension this only leaves that space out; it stays set up for
// everyone else.
func (r *Registry) SetEnabled(ctx context.Context, id, ownerID string, on bool) error {
	if r.Get(id) == nil {
		return ErrUnknown
	}
	if on && !r.Available(ctx, id, ownerID) {
		return ErrUnavailable
	}
	return r.Store.SetUserSetting(ctx, ownerID, enabledKey(id), on)
}

// Active reports whether an extension works for the owner's space right now:
// available to the owner and, for a personal one, switched on.
func (r *Registry) Active(ctx context.Context, id, ownerID string) bool {
	if r == nil {
		return false
	}
	return r.Get(id) != nil && r.Available(ctx, id, ownerID) && r.Enabled(ctx, id, ownerID)
}

// ErrUnknown answers a request for an extension that does not exist.
var ErrUnknown = httpserver.New(http.StatusNotFound, "EXTENSION_NOT_FOUND", "There is no such extension.")

// ErrUnavailable answers turning on an extension the server does not offer.
var ErrUnavailable = httpserver.New(http.StatusForbidden, "EXTENSION_UNAVAILABLE",
	"This extension is not available on this server. Ask your admin.")

// NotActive is the error a feature answers while its extension is off.
func NotActive(id string) error {
	return httpserver.New(http.StatusForbidden, "EXTENSION_OFF",
		fmt.Sprintf("The %s extension is turned off. Turn it on under Extensions.", id),
		map[string]any{"extension": id})
}

// Guard refuses requests while the extension is off for the space owner the
// request works on. owner resolves that owner; "" lets the request through
// to its own authentication answer.
func (r *Registry) Guard(id string, owner func(*http.Request) string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if ownerID := owner(req); ownerID != "" && !r.Active(req.Context(), id, ownerID) {
			httpserver.WriteError(w, req, nil, NotActive(id))
			return
		}
		next.ServeHTTP(w, req)
	})
}

// NormalizeKeyAccess checks the access a key should get on one extension and
// returns what to store (nil: none). Only active extensions with key rights
// accept access; clearing it (null) always works.
func (r *Registry) NormalizeKeyAccess(ctx context.Context, ownerID, id string, raw json.RawMessage) (json.RawMessage, error) {
	ext := r.Get(id)
	if ext == nil || ext.KeyAccess == nil {
		return nil, httpserver.New(http.StatusBadRequest, "VALIDATION_ERROR", "access."+id+": Unknown extension")
	}
	if isNull(raw) {
		return nil, nil
	}
	if !r.Active(ctx, id, ownerID) {
		return nil, NotActive(id)
	}
	out, err := ext.KeyAccess.NormalizeAccess(ctx, ownerID, raw)
	if err != nil || isNull(out) {
		return nil, err
	}
	return out, nil
}

// PublicKeyAccess is a key's stored access as the keys API shows it: only for
// extensions that are on for the owner, each through its own PublicAccess.
func (r *Registry) PublicKeyAccess(ctx context.Context, ownerID string, stored map[string]json.RawMessage) map[string]json.RawMessage {
	out := map[string]json.RawMessage{}
	for id, raw := range stored {
		ext := r.Get(id)
		if ext == nil || ext.KeyAccess == nil || isNull(raw) || !r.Active(ctx, id, ownerID) {
			continue
		}
		if public := ext.KeyAccess.PublicAccess(ctx, ownerID, raw); !isNull(public) {
			out[id] = public
		}
	}
	return out
}

// ManagedAccountsJSON returns a JSON array of all provider_accounts ids owned
// by registered extensions.
func (r *Registry) ManagedAccountsJSON(ctx context.Context) string {
	var ids []string
	for _, ext := range r.All() {
		if ext.ManagedAccountID == nil {
			continue
		}
		if id := ext.ManagedAccountID(ctx); id != "" {
			ids = append(ids, id)
		}
	}
	return jsonStringArray(ids)
}

// SharedAccountsJSON returns a JSON array of provider_accounts ids managed by
// extensions that are currently active for ownerID.
func (r *Registry) SharedAccountsJSON(ctx context.Context, ownerID string) string {
	var ids []string
	for _, ext := range r.All() {
		if ext.ManagedAccountID == nil || !r.Active(ctx, ext.ID, ownerID) {
			continue
		}
		if id := ext.ManagedAccountID(ctx); id != "" {
			ids = append(ids, id)
		}
	}
	return jsonStringArray(ids)
}

func jsonStringArray(ids []string) string {
	if len(ids) == 0 {
		return "[]"
	}
	raw, err := json.Marshal(ids)
	if err != nil {
		return "[]"
	}
	return string(raw)
}

func isNull(raw json.RawMessage) bool {
	return len(raw) == 0 || string(raw) == "null"
}
