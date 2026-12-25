package routerkeys

import "testing"

func TestSandboxAccessDefaultOffAndPoolBlocked(t *testing.T) {
	var row Row
	if row.AllowSandboxes() {
		t.Fatal("default key without sandbox_access_json must not allow sandboxes")
	}

	raw := `{"enabled":true}`
	row.SandboxAccessJSON = &raw
	if !row.AllowSandboxes() {
		t.Fatal("enabled sandbox_access_json should allow sandboxes")
	}

	peer := "peer-link-1"
	row.PeerLinkID = &peer
	if row.AllowSandboxes() {
		t.Fatal("pool partner key must never allow sandboxes, even if sandbox_access_json is set")
	}

	disabled := `{"enabled":false}`
	row.PeerLinkID = nil
	row.SandboxAccessJSON = &disabled
	if row.AllowSandboxes() {
		t.Fatal("disabled sandbox_access_json must not allow sandboxes")
	}
}
