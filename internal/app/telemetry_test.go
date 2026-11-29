package app

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	neoanalytics "github.com/NeoLabs-Systems/neolabs-go/telemetry"
	"github.com/NeoLabs-Systems/neolabs-go/telemetry/manifest"
	"github.com/NeoLabs-Systems/neorouter/internal/providers"
)

// TestMain keeps the test servers from reporting to NeoAnalytics: apps opened with
// the process environment see ANALYTICS_ENABLED=false.
func TestMain(m *testing.M) {
	_ = os.Setenv("ANALYTICS_ENABLED", "false")
	os.Exit(m.Run())
}

// TestTelemetryRoutes: the browser script is served only while reporting is on,
// and the status route is an admin route that shows and resets the
// installation id.
func TestTelemetryRoutes(t *testing.T) {
	if got := get(t, openApp(t), neoanalytics.ScriptPath, nil).Code; got != http.StatusNotFound {
		t.Fatalf("script while disabled = %d, want 404", got)
	}

	sink := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.Copy(io.Discard, r.Body)
		w.WriteHeader(http.StatusAccepted)
	}))
	t.Cleanup(sink.Close)
	env := map[string]string{"NEOANALYTICS_ENDPOINT": sink.URL}
	cfg := testConfig(t)
	a, err := Open(context.Background(), Options{StaticConfig: &cfg, Version: "9.9.9", Getenv: func(k string) string { return env[k] }})
	if err != nil {
		t.Fatalf("app.Open: %v", err)
	}
	t.Cleanup(func() { _ = a.Close() })

	if got := get(t, a, neoanalytics.ScriptPath, nil).Code; got != http.StatusOK {
		t.Fatalf("script while enabled = %d", got)
	}
	if got := get(t, a, TelemetryStatusPath, nil).Code; got != http.StatusUnauthorized {
		t.Fatalf("status without session = %d, want 401", got)
	}

	reg := postJSON(t, a, "/api/v1/auth/register",
		`{"username":"telemetry","email":"telemetry@example.com","password":"correct horse battery staple"}`, "")
	if reg.Code != http.StatusCreated {
		t.Fatalf("register = %d %s", reg.Code, reg.Body)
	}
	var session struct {
		Session struct {
			Token string `json:"token"`
		} `json:"session"`
	}
	if err := json.Unmarshal(reg.Body.Bytes(), &session); err != nil {
		t.Fatalf("decode register: %v", err)
	}
	token := session.Session.Token
	auth := map[string]string{"Authorization": "Bearer " + token}

	var status neoanalytics.Status
	rec := get(t, a, TelemetryStatusPath, auth)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d %s", rec.Code, rec.Body)
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &status); err != nil {
		t.Fatalf("decode status: %v", err)
	}
	if !status.Enabled || status.App != "neorouter" || !neoanalytics.ValidInstallID(status.InstallID) {
		t.Fatalf("status = %+v", status)
	}
	before := status.InstallID

	reset := postJSON(t, a, TelemetryStatusPath, ``, token)
	if reset.Code != http.StatusOK {
		t.Fatalf("reset = %d %s", reset.Code, reset.Body)
	}
	if err := json.Unmarshal(reset.Body.Bytes(), &status); err != nil {
		t.Fatalf("decode reset: %v", err)
	}
	if !neoanalytics.ValidInstallID(status.InstallID) || status.InstallID == before {
		t.Fatalf("reset kept the installation id: %q", status.InstallID)
	}
}

// TestProviderSlugsAreBuiltInIDs: every built-in provider reports its own id,
// which the manifest accepts as a slug; custom definitions and unknown ids
// report "custom".
func TestProviderSlugsAreBuiltInIDs(t *testing.T) {
	registry, err := providers.Load(nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	slug := providerSlugOf(registry)
	for _, def := range registry.All() {
		got := slug(def.ID)
		if !manifest.ValidSlug(got) {
			t.Fatalf("%s reports %q", def.ID, got)
		}
		switch def.Category {
		case providers.CategoryCustom:
			if got != "custom" {
				t.Fatalf("custom definition %s reports %q", def.ID, got)
			}
		case providers.CategoryPool:
			if got != "pool" {
				t.Fatalf("pool definition %s reports %q", def.ID, got)
			}
		default:
			if got != def.ID {
				t.Fatalf("%s reports %q", def.ID, got)
			}
		}
	}
	for _, id := range []string{"", "my-own-provider", "Some Name"} {
		if got := slug(id); got != "custom" {
			t.Fatalf("%q reports %q", id, got)
		}
	}
}
