// Package services holds NeoRouter's canonical list of services and model
// capabilities. Every domain that needs the list of capabilities, provider
// categories, OAuth scopes, telemetry kinds or pool-sharing rules reads it
// here instead of keeping its own hand-maintained copy.
package services

// RouteSet names which gateway router handles a service's HTTP endpoints.
type RouteSet string

const (
	RoutesChat    RouteSet = "chat"
	RoutesMedia   RouteSet = "media"
	RoutesMail    RouteSet = "mail"
	RoutesSandbox RouteSet = "sandbox"
	RoutesNone    RouteSet = "none"
)

// Spec describes one NeoRouter service or routable capability.
type Spec struct {
	// ID is the canonical identifier used in URLs, logs, scopes and the UI.
	ID string
	// Label is the English display name used in API info and docs.
	Label string
	// AdapterMethod is the providers.Capability method name serving this kind,
	// empty when any model of the kind or a dedicated domain serves it.
	AdapterMethod string
	// Category is the dedicated provider category for standalone services
	// (search, weather, sandbox); empty for general model capabilities.
	Category string
	// RouteSet names the router that mounts the service's HTTP routes.
	RouteSet RouteSet
	// TelemetryKind is the normalized label reported by telemetry events.
	TelemetryKind string
	// CatalogRoutable is true when entries live in the models catalog and are
	// listed by GET /api/v1/info capabilities.
	CatalogRoutable bool
	// OAuthScope is true when apps may request this capability in OAuth scopes.
	OAuthScope bool
	// PoolShareable is true when provider accounts of this category may be
	// shared with pool partners.
	PoolShareable bool
	// OptInKeyAccess is true when router keys do not get access by default and
	// must be granted it explicitly by the owner.
	OptInKeyAccess bool
}

// All lists every NeoRouter service and routable capability in canonical order.
var All = []Spec{
	{
		ID: "chat", Label: "Chat", AdapterMethod: "chat", RouteSet: RoutesChat,
		TelemetryKind: "chat", CatalogRoutable: true, OAuthScope: true, PoolShareable: true,
	},
	{
		ID: "embedding", Label: "Embeddings", AdapterMethod: "embed", RouteSet: RoutesMedia,
		TelemetryKind: "embeddings", CatalogRoutable: true, OAuthScope: true, PoolShareable: true,
	},
	{
		ID: "image", Label: "Images", AdapterMethod: "generateImage", RouteSet: RoutesMedia,
		TelemetryKind: "images", CatalogRoutable: true, OAuthScope: true, PoolShareable: true,
	},
	{
		ID: "speech", Label: "Speech", AdapterMethod: "speech", RouteSet: RoutesMedia,
		TelemetryKind: "speech", CatalogRoutable: true, OAuthScope: true, PoolShareable: true,
	},
	{
		ID: "transcription", Label: "Transcription", AdapterMethod: "transcribe", RouteSet: RoutesMedia,
		TelemetryKind: "transcription", CatalogRoutable: true, OAuthScope: true, PoolShareable: true,
	},
	{
		ID: "moderation", Label: "System One", AdapterMethod: "", RouteSet: RoutesMedia,
		TelemetryKind: "moderation", CatalogRoutable: true, OAuthScope: true, PoolShareable: true,
	},
	{
		ID: "video", Label: "Video", AdapterMethod: "createVideo", RouteSet: RoutesMedia,
		TelemetryKind: "video", CatalogRoutable: true, OAuthScope: true, PoolShareable: true,
	},
	{
		ID: "search", Label: "Web search", AdapterMethod: "search", Category: "search", RouteSet: RoutesMedia,
		TelemetryKind: "search", CatalogRoutable: true, OAuthScope: true, PoolShareable: true,
	},
	{
		ID: "weather", Label: "Weather", AdapterMethod: "weather", Category: "weather", RouteSet: RoutesMedia,
		TelemetryKind: "weather", CatalogRoutable: true, OAuthScope: true, PoolShareable: true,
	},
	{
		ID: "live", Label: "Live voice", AdapterMethod: "", RouteSet: RoutesNone,
		TelemetryKind: "live", CatalogRoutable: true, OAuthScope: true, PoolShareable: true,
	},
	{
		ID: "sandbox", Label: "Sandboxes", AdapterMethod: "sandbox", Category: "sandbox", RouteSet: RoutesSandbox,
		TelemetryKind: "sandbox", CatalogRoutable: false, OAuthScope: true, PoolShareable: false, OptInKeyAccess: true,
	},
	{
		ID: "mail", Label: "Email", AdapterMethod: "", RouteSet: RoutesMail,
		TelemetryKind: "mail", CatalogRoutable: false, OAuthScope: false, PoolShareable: false, OptInKeyAccess: true,
	},
}

var byID = func() map[string]Spec {
	m := make(map[string]Spec, len(All))
	for _, s := range All {
		m[s.ID] = s
	}
	return m
}()

var byCategory = func() map[string]Spec {
	m := make(map[string]Spec)
	for _, s := range All {
		if s.Category != "" {
			m[s.Category] = s
		}
	}
	return m
}()

// ByID returns the service specification for id.
func ByID(id string) (Spec, bool) {
	s, ok := byID[id]
	return s, ok
}

// CatalogCapabilities returns the catalog-backed capabilities in API display order.
func CatalogCapabilities() []Spec {
	out := make([]Spec, 0, len(All))
	for _, s := range All {
		if s.CatalogRoutable {
			out = append(out, s)
		}
	}
	return out
}

// OAuthScopes returns every capability id accepted in OAuth authorization scopes.
func OAuthScopes() []string {
	out := make([]string, 0, len(All))
	for _, s := range All {
		if s.OAuthScope {
			out = append(out, s.ID)
		}
	}
	return out
}

// CategoryPoolShareable reports whether provider accounts of a given category
// may be shared with pool partners.
func CategoryPoolShareable(category string) bool {
	if category == "pool" {
		return false
	}
	if spec, ok := byCategory[category]; ok {
		return spec.PoolShareable
	}
	return true
}

// TelemetryKind returns the normalized telemetry label for a capability and
// request format.
func TelemetryKind(capability, format string) string {
	if capability == "" || capability == "chat" {
		switch format {
		case "anthropic_messages":
			return "messages"
		case "openai_responses":
			return "responses"
		}
		return "chat"
	}
	if spec, ok := byID[capability]; ok && spec.TelemetryKind != "" {
		return spec.TelemetryKind
	}
	return "other"
}
