package services

import "testing"

func TestRegistryInvariants(t *testing.T) {
	seen := map[string]bool{}
	for _, spec := range All {
		if spec.ID == "" || spec.Label == "" {
			t.Fatalf("empty id or label in %+v", spec)
		}
		if seen[spec.ID] {
			t.Fatalf("duplicate service id %q", spec.ID)
		}
		seen[spec.ID] = true
		got, ok := ByID(spec.ID)
		if !ok || got.ID != spec.ID {
			t.Fatalf("ByID(%q) = %+v, %v", spec.ID, got, ok)
		}
	}
	if CategoryPoolShareable("sandbox") {
		t.Fatal("sandbox category must never be pool-shareable")
	}
	if CategoryPoolShareable("pool") {
		t.Fatal("pool category must never be pool-shareable")
	}
	if !CategoryPoolShareable("free") || !CategoryPoolShareable("search") || !CategoryPoolShareable("weather") {
		t.Fatal("free/search/weather categories should remain pool-shareable")
	}
	if got := TelemetryKind("sandbox", "sandbox"); got != "sandbox" {
		t.Fatalf("TelemetryKind(sandbox) = %q", got)
	}
	if got := TelemetryKind("chat", "anthropic_messages"); got != "messages" {
		t.Fatalf("TelemetryKind(chat, anthropic_messages) = %q", got)
	}
	if got := TelemetryKind("embedding", ""); got != "embeddings" {
		t.Fatalf("TelemetryKind(embedding) = %q", got)
	}
}
