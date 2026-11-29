// Package neorouter holds the files of the repository root that the server
// embeds: the telemetry manifest.
package neorouter

import _ "embed"

// Manifest is neoanalytics.yaml, the complete list of what NeoRouter may report to
// NeoAnalytics. internal/telemetry hands it to the telemetry client.
//
//go:embed neoanalytics.yaml
var Manifest []byte
