package app

// The extensions: every optional feature is declared by its own package and
// registered here, and this file is the only place that connects each one to
// its on/off state. The rest of the app walks the registry.

import (
	"context"
	"net/http"

	"github.com/NeoLabs-Systems/neorouter/internal/benchmarks"
	"github.com/NeoLabs-Systems/neorouter/internal/extensions"
	"github.com/NeoLabs-Systems/neorouter/internal/mail"
	"github.com/NeoLabs-Systems/neorouter/internal/media"
	"github.com/NeoLabs-Systems/neorouter/internal/pdavoice"
	"github.com/NeoLabs-Systems/neorouter/internal/privacyfilter"
	"github.com/NeoLabs-Systems/neorouter/internal/processing"
	"github.com/NeoLabs-Systems/neorouter/internal/sandbox"
	"github.com/NeoLabs-Systems/neorouter/internal/teams"
)

// wireExtensions builds the registry. The domains it names must already be on d.
func (d *deps) wireExtensions(store extensions.Store, isAdmin func(context.Context, string) bool, filter *privacyfilter.Model) {
	registry := extensions.New(store, isAdmin)
	registry.Register(d.Mail.Extension(), d.Sandbox.Extension(), d.PDAVoice.Extension(), filter.Extension())
	registry.Register(d.Processing.Extensions()...)
	registry.Register(d.Media.WeatherExtension(), d.Benchmarks.Extension())
	d.Extensions = registry
	d.Keys.Extensions = registry

	active := func(id string) func(context.Context, string) bool {
		return func(ctx context.Context, ownerID string) bool { return registry.Active(ctx, id, ownerID) }
	}
	d.Mail.Active = active(mail.ExtensionID)
	d.Sandbox.Active = active(sandbox.ExtensionID)
	d.PDAVoice.Active = active(pdavoice.ExtensionID)
	d.Media.WeatherActive = active(media.WeatherID)
	filter.Allowed = active(privacyfilter.ExtensionID)
	filter.On = func(ctx context.Context) bool {
		return registry.Availability(ctx, privacyfilter.ExtensionID) != extensions.Off
	}
	d.Processing.CompressionAvailable = func(ctx context.Context, userID string) bool {
		return registry.Available(ctx, processing.CompressionID, userID)
	}
	d.Benchmarks.Guard = func(next http.Handler) http.Handler {
		return registry.Guard(benchmarks.ExtensionID, func(r *http.Request) string {
			ownerID, _ := spaceOwner(r.Context())
			return ownerID
		}, next)
	}
	// A connection an extension manages is shared only while that one is on.
	d.Catalog.SharedAccounts = registry.SharedAccountsJSON
	d.Catalog.ManagedAccounts = registry.ManagedAccountsJSON
}

// extensionRoutes serves the Extensions page for the request's space.
func (d *deps) extensionRoutes() *extensions.Routes {
	return &extensions.Routes{
		Registry: d.Extensions,
		Log:      d.log,
		Space: func(r *http.Request) (extensions.Space, bool) {
			space, ok := teams.SpaceFromContext(r.Context())
			if !ok || space == nil {
				return extensions.Space{}, false
			}
			return extensions.Space{OwnerID: space.OwnerID, ActorID: space.ActorID, Can: space.Can}, true
		},
	}
}
