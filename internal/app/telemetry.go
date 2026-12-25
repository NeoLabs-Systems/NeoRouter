package app

// The NeoAnalytics seams: the telemetry client's pages, its admin status route, the
// hooks that feed it and the snapshots it reads.

import (
	"context"
	"net/http"

	"github.com/NeoLabs-Systems/neolabs-go/telemetry/manifest"
	"github.com/NeoLabs-Systems/neorouter/internal/extensions"
	"github.com/NeoLabs-Systems/neorouter/internal/privacyfilter"
	"github.com/NeoLabs-Systems/neorouter/internal/providers"
	"github.com/NeoLabs-Systems/neorouter/internal/telemetry"
)

// TelemetryStatusPath is the admin route that shows what telemetry sends (GET)
// and resets the installation id (POST).
const TelemetryStatusPath = "/api/v1/admin/telemetry"

// buildTelemetry creates the telemetry client. A manifest that does not parse
// leaves it disabled rather than stopping the server; the manifest tests catch
// that before a release.
func (d *deps) buildTelemetry() {
	client, err := telemetry.New(telemetry.Options{
		Version:   d.version,
		DataDir:   d.cfg().Paths.Data,
		Getenv:    d.getenv,
		Logger:    d.log,
		StartedAt: d.startedAt,
	})
	if err != nil {
		d.log.Warn("telemetry manifest", "error", err)
	}
	d.telemetry = client
	d.reporter = &telemetry.Reporter{Client: client, Provider: providerSlugOf(d.Registry)}
}

// providerSlugOf names the built-in provider behind a definition id. Custom
// connections, and anything the registry does not know, count as "custom";
// pool partners as "pool".
func providerSlugOf(registry *providers.Registry) func(definitionID string) string {
	return func(definitionID string) string {
		if registry == nil {
			return "custom"
		}
		def, ok := registry.Get(definitionID)
		if !ok {
			return "custom"
		}
		switch def.Category {
		case providers.CategoryCustom:
			return "custom"
		case providers.CategoryPool:
			return "pool"
		}
		if !manifest.ValidSlug(def.ID) {
			return "custom"
		}
		return def.ID
	}
}

// telemetryPages wraps the static handler: the telemetry script and relay, and
// the script tag on the pages this server renders itself.
func (d *deps) telemetryPages(next http.Handler) http.Handler {
	pages := &telemetry.Pages{
		Client:     d.telemetry,
		WebDir:     func() string { return d.cfg().WebDir },
		LandingDir: func() string { return d.cfg().Landing },
		Log:        func(err error) { d.log.Warn("telemetry pages", "error", err) },
	}
	return pages.Middleware(next)
}

// mountTelemetryStatus registers the admin status route on the admin mux.
func (d *deps) mountTelemetryStatus(mux *http.ServeMux) {
	status := d.telemetry.StatusHandler()
	mux.Handle("GET "+TelemetryStatusPath, status)
	mux.Handle("POST "+TelemetryStatusPath, status)
}

// startTelemetry registers the snapshots and starts reporting until ctx ends.
func (d *deps) startTelemetry(ctx context.Context) {
	telemetry.Snapshots(d.telemetry, d.db.R, func(ctx context.Context) bool {
		return d.Extensions.Availability(ctx, privacyfilter.ExtensionID) != extensions.Off
	})
	d.telemetry.Start(ctx)
}
