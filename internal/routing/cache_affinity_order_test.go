package routing

import (
	"testing"
	"time"

	"github.com/NeoLabs-Systems/neorouter/internal/config"
)

func TestAffinityEvictionKeepsOneNodePerConversation(t *testing.T) {
	now := time.Unix(10, 0)
	svc := New(Options{Cfg: func() config.Config {
		return config.Config{
			Routing: config.Routing{CacheAffinityTTL: time.Minute, CacheAffinitySessions: 2},
		}
	}})
	svc.RememberAffinity("key", "active", &Entry{Ref: 1}, now)
	svc.RememberAffinity("key", "old", &Entry{Ref: 2}, now.Add(time.Second))
	for range 1000 {
		svc.RememberAffinity("key", "active", &Entry{Ref: 3}, now.Add(2*time.Second))
	}
	svc.RememberAffinity("key", "new", &Entry{Ref: 4}, now.Add(3*time.Second))
	if got := svc.affinity.order.Len(); got != 2 {
		t.Fatalf("eviction order contains %d nodes, want 2", got)
	}
	if got := svc.AffinityRef("key", "active", now.Add(3*time.Second)); got == nil || *got != 3 {
		t.Fatalf("latest active conversation was dropped: %v", got)
	}
	if got := svc.AffinityRef("key", "old", now.Add(3*time.Second)); got != nil {
		t.Fatal("oldest conversation was retained")
	}
	if got := svc.AffinityRef("key", "active", now.Add(2*time.Minute)); got != nil {
		t.Fatal("expired affinity was returned")
	}
	if got := svc.affinity.order.Len(); got != 1 {
		t.Fatalf("expired node retained: %d nodes", got)
	}
}
