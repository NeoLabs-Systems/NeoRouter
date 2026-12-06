// Package telemetry connects NeoRouter to NeoAnalytics, the NeoLabs product
// statistics service. It builds the shared neolabs-go telemetry client from the
// embedded manifest (neoanalytics.yaml in the repository root) and turns what the
// gateway, routing and the database know into the events that manifest
// declares.
//
// Everything reported is a fixed word, a yes/no or a coarse range: request
// kinds, outcomes, error classes, built-in provider ids and counts as bands.
// Model names a person typed, prompts, keys, account names, email addresses and
// hostnames never become a property. ANALYTICS_ENABLED=false switches all of
// it off; a disabled client accepts every call and does nothing.
package telemetry

import (
	"log/slog"
	"strings"
	"time"

	neoanalytics "github.com/NeoLabs-Systems/neolabs-go/telemetry"
	"github.com/NeoLabs-Systems/neorouter"
)

// Key is NeoRouter's public NeoAnalytics write key. It only lets a server add
// events that the manifest declares.
const Key = "nd_pub_d85864ab362abf5749b126b2b90d7810"

// Events NeoRouter declares in neoanalytics.yaml.
const (
	EventGatewayRequests   = "gateway_requests"
	EventRequestDuration   = "request_duration"
	EventRequestAttempts   = "request_attempts"
	EventProviderAttempts  = "provider_attempts"
	EventProviderErrors    = "provider_errors"
	EventRequestProcessing = "request_processing"
	EventSetup             = "setup"
	EventFeaturesInUse     = "features_in_use"
	EventOnboarding        = "onboarding"
)

// Onboarding steps, in funnel order.
const (
	StepAdminCreated      = "admin_created"
	StepProviderConnected = "provider_connected"
	StepKeyCreated        = "key_created"
	StepFirstRequest      = "first_request"
)

// Options configure New.
type Options struct {
	// Version is the running release; its suffix sets the channel.
	Version string
	// DataDir keeps telemetry.json, the installation id.
	DataDir string
	// Getenv reads ANALYTICS_ENABLED and NEOANALYTICS_ENDPOINT; nil means the
	// process environment.
	Getenv    func(string) string
	Logger    *slog.Logger
	StartedAt time.Time
}

// New builds NeoRouter's telemetry client. A manifest error is returned (tests
// catch it); the client is still usable, and disabled, in that case.
func New(opts Options) (*neoanalytics.Client, error) {
	return neoanalytics.New(neoanalytics.Config{
		Manifest:  neorouter.Manifest,
		Version:   opts.Version,
		Channel:   Channel(opts.Version),
		Key:       Key,
		DataDir:   opts.DataDir,
		Getenv:    opts.Getenv,
		Logger:    opts.Logger,
		StartedAt: opts.StartedAt,
	})
}

// Channel is the release channel a version belongs to: beta releases carry a
// "-beta" suffix, development builds "-dev"; everything else is stable.
func Channel(version string) string {
	v := strings.ToLower(version)
	switch {
	case strings.Contains(v, "-beta"):
		return "beta"
	case strings.Contains(v, "-dev"), v == "" || v == "dev":
		return "dev"
	}
	return "stable"
}
