// Package assistant is NeoRouter's in-app assistant: a chat that answers
// questions about NeoRouter and the user's own setup, and makes changes for
// them after they approve each one.
//
// The loop is neolabs-go/agent and the conversation API is neolabs-go's
// agent/host. The model is the router itself (auto:smart, through the owner's
// assistant key). Tools live in tools/<topic> and call the same /api/v1
// handlers as the app, as the signed-in user.
package assistant

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/NeoLabs-Systems/neolabs-go/agent"
	"github.com/NeoLabs-Systems/neolabs-go/agent/host"
	"github.com/NeoLabs-Systems/neolabs-go/dbx"
	"github.com/NeoLabs-Systems/neorouter/internal/assistant/kit"
	"github.com/NeoLabs-Systems/neorouter/internal/httpserver"
	"github.com/NeoLabs-Systems/neorouter/internal/routerkeys"
)

// Options wire the service.
type Options struct {
	DB   *dbx.DB
	Keys *routerkeys.Keys
	// Complete runs a chat completion through the gateway (gateway.Service.Complete).
	Complete func(ctx context.Context, row *routerkeys.Row, body []byte) ([]byte, error)
	// Tools registers every topic's tools.
	Tools func(*agent.Registry)
	Log   *slog.Logger
	Now   func() time.Time
}

// Service is the assistant of the running server.
type Service struct {
	opts Options
	api  http.Handler
	host *host.Host
}

// New builds the service; SetAPI must follow before the first run.
func New(opts Options) *Service {
	if opts.Now == nil {
		opts.Now = time.Now
	}
	if opts.Log == nil {
		opts.Log = slog.Default()
	}
	tools := agent.NewRegistry()
	if opts.Tools != nil {
		opts.Tools(tools)
	}
	s := &Service{opts: opts}
	s.host = host.New(host.Options{
		Tools:      tools,
		Caller:     caller,
		Model:      func(_ *http.Request, key host.Key) agent.Model { return routerModel{s: s, ownerID: key.Scope} },
		System:     systemPrompt,
		RunContext: func(ctx context.Context, r *http.Request) context.Context { return kit.With(ctx, s.api, r) },
		Store:      store{db: opts.DB},
		Language:   httpserver.Language,
		Catalogs:   catalogs,
		WriteError: func(w http.ResponseWriter, r *http.Request, err error) {
			httpserver.WriteError(w, r, opts.Log, fromAppErr(err))
		},
		ReadJSON: func(w http.ResponseWriter, r *http.Request, dst any) error {
			return httpserver.ReadJSONManagement(w, r, dst, httpserver.DefaultJSONBodyLimit)
		},
		Log: opts.Log,
		Now: opts.Now,
	})
	return s
}

// SetAPI is the management API the tools call (the server's own handler).
func (s *Service) SetAPI(api http.Handler) { s.api = api }
