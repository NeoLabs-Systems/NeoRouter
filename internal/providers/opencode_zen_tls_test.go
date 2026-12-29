package providers

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/netip"
	"reflect"
	"strings"
	"testing"

	utls "github.com/refraction-networking/utls"
)

func TestOpenCodeZenClientHelloMatchesBun(t *testing.T) {
	spec := OpenCodeZenClientHello("opencode.ai")
	if spec.TLSVersMin != utls.VersionTLS12 || spec.TLSVersMax != utls.VersionTLS13 {
		t.Fatalf("TLS versions = %x..%x", spec.TLSVersMin, spec.TLSVersMax)
	}
	wantCiphers := []uint16{
		0x1301, 0x1302, 0x1303, 0xc02b, 0xc02f, 0xc02c, 0xc030,
		0xcca9, 0xcca8, 0xc009, 0xc013, 0xc00a, 0xc014,
		0x009c, 0x009d, 0x002f, 0x0035,
	}
	if !reflect.DeepEqual(spec.CipherSuites, wantCiphers) {
		t.Fatalf("cipher suites = %x, want %x", spec.CipherSuites, wantCiphers)
	}
	if !reflect.DeepEqual(spec.CompressionMethods, []uint8{0}) {
		t.Fatalf("compression methods = %x", spec.CompressionMethods)
	}
	if len(spec.Extensions) != 13 {
		t.Fatalf("extensions = %d, want 13", len(spec.Extensions))
	}
	sni, ok := spec.Extensions[0].(*utls.SNIExtension)
	if !ok || sni.ServerName != "opencode.ai" {
		t.Fatalf("first extension = %#v, want SNI for opencode.ai", spec.Extensions[0])
	}
	curves, ok := spec.Extensions[3].(*utls.SupportedCurvesExtension)
	if !ok || !reflect.DeepEqual(curves.Curves, []utls.CurveID{
		utls.X25519MLKEM768, utls.X25519, utls.CurveP256, utls.CurveP384,
	}) {
		t.Fatalf("curves = %#v", spec.Extensions[3])
	}
	alpn, ok := spec.Extensions[6].(*utls.ALPNExtension)
	if !ok || !reflect.DeepEqual(alpn.AlpnProtocols, []string{"http/1.1"}) {
		t.Fatalf("ALPN = %#v", spec.Extensions[6])
	}
	shares, ok := spec.Extensions[10].(*utls.KeyShareExtension)
	if !ok || len(shares.KeyShares) != 2 || shares.KeyShares[0].Group != utls.X25519MLKEM768 || shares.KeyShares[1].Group != utls.X25519 {
		t.Fatalf("key shares = %#v", spec.Extensions[10])
	}
	versions, ok := spec.Extensions[12].(*utls.SupportedVersionsExtension)
	if !ok || !reflect.DeepEqual(versions.Versions, []uint16{utls.VersionTLS13, utls.VersionTLS12}) {
		t.Fatalf("supported versions = %#v", spec.Extensions[12])
	}
}

func TestTLSClientHelloRefusesReboundPrivateDestination(t *testing.T) {
	calls := 0
	client := NewClient(Options{
		Resolve: func(context.Context, string) ([]netip.Addr, error) {
			calls++
			if calls == 1 {
				return []netip.Addr{netip.MustParseAddr("93.184.216.34")}, nil
			}
			return []netip.Addr{netip.MustParseAddr("127.0.0.1")}, nil
		},
	})
	_, err := client.Do(context.Background(), "https://opencode.ai/inference/openai/v1/chat/completions", Request{
		Method:         "POST",
		PublicOnly:     true,
		TLSClientHello: OpenCodeZenClientHello,
	})
	var refused *ProviderError
	if !errors.As(err, &refused) || refused.Message != privateRefusal().Message {
		t.Fatalf("err = %v, want the private-destination refusal", err)
	}
	if calls != 2 {
		t.Fatalf("resolver calls = %d, want preflight and dial-time checks", calls)
	}
}

type fakeTLSProxy struct {
	fakeProxy
	tlsCalls int
	hello    TLSClientHelloFunc
}

func (p *fakeTLSProxy) DoTLS(req *http.Request, hello TLSClientHelloFunc) (*http.Response, error) {
	p.tlsCalls++
	p.hello = hello
	return &http.Response{
		StatusCode: http.StatusOK,
		Header:     http.Header{},
		Body:       io.NopCloser(strings.NewReader(`{"ok":true}`)),
		Request:    req,
	}, nil
}

func TestTLSClientHelloUsesTLSProxyWhenConfigured(t *testing.T) {
	proxy := &fakeTLSProxy{}
	client := NewClient(Options{
		Proxy: proxy,
		Resolve: func(context.Context, string) ([]netip.Addr, error) {
			return []netip.Addr{netip.MustParseAddr("93.184.216.34")}, nil
		},
	})
	response, err := client.Request(context.Background(), "https://opencode.ai/inference/openai/v1/chat/completions", Request{
		Method:         http.MethodPost,
		PublicOnly:     true,
		TLSClientHello: OpenCodeZenClientHello,
	})
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	if proxy.tlsCalls != 1 || proxy.hello == nil {
		t.Fatalf("TLS proxy calls = %d, hello = %v", proxy.tlsCalls, proxy.hello)
	}
	if len(proxy.requests) != 0 {
		t.Fatalf("the plain proxy path saw %d requests", len(proxy.requests))
	}
	if object(response.Data)["ok"] != true {
		t.Fatalf("data = %#v", response.Data)
	}
}

func TestTLSClientHelloRefusesProxyWithoutTLSSupport(t *testing.T) {
	proxy := &fakeProxy{}
	client := NewClient(Options{
		Proxy: proxy,
		Resolve: func(context.Context, string) ([]netip.Addr, error) {
			return []netip.Addr{netip.MustParseAddr("93.184.216.34")}, nil
		},
	})
	_, err := client.Request(context.Background(), "https://opencode.ai/inference/openai/v1/chat/completions", Request{
		Method:         http.MethodPost,
		PublicOnly:     true,
		TLSClientHello: OpenCodeZenClientHello,
	})
	if KindOf(err) != KindBadRequest {
		t.Fatalf("kind = %q, want bad_request: %v", KindOf(err), err)
	}
	if len(proxy.requests) != 0 {
		t.Fatalf("the proxy was bypassed with %d plain requests", len(proxy.requests))
	}
}
