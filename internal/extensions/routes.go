package extensions

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/NeoLabs-Systems/neolabs-go/httpx"
	"github.com/NeoLabs-Systems/neorouter/internal/httpserver"
)

// Space is the request's resolved space (internal/teams).
type Space struct {
	OwnerID string
	ActorID string
	// Can reports whether the actor holds a team right in the space; in their
	// own space a person holds every right.
	Can func(permission string) bool
}

// Own reports whether the request works on the actor's own space.
func (s Space) Own() bool { return s.ActorID != "" && s.ActorID == s.OwnerID }

// Routes serves the Extensions page:
//
//	GET   /api/v1/extensions        what the page lists for this space
//	PATCH /api/v1/extensions/{id}   {"enabled": bool}, own space, or a member
//	                                holding the extension's SwitchRight
//
// and, mounted behind the admin guard by AdminRoutes:
//
//	PATCH /api/v1/admin/extensions/{id}   {"availability": "everyone"|"admins"|"off"}
type Routes struct {
	Registry *Registry
	Log      *slog.Logger
	// Space resolves the request's space; false means no session.
	Space func(r *http.Request) (Space, bool)
}

// PublicExtension is one extension as the page shows it.
type PublicExtension struct {
	ID    string `json:"id"`
	Scope Scope  `json:"scope"`
	// Available: the space owner may use it on this server.
	Available bool `json:"available"`
	// Enabled: switched on.
	Enabled bool `json:"enabled"`
	// Active: available and enabled, so the rest of the app shows it.
	Active bool `json:"active"`
	// Availability is only sent to admins in their own space.
	Availability Availability `json:"availability,omitempty"`
	KeyAccess    bool         `json:"keyAccess"`
	// CanSwitch: the caller may flip Enabled for this space.
	CanSwitch bool `json:"canSwitch"`
	// Fixed: admins cannot change who may use it.
	Fixed  bool           `json:"fixed,omitempty"`
	Status map[string]any `json:"status,omitempty"`
	// TeamPermissions are the team rights the extension brings.
	TeamPermissions []string `json:"teamPermissions"`
}

type listBody struct {
	Extensions []PublicExtension `json:"extensions"`
	// IsAdmin: the caller may change availability (admin, own space).
	IsAdmin bool `json:"isAdmin"`
	// CanManage: the caller may switch extensions on and off (own space).
	CanManage bool `json:"canManage"`
}

// Mount registers the session routes.
func (rt *Routes) Mount(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/v1/extensions", rt.list)
	mux.HandleFunc("PATCH /api/v1/extensions/{id}", rt.setEnabled)
}

// AdminRoutes registers the admin route; mount it behind the admin guard.
func (rt *Routes) AdminRoutes(mux *http.ServeMux) {
	mux.HandleFunc("PATCH /api/v1/admin/extensions/{id}", rt.setAvailability)
}

func (rt *Routes) space(r *http.Request) (Space, error) {
	if rt.Space != nil {
		if space, ok := rt.Space(r); ok && space.ActorID != "" {
			if space.Can == nil {
				space.Can = func(string) bool { return space.Own() }
			}
			return space, nil
		}
	}
	return Space{}, httpserver.New(http.StatusUnauthorized, "AUTHENTICATION_REQUIRED", "A valid session is required.")
}

func (rt *Routes) fail(w http.ResponseWriter, r *http.Request, err error) {
	httpserver.WriteError(w, r, rt.Log, err)
}

// List is what the Extensions page shows for a space.
//
// In their own space an admin sees every extension, anyone else the ones the
// server offers them. A team member in someone else's space sees only the
// extensions that are on there and that they were given the view right of.
func (rt *Routes) List(ctx context.Context, space Space) listBody {
	reg := rt.Registry
	own := space.Own()
	admin := own && reg.IsAdmin != nil && reg.IsAdmin(ctx, space.ActorID)
	body := listBody{Extensions: []PublicExtension{}, IsAdmin: admin, CanManage: own}
	for _, ext := range reg.All() {
		available := reg.Available(ctx, ext.ID, space.OwnerID)
		enabled := reg.Enabled(ctx, ext.ID, space.OwnerID)
		item := PublicExtension{
			ID: ext.ID, Scope: ext.Scope, Available: available, Enabled: enabled,
			Active: available && enabled, KeyAccess: ext.KeyAccess != nil,
			CanSwitch: canSwitch(ext, space), Fixed: ext.Fixed,
			TeamPermissions: append([]string{}, ext.TeamPermissions...),
		}
		switch {
		case admin:
			item.Availability = reg.Availability(ctx, ext.ID)
		case own:
			if !available {
				continue
			}
		default:
			if (!item.Active && !item.CanSwitch) || (len(ext.TeamPermissions) > 0 && !space.Can(ext.TeamPermissions[0])) {
				continue
			}
		}
		if item.Active && ext.Status != nil {
			if status, err := ext.Status(ctx, space.OwnerID); err == nil {
				item.Status = status
			} else if rt.Log != nil {
				rt.Log.Warn("extensions: status failed", "extension", ext.ID, "error", err)
			}
		}
		body.Extensions = append(body.Extensions, item)
	}
	return body
}

// canSwitch reports whether the caller may flip the extension's switch here.
func canSwitch(ext *Extension, space Space) bool {
	if ext.NoSwitch {
		return false
	}
	return space.Own() || (ext.SwitchRight != "" && space.Can(ext.SwitchRight))
}

func (rt *Routes) list(w http.ResponseWriter, r *http.Request) {
	space, err := rt.space(r)
	if err != nil {
		rt.fail(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, rt.List(r.Context(), space))
}

func (rt *Routes) setEnabled(w http.ResponseWriter, r *http.Request) {
	space, err := rt.space(r)
	if err != nil {
		rt.fail(w, r, err)
		return
	}
	if ext := rt.Registry.Get(r.PathValue("id")); ext != nil && !canSwitch(ext, space) {
		rt.fail(w, r, httpserver.New(http.StatusForbidden, "PERMISSION_DENIED",
			"Only the owner of this space can turn this extension on or off."))
		return
	}
	var in struct {
		Enabled *bool `json:"enabled"`
	}
	if err := httpserver.ReadJSONManagement(w, r, &in, 4<<10); err != nil {
		return
	}
	if in.Enabled == nil {
		rt.fail(w, r, httpserver.New(http.StatusBadRequest, "VALIDATION_ERROR", "enabled: Required"))
		return
	}
	if err := rt.Registry.SetEnabled(r.Context(), r.PathValue("id"), space.OwnerID, *in.Enabled); err != nil {
		rt.fail(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, rt.List(r.Context(), space))
}

func (rt *Routes) setAvailability(w http.ResponseWriter, r *http.Request) {
	space, err := rt.space(r)
	if err != nil {
		rt.fail(w, r, err)
		return
	}
	var in struct {
		Availability Availability `json:"availability"`
	}
	if err := httpserver.ReadJSONManagement(w, r, &in, 4<<10); err != nil {
		return
	}
	if err := rt.Registry.SetAvailability(r.Context(), r.PathValue("id"), in.Availability); err != nil {
		rt.fail(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, rt.List(r.Context(), space))
}
