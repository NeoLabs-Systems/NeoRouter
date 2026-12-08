// Package assistant is NeoRouter's in-app assistant: a chat that answers
// questions about NeoRouter and the user's own setup, and makes changes for
// them after they approve each one.
//
// The loop is neolabs-go/agent. The model is the router itself (auto:smart,
// through the owner's assistant key). Tools live in tools/<topic> and call the
// same /api/v1 handlers as the app, as the signed-in user. A run happens in the
// background; the client reads its events with a long poll.
package assistant

import (
	"context"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"github.com/NeoLabs-Systems/neolabs-go/agent"
	"github.com/NeoLabs-Systems/neolabs-go/dbx"
	"github.com/NeoLabs-Systems/neorouter/internal/assistant/kit"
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

// Service holds the conversations of the running server.
type Service struct {
	opts  Options
	tools *agent.Registry
	api   http.Handler

	mu    sync.Mutex
	chats map[chatKey]*chat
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
	return &Service{opts: opts, tools: tools, chats: map[chatKey]*chat{}}
}

// SetAPI is the management API the tools call (the server's own handler).
func (s *Service) SetAPI(api http.Handler) { s.api = api }

// runTimeout bounds one run, approvals excluded (a run ends while it waits).
const runTimeout = 4 * time.Minute

// start runs fn on the chat in the background. It refuses a second run.
func (s *Service) start(r *http.Request, c *chat, ownerID string, fn func(context.Context, *agent.Runner, *agent.State)) error {
	c.mu.Lock()
	if c.running {
		c.mu.Unlock()
		return errBusy
	}
	ctx, cancel := context.WithTimeout(kit.With(context.WithoutCancel(r.Context()), s.api, r), runTimeout)
	c.running = true
	c.cancel = cancel
	gen := c.gen
	state := c.state.Clone()
	c.mu.Unlock()

	runner := &agent.Runner{
		Model:  routerModel{s: s, ownerID: ownerID},
		Tools:  s.tools,
		System: systemPrompt(s.opts.Now()),
		Emit:   func(event agent.Event) { c.add(gen, s.opts.Now(), event) },
	}
	go func() {
		defer cancel()
		defer func() {
			if p := recover(); p != nil {
				s.opts.Log.Error("assistant run panicked", "panic", p)
				c.add(gen, s.opts.Now(), agent.Event{Type: "end", Outcome: agent.OutcomeError, Text: "Something went wrong."})
			}
			c.finish(gen, state)
			if err := s.save(c); err != nil {
				s.opts.Log.Error("assistant: save conversation", "error", err)
			}
		}()
		fn(ctx, runner, &state)
	}()
	return nil
}
