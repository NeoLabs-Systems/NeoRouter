package gateway

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/NeoLabs-Systems/neorouter/internal/routerkeys"
	"github.com/NeoLabs-Systems/neorouter/internal/routing"
)

// addPeerModel adds a pool partner's shared model to the fixture.
func addPeerModel(t *testing.T, f *fixture, slug, modelID string) *routing.Entry {
	t.Helper()
	f.mockProvider(slug, "free_tier", modelID)
	f.catalog.mu.Lock()
	defer f.catalog.mu.Unlock()
	for _, entry := range f.catalog.entries {
		if entry.ProviderSlug == slug && entry.ModelID == modelID {
			entry.DefinitionID = "neorouter_peer"
			entry.IsFree = true
			return entry
		}
	}
	t.Fatalf("peer model %s/%s not found", slug, modelID)
	return nil
}

func chatWithModel(f *fixture, secret, model string) *httptest.ResponseRecorder {
	return f.chat(secret, newObjOf("model", model, "messages", []any{newObjOf("role", "user", "content", "hi")}))
}

func poolKindsKey(t *testing.T, f *fixture, free, plan, paid bool) string {
	t.Helper()
	pool := routerkeys.PoolAlso
	return kindsKey(t, f, free, plan, paid, func(input *routerkeys.Input) {
		input.PoolAccess = routerkeys.Field[string]{Set: true, Value: &pool}
	})
}

func TestPoolAutoVariantsListedWhenPoolModelsInReach(t *testing.T) {
	f := newFixture(t, nil)
	f.mockProvider("free", "free_tier", "ok-free")
	addPeerModel(t, f, "peer", "shared-1")
	ids := modelIDs(t, f, poolKindsKey(t, f, true, true, true))
	list := map[string]bool{}
	for _, id := range ids {
		list[id] = true
	}
	for _, id := range []string{"auto", "auto-free", "auto-free:fast", "auto-pool", "auto-pool:fast", "auto-free-pool", "auto-free-pool:fast"} {
		if !list[id] {
			t.Errorf("missing %q in %v", id, ids)
		}
	}

	own := routerkeys.PoolOwn
	ownIDs := modelIDs(t, f, kindsKey(t, f, true, true, true, func(input *routerkeys.Input) {
		input.PoolAccess = routerkeys.Field[string]{Set: true, Value: &own}
	}))
	for _, id := range ownIDs {
		if id == "auto-pool" || id == "auto-free-pool" || strings.HasPrefix(id, "auto-pool:") || strings.HasPrefix(id, "auto-free-pool:") {
			t.Errorf("own-only key listed %q", id)
		}
	}

	freeOffIDs := modelIDs(t, f, poolKindsKey(t, f, false, true, true))
	for _, id := range freeOffIDs {
		if id == "auto-pool" || id == "auto-free-pool" || strings.HasPrefix(id, "auto-pool:") || strings.HasPrefix(id, "auto-free-pool:") {
			t.Errorf("key without free models listed %q", id)
		}
	}
}

func TestPoolAutoVariantsRouteToPooledModels(t *testing.T) {
	f := newFixture(t, nil)
	f.mockProvider("free", "free_tier", "ok-free")
	addPeerModel(t, f, "peer", "shared-1")
	secret := poolKindsKey(t, f, true, true, true)

	pooled := chatWithModel(f, secret, "auto-pool")
	if pooled.Code != http.StatusOK {
		t.Fatalf("auto-pool status = %d: %s", pooled.Code, pooled.Body.String())
	}
	if model := pooled.Header().Get("X-NeoRouter-Model"); model != "peer/shared-1" {
		t.Errorf("auto-pool answered from %q", model)
	}

	free := chatWithModel(f, secret, "auto-free")
	if free.Code != http.StatusOK {
		t.Fatalf("auto-free status = %d: %s", free.Code, free.Body.String())
	}
	if model := free.Header().Get("X-NeoRouter-Model"); model != "free/ok-free" {
		t.Errorf("auto-free answered from %q", model)
	}

	both := chatWithModel(f, secret, "auto-free-pool")
	if both.Code != http.StatusOK {
		t.Fatalf("auto-free-pool status = %d: %s", both.Code, both.Body.String())
	}
	if model := both.Header().Get("X-NeoRouter-Model"); model != "free/ok-free" && model != "peer/shared-1" {
		t.Errorf("auto-free-pool answered from %q", model)
	}
}

func TestAutoFreePoolRoutesToPooledWhenNoOwnFree(t *testing.T) {
	f := newFixture(t, nil)
	addPeerModel(t, f, "peer", "shared-1")
	secret := poolKindsKey(t, f, true, true, true)

	both := chatWithModel(f, secret, "auto-free-pool")
	if both.Code != http.StatusOK {
		t.Fatalf("auto-free-pool status = %d: %s", both.Code, both.Body.String())
	}
	if model := both.Header().Get("X-NeoRouter-Model"); model != "peer/shared-1" {
		t.Errorf("auto-free-pool answered from %q", model)
	}

	free := chatWithModel(f, secret, "auto-free")
	if free.Code == http.StatusOK {
		t.Errorf("auto-free used a pooled model: %s", free.Body.String())
	}
}

func TestPoolAutoVariantsRespectOwnOnlyKey(t *testing.T) {
	f := newFixture(t, nil)
	f.mockProvider("free", "free_tier", "ok-free")
	addPeerModel(t, f, "peer", "shared-1")
	own := routerkeys.PoolOwn
	secret := kindsKey(t, f, true, true, true, func(input *routerkeys.Input) {
		input.PoolAccess = routerkeys.Field[string]{Set: true, Value: &own}
	})

	both := chatWithModel(f, secret, "auto-free-pool")
	if both.Code != http.StatusOK {
		t.Fatalf("auto-free-pool status = %d: %s", both.Code, both.Body.String())
	}
	if model := both.Header().Get("X-NeoRouter-Model"); model != "free/ok-free" {
		t.Errorf("own-only auto-free-pool answered from %q", model)
	}

	pooled := chatWithModel(f, secret, "auto-pool")
	if pooled.Code == http.StatusOK {
		t.Errorf("own-only auto-pool answered: %s", pooled.Body.String())
	}
}
