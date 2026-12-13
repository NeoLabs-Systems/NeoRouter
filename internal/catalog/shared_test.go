package catalog

import (
	"context"
	"testing"
)

// A connection shared with another space lists
// its models there read-only, and only while the hook shares it.
func TestSharedConnectionsJoinAnotherSpaceReadOnly(t *testing.T) {
	ctx := context.Background()
	env := newTestEnv(t)
	env.seedUser(t, "user-2")
	env.seedAccount(t, "acc-1", "groq", "office-ollama", "free_tier")
	env.models.models["acc-1"] = []ListedModel{{ID: "llama-3.1-8b-instant", Kind: "chat"}}
	env.syncAccount(t, "acc-1")

	sharing := true
	env.svc.SharedAccounts = func(_ context.Context, ownerID string) string {
		if sharing && ownerID == "user-2" {
			return `["acc-1"]`
		}
		return "[]"
	}
	entries, err := env.svc.ListForUser(ctx, "user-2", "chat", false)
	if err != nil || len(entries) != 1 || !entries[0].Shared {
		t.Fatalf("shared entries = %+v, %v", entries, err)
	}
	own, _ := env.svc.ListForUser(ctx, "user-1", "chat", false)
	if len(own) != 1 || own[0].Shared {
		t.Fatalf("owner's entries = %+v", own)
	}
	if got, err := env.svc.GetModel(ctx, "user-2", entries[0].Ref); err != nil || !got.Shared {
		t.Fatalf("get shared model = %+v, %v", got, err)
	}
	if _, err := env.svc.UpdateModel(ctx, "user-2", entries[0].Ref, ModelUpdate{}); err == nil {
		t.Fatal("a shared model was changed from another space")
	}
	summary, _ := env.svc.CapabilitySummary(ctx, "user-2")
	if len(summary) != 1 || summary[0].Total != 1 {
		t.Fatalf("summary = %+v", summary)
	}

	sharing = false
	if entries, _ := env.svc.ListForUser(ctx, "user-2", "chat", false); len(entries) != 0 {
		t.Fatalf("entries after sharing stopped = %+v", entries)
	}
}
