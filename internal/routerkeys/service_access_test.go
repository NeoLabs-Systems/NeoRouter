package routerkeys

import (
	"testing"
)

func TestServiceAccessPerServiceTiers(t *testing.T) {
	k := newKeys(t)
	userID := "u"

	sa := ServiceAccessMap{
		ServiceLLM:     {Enabled: true, AllowFree: true, AllowPlan: true, AllowPaid: true},
		ServiceSearch:  {Enabled: true, AllowFree: true, AllowPlan: false, AllowPaid: false},
		ServiceWeather: {Enabled: false},
		ServiceSandbox: {Enabled: true, AllowFree: true, AllowPlan: false, AllowPaid: false},
	}
	name := "Coding agent"
	allowFree := true
	allowPlan := true
	allowPaid := true
	pub, _, err := k.Create(userID, Input{
		Name:          Field[string]{Set: true, Value: &name},
		AllowFree:     Field[bool]{Set: true, Value: &allowFree},
		AllowPlan:     Field[bool]{Set: true, Value: &allowPlan},
		AllowPaid:     Field[bool]{Set: true, Value: &allowPaid},
		ServiceAccess: Field[ServiceAccessMap]{Set: true, Value: &sa},
	}, userID, nil)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if !pub.AllowSandboxes {
		t.Fatalf("expected AllowSandboxes synced to true from serviceAccess")
	}
	if pub.ServiceAccess == nil || !pub.ServiceAccess[ServiceSandbox].AllowFree || pub.ServiceAccess[ServiceSandbox].AllowPaid {
		t.Fatalf("unexpected public ServiceAccess: %+v", pub.ServiceAccess)
	}

	row, err := k.Row(userID, pub.ID)
	if err != nil {
		t.Fatalf("Row: %v", err)
	}
	if !row.AllowSandboxes() {
		t.Fatalf("row.AllowSandboxes() = false, want true")
	}
	if got := row.TiersForCapability("chat"); !got.Enabled || !got.AllowPaid {
		t.Fatalf("chat tiers = %+v, want paid enabled", got)
	}
	if got := row.TiersForCapability("search"); !got.Enabled || !got.AllowFree || got.AllowPaid {
		t.Fatalf("search tiers = %+v, want free-only", got)
	}
	if got := row.TiersForCapability("weather"); got.Enabled {
		t.Fatalf("weather tiers = %+v, want disabled", got)
	}
	if got := row.TiersForCapability("sandbox"); !got.Enabled || !got.AllowFree || got.AllowPaid {
		t.Fatalf("sandbox tiers = %+v, want free-only", got)
	}

	// Pool partner keys must never get sandbox access even if stored.
	peer := "peer-link-1"
	row.PeerLinkID = &peer
	if row.AllowSandboxes() {
		t.Fatalf("pool partner key must never allow sandboxes")
	}
	if got := row.TiersForCapability("sandbox"); got.Enabled {
		t.Fatalf("pool partner key sandbox tiers = %+v, want disabled", got)
	}
}
