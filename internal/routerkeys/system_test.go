package routerkeys

import (
	"errors"
	"testing"

	"github.com/NeoLabs-Systems/neorouter/internal/httpserver"
)

func TestSystemKeyIsMadeOnceAndCannotBeRemoved(t *testing.T) {
	keys := newKeys(t)
	name := "NeoRouter assistant"
	in := Input{Name: Field[string]{Set: true, Value: &name}}
	first, err := keys.System("u", SystemAssistant, in)
	if err != nil {
		t.Fatal(err)
	}
	again, err := keys.System("u", SystemAssistant, in)
	if err != nil || again.ID != first.ID {
		t.Fatalf("second call = %v, %v; want the same key", again, err)
	}
	space := Space{OwnerID: "u", ActorID: "u"}
	var apiErr *httpserver.HttpError
	if _, err := keys.Revoke(space, first.ID); !errors.As(err, &apiErr) || apiErr.Code != "SYSTEM_KEY" {
		t.Fatalf("revoke = %v, want SYSTEM_KEY", err)
	}
	if err := keys.Remove(space, first.ID); !errors.As(err, &apiErr) || apiErr.Code != "SYSTEM_KEY" {
		t.Fatalf("remove = %v, want SYSTEM_KEY", err)
	}
	when := "2099-01-01T00:00:00.000Z"
	if _, err := keys.Update(space, first.ID, Input{ExpiresAt: Field[string]{Set: true, Value: &when}}); !errors.As(err, &apiErr) || apiErr.Code != "SYSTEM_KEY" {
		t.Fatalf("expiry = %v, want SYSTEM_KEY", err)
	}
	renamed := "Assistant"
	got, err := keys.Update(space, first.ID, Input{Name: Field[string]{Set: true, Value: &renamed}})
	if err != nil || got.Name != renamed || got.System == nil || *got.System != SystemAssistant {
		t.Fatalf("update = %+v, %v", got, err)
	}
}
