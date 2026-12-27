package proxies

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/NeoLabs-Systems/neorouter/internal/providers"
	utls "github.com/refraction-networking/utls"
)

func TestFetchTLSHandshakesThroughSOCKS5(t *testing.T) {
	h := newHarness(t)
	socks := startSOCKS5(t)
	h.reset()
	h.importProxies("127.0.0.1:"+strconv.Itoa(socks.port()), "socks5")
	origin := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, "through tls proxy")
	}))
	t.Cleanup(origin.Close)
	old := tlsConfigFor
	tlsConfigFor = func(host string) *utls.Config {
		return &utls.Config{ServerName: host, InsecureSkipVerify: true}
	}
	t.Cleanup(func() { tlsConfigFor = old })

	req, err := http.NewRequest(http.MethodGet, origin.URL, nil)
	if err != nil {
		t.Fatalf("build request: %v", err)
	}
	resp, err := h.svc.FetchTLS(context.Background(), req, providers.OpenCodeZenClientHello)
	if err != nil {
		t.Fatalf("fetch tls: %v", err)
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}
	_ = resp.Body.Close()
	if string(body) != "through tls proxy" {
		t.Fatalf("body = %q", body)
	}
	if socks.accepted.Load() == 0 {
		t.Fatal("the socks fixture saw no connection")
	}
}
