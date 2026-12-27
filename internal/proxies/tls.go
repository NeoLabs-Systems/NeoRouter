package proxies

import (
	"context"
	"crypto/tls"
	"net"
	"net/http"
	"time"

	utls "github.com/refraction-networking/utls"
)

// FetchTLS is Fetch with a custom TLS ClientHello for HTTPS requests. The
// proxy tunnel is still used; only the TLS handshake inside it is replaced.
func (s *Service) FetchTLS(ctx context.Context, req *http.Request, hello func(serverName string) *utls.ClientHelloSpec) (*http.Response, error) {
	return s.fetch(ctx, req, hello)
}

// tlsClient builds a one-request client that dials through this proxy and
// performs the caller's TLS handshake inside the tunnel.
func (d *dispatcher) tlsClient(hello func(serverName string) *utls.ClientHelloSpec) *http.Client {
	transport := &http.Transport{
		Proxy: nil,
		DialTLSContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
			conn, err := d.dial(ctx, network, addr)
			if err != nil {
				return nil, err
			}
			return handshakeTLS(ctx, conn, addr, d.connect, hello)
		},
		TLSHandshakeTimeout:   d.connect,
		ResponseHeaderTimeout: 0,
		ExpectContinueTimeout: time.Second,
		ForceAttemptHTTP2:     false,
		DisableKeepAlives:     true,
	}
	return &http.Client{Transport: transport, CheckRedirect: noRedirects}
}

// directTLSClient builds a one-request client for a direct fallback. It reuses
// the pool's direct dialer so the SSRF guard stays in force.
func (s *Service) directTLSClient(hello func(serverName string) *utls.ClientHelloSpec) *http.Client {
	dial := (&net.Dialer{Timeout: 10 * time.Second}).DialContext
	if transport, ok := s.Direct.Transport.(*http.Transport); ok && transport.DialContext != nil {
		dial = transport.DialContext
	}
	transport := &http.Transport{
		Proxy: nil,
		DialTLSContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
			conn, err := dial(ctx, network, addr)
			if err != nil {
				return nil, err
			}
			return handshakeTLS(ctx, conn, addr, 10*time.Second, hello)
		},
		TLSHandshakeTimeout: 10 * time.Second,
		ForceAttemptHTTP2:   false,
		DisableKeepAlives:   true,
	}
	return &http.Client{Transport: transport, CheckRedirect: noRedirects}
}

// noRedirects hands every redirect back to the provider HTTP layer, which
// re-checks the destination and proxy policy on each hop.
func noRedirects(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }

// tlsConfigFor is the uTLS configuration for one server name. Tests replace it
// to trust a loopback certificate.
var tlsConfigFor = func(host string) *utls.Config {
	return &utls.Config{ServerName: host, MinVersion: tls.VersionTLS12}
}

// handshakeTLS wraps conn in the caller's ClientHello and bounds the handshake
// without bounding the response body that follows.
func handshakeTLS(ctx context.Context, conn net.Conn, addr string, timeout time.Duration, hello func(serverName string) *utls.ClientHelloSpec) (net.Conn, error) {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		_ = conn.Close()
		return nil, err
	}
	uconn := utls.UClient(conn, tlsConfigFor(host), utls.HelloCustom)
	if err := uconn.ApplyPreset(hello(host)); err != nil {
		_ = conn.Close()
		return nil, err
	}
	handshakeCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	if err := uconn.HandshakeContext(handshakeCtx); err != nil {
		_ = conn.Close()
		return nil, err
	}
	return uconn, nil
}
