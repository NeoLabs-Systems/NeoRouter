package extensions

// The hooks an extension plugs into the app with. All are optional; the app
// walks the registry instead of naming extensions.

import (
	"context"
	"net/http"
)

// Switch keeps a person's on/off with the extension's own settings, for a
// feature that already stores it there.
type Switch struct {
	On  func(ctx context.Context, ownerID string) bool
	Set func(ctx context.Context, ownerID string, on bool) error
}

// Export is the extension's block in the account export.
type Export struct {
	Key  string
	Read func(ctx context.Context, userID string) (any, error)
}

// MountKeyRoutes registers the router-key endpoints (/v1/…).
func (r *Registry) MountKeyRoutes(mux *http.ServeMux) {
	for _, ext := range r.All() {
		if ext.KeyRoutes != nil {
			ext.KeyRoutes(mux)
		}
	}
}

// MountRoutes registers the app's endpoints (/api/v1/…), behind the session.
func (r *Registry) MountRoutes(mux *http.ServeMux) {
	for _, ext := range r.All() {
		if ext.Routes != nil {
			ext.Routes(mux)
		}
	}
}

// MountAdminRoutes registers the admin endpoints (/api/v1/admin/…).
func (r *Registry) MountAdminRoutes(mux *http.ServeMux) {
	for _, ext := range r.All() {
		if ext.AdminRoutes != nil {
			ext.AdminRoutes(mux)
		}
	}
}

// Start runs every extension's start-up step.
func (r *Registry) Start(ctx context.Context) {
	for _, ext := range r.All() {
		if ext.Start != nil {
			ext.Start(ctx)
		}
	}
}

// Stop releases what the extensions hold.
func (r *Registry) Stop() {
	for _, ext := range r.All() {
		if ext.Stop != nil {
			ext.Stop()
		}
	}
}

// AccountDeleting lets every extension let go of an account before it is gone.
func (r *Registry) AccountDeleting(ctx context.Context, userID string) {
	for _, ext := range r.All() {
		if ext.AccountDeleting != nil {
			ext.AccountDeleting(ctx, userID)
		}
	}
}

// Exports are the account export blocks the extensions add.
func (r *Registry) Exports() []Export {
	var out []Export
	for _, ext := range r.All() {
		if ext.Export != nil {
			out = append(out, *ext.Export)
		}
	}
	return out
}

// APIDocs are the API reference chapters of the extensions this server offers.
func (r *Registry) APIDocs(ctx context.Context) []string {
	var out []string
	for _, ext := range r.All() {
		if ext.APIDocs != "" && r.Availability(ctx, ext.ID) != Off {
			out = append(out, ext.APIDocs)
		}
	}
	return out
}
