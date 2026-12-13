// Package mail is NeoRouter's email service: IMAP/SMTP mailboxes a person
// connects, used by their router keys over /v1/mail and the MCP endpoint with
// read, send, organize and delete permissions per mailbox.
package mail

import (
	"context"
	"log/slog"
	"net"
	"net/http"
	"sync"
	"time"

	"github.com/NeoLabs-Systems/neolabs-go/dbx"
	"github.com/NeoLabs-Systems/neorouter/internal/httpserver"
	"github.com/NeoLabs-Systems/neorouter/internal/routerkeys"
	"github.com/emersion/go-imap/v2/imapclient"
)

// Sealer seals and opens stored secrets (internal/secrets).
type Sealer interface {
	Seal(plain string) (string, error)
	Open(value string) (string, error)
}

// KeyAuth is the gateway's router-key middleware (internal/gateway).
type KeyAuth interface {
	Require(next http.Handler) http.Handler
	Key(r *http.Request) (*routerkeys.Row, bool)
}

// Space is the request's resolved space (internal/teams).
type Space struct {
	OwnerID string
	ActorID string
	IsOwner bool
	Role    string
}

// Service is the email service. Every method is safe for concurrent use.
type Service struct {
	DB     *dbx.DB
	Sealer Sealer
	Log    *slog.Logger

	// IsAdmin reports whether an account is the instance admin.
	IsAdmin func(ctx context.Context, userID string) bool
	// AllowAllPrivate reports whether the instance lets everyone use local and
	// private servers (NEOROUTER_ALLOW_PRIVATE_PROVIDER_URLS).
	AllowAllPrivate func() bool
	// Resolver replaces the system resolver (tests).
	Resolver Resolver

	// KeyAuth guards the /v1 routes.
	KeyAuth KeyAuth
	// ConsumeRPM counts a call against the key's requests-per-minute limit.
	ConsumeRPM func(row *routerkeys.Row, now time.Time) routerkeys.RPMResult
	// Space resolves the management request's space.
	Space func(r *http.Request) (Space, bool)
	// Require wraps a management handler with a team permission check.
	Require func(permission string) func(http.Handler) http.Handler
	// Active reports whether the mail extension is on for a space owner
	// (internal/extensions); nil: always on.
	Active func(ctx context.Context, ownerID string) bool
	// KeyRow reads one of a person's router keys, for the playground.
	KeyRow func(userID, keyID string) (*routerkeys.Row, error)
	// MaxBodyBytes bounds JSON bodies (0: 32 MB, room for attachments).
	MaxBodyBytes int64

	conns *connCache
}

// New builds the service.
func New(db *dbx.DB, sealer Sealer, log *slog.Logger) *Service {
	if log == nil {
		log = slog.Default()
	}
	return &Service{DB: db, Sealer: sealer, Log: log, conns: newConnCache(2 * time.Minute)}
}

func (s *Service) maxBody() int64 {
	if s.MaxBodyBytes > 0 {
		return s.MaxBodyBytes
	}
	return 32 << 20
}

// connCache keeps one idle, logged-in IMAP connection per mailbox for a short
// while, so a burst of calls does not log in each time. A connection is used by
// one call at a time: take removes it, put returns it.
type connCache struct {
	mu   sync.Mutex
	idle map[string]*cachedConn
	gen  map[string]int
	ttl  time.Duration
}

type cachedConn struct {
	client *imapConn
	gen    int
	timer  *time.Timer
}

// imapConn is a logged-in IMAP client and the connection under it, whose
// deadline bounds each call.
type imapConn struct {
	*imapclient.Client
	raw net.Conn
}

func newConnCache(ttl time.Duration) *connCache {
	return &connCache{idle: map[string]*cachedConn{}, gen: map[string]int{}, ttl: ttl}
}

// take hands out the idle connection of a mailbox, if any, and the generation a
// connection made now belongs to.
func (c *connCache) take(id string) (*imapConn, int) {
	if c == nil {
		return nil, 0
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	gen := c.gen[id]
	cached, ok := c.idle[id]
	if !ok {
		return nil, gen
	}
	delete(c.idle, id)
	cached.timer.Stop()
	select {
	case <-cached.client.Closed():
		return nil, gen
	default:
	}
	return cached.client, gen
}

// put keeps a connection for the next call, or closes it when the mailbox
// changed since it was made or another one is already kept.
func (c *connCache) put(id string, client *imapConn, gen int) {
	if c == nil {
		closeClient(client)
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if _, busy := c.idle[id]; busy || c.gen[id] != gen {
		go closeClient(client)
		return
	}
	cached := &cachedConn{client: client, gen: gen}
	cached.timer = time.AfterFunc(c.ttl, func() {
		c.mu.Lock()
		if c.idle[id] == cached {
			delete(c.idle, id)
		}
		c.mu.Unlock()
		closeClient(client)
	})
	c.idle[id] = cached
}

// forget drops a mailbox's idle connection; connections in use are closed when
// they come back.
func (c *connCache) forget(id string) {
	if c == nil {
		return
	}
	c.mu.Lock()
	c.gen[id]++
	cached, ok := c.idle[id]
	delete(c.idle, id)
	c.mu.Unlock()
	if ok {
		cached.timer.Stop()
		go closeClient(cached.client)
	}
}

func closeClient(client *imapConn) {
	if client == nil {
		return
	}
	_ = client.raw.SetDeadline(time.Now().Add(5 * time.Second))
	_ = client.Logout().Wait()
	_ = client.Close()
}

// active reports whether mail is on for the owner.
func (s *Service) active(ctx context.Context, ownerID string) bool {
	return s.Active == nil || s.Active(ctx, ownerID)
}

// errMailOff answers mail calls while the mail extension is off for the key's
// owner: the access stays stored and works again once it is switched on.
var errMailOff = httpserver.New(http.StatusForbidden, "EXTENSION_OFF",
	"Email is turned off for this account. Turn it on under Extensions.", map[string]any{"extension": ExtensionID})
