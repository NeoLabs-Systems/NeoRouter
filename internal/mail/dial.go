package mail

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"strconv"
	"time"

	"github.com/NeoLabs-Systems/neolabs-go/ssrf"
)

// Resolver resolves a host name to its addresses; tests pass a stub.
type Resolver func(ctx context.Context, host string) ([]netip.Addr, error)

func (s *Service) resolve(ctx context.Context, host string) ([]netip.Addr, error) {
	if addr, err := netip.ParseAddr(host); err == nil {
		return []netip.Addr{addr.Unmap()}, nil
	}
	if s.Resolver != nil {
		return s.Resolver(ctx, host)
	}
	return net.DefaultResolver.LookupNetIP(ctx, "ip", host)
}

// isPrivateHost reports whether any address a host points at is local or
// private, using the ranges the guarded HTTP client refuses.
func (s *Service) isPrivateHost(ctx context.Context, host string) (bool, error) {
	addrs, err := s.resolve(ctx, host)
	if err != nil {
		return false, err
	}
	for _, addr := range addrs {
		if ssrf.CheckAddr(addr.Unmap()) != nil {
			return true, nil
		}
	}
	return false, nil
}

// errPrivateAddress is a dial refused because the server resolved to a local
// or private address the mailbox may not reach.
var errPrivateAddress = errors.New("this server resolves to a local or private address")

const dialTimeout = 15 * time.Second

// dial connects to host:port, checking every resolved address at connect time
// so a name that later points inwards is refused too. It dials the checked
// address itself; TLS still verifies against the host name.
func (s *Service) dial(ctx context.Context, host string, port int, allowPrivate bool) (net.Conn, error) {
	ctx, cancel := context.WithTimeout(ctx, dialTimeout)
	defer cancel()
	addrs, err := s.resolve(ctx, host)
	if err != nil {
		return nil, fmt.Errorf("could not find the server %s", host)
	}
	if len(addrs) == 0 {
		return nil, fmt.Errorf("could not find the server %s", host)
	}
	if !allowPrivate {
		for _, addr := range addrs {
			if ssrf.CheckAddr(addr.Unmap()) != nil {
				return nil, errPrivateAddress
			}
		}
	}
	var dialer net.Dialer
	var lastErr error
	for _, addr := range addrs {
		conn, err := dialer.DialContext(ctx, "tcp", net.JoinHostPort(addr.Unmap().String(), strconv.Itoa(port)))
		if err == nil {
			return conn, nil
		}
		lastErr = err
	}
	return nil, fmt.Errorf("could not connect to %s:%d: %w", host, port, lastErr)
}
