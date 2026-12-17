package catalog

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"
)

func TestReadsUsePublishedMetadataWhileRefreshWaitsForUpstream(t *testing.T) {
	env := newTestEnv(t)
	m := env.svc.Metadata
	old := newMetadataState()
	old.FetchedAt["modelsDev"] = "old-snapshot"
	m.resetForTests(old)
	entered, release := make(chan struct{}), make(chan struct{})
	var once sync.Once
	unblock := func() { once.Do(func() { close(release) }) }
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/modelsDev" {
			close(entered)
			<-release
			fmt.Fprint(w, "{}")
			return
		}
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer server.Close()
	m.modelsDev = modelsDevSource{baseURL: server.URL + "/modelsDev", client: server.Client()}
	m.openRouter = openRouterPublicSource{baseURL: server.URL + "/models", client: server.Client()}
	m.openRouterZDR = openRouterZDRSource{baseURL: server.URL + "/zdr", client: server.Client()}
	m.benchmarks = benchmarkSource{baseURL: server.URL + "/bench", client: server.Client()}
	done := make(chan error, 1)
	go func() { _, err := m.RefreshSources(context.Background()); done <- err }()
	defer func() {
		unblock()
		if err := <-done; err != nil {
			t.Error(err)
		}
	}()
	select {
	case <-entered:
	case <-time.After(5 * time.Second):
		t.Fatal("upstream request not started")
	}
	read := make(chan MetadataStatus, 1)
	go func() { status, _ := m.Status(); read <- status }()
	select {
	case status := <-read:
		if status.FetchedAt["modelsDev"] != "old-snapshot" {
			t.Fatal("reader saw a partially refreshed snapshot")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("reading published metadata waited for an external server")
	}
}
