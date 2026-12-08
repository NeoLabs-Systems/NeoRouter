package assistant

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/NeoLabs-Systems/neolabs-go/agent"
	"github.com/NeoLabs-Systems/neolabs-go/httpx"
	"github.com/NeoLabs-Systems/neorouter/internal/httpserver"
	"github.com/NeoLabs-Systems/neorouter/internal/teams"
)

// usePermission is what a team member needs to talk to the assistant: its
// answers run on the owner's providers, like the playground.
const usePermission = "playground.use"

// longPoll is how long GET /events waits for something new.
const longPoll = 25 * time.Second

// maxMessage bounds one message.
const maxMessage = 4000

// Routes mounts the assistant API.
func (s *Service) Routes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/v1/assistant", s.handle(false, s.handleView))
	mux.HandleFunc("GET /api/v1/assistant/events", s.handle(false, s.handleEvents))
	mux.HandleFunc("POST /api/v1/assistant/messages", s.handle(true, s.handleMessage))
	mux.HandleFunc("POST /api/v1/assistant/approvals/{id}", s.handle(true, s.handleDecision))
	mux.HandleFunc("POST /api/v1/assistant/stop", s.handle(false, s.handleStop))
	mux.HandleFunc("DELETE /api/v1/assistant", s.handle(false, s.handleReset))
}

// handler is a route with the caller's conversation resolved.
type handler func(w http.ResponseWriter, r *http.Request, c *chat, space *teams.Space) error

// handle resolves the space and the conversation; use requires the right to run
// the assistant.
func (s *Service) handle(use bool, next handler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		space, _ := teams.SpaceFromContext(r.Context())
		if space == nil {
			httpserver.WriteError(w, r, s.opts.Log, httpserver.New(http.StatusUnauthorized, "AUTHENTICATION_REQUIRED", "A valid session is required."))
			return
		}
		if use && !space.Can(usePermission) {
			httpserver.WriteError(w, r, s.opts.Log, httpserver.New(http.StatusForbidden, "PERMISSION_DENIED", "You need the playground right in this space to use the assistant."))
			return
		}
		c, err := s.chat(chatKey{actorID: space.ActorID, ownerID: space.OwnerID})
		if err == nil {
			err = next(w, r, c, space)
		}
		if err != nil && !errors.Is(err, errAnswered) {
			httpserver.WriteError(w, r, s.opts.Log, err)
		}
	}
}

// errAnswered means the error response is already written.
var errAnswered = errors.New("assistant: answered")

// decode reads a JSON body; a bad body is answered here.
func decode(w http.ResponseWriter, r *http.Request, dst any) error {
	if err := httpserver.ReadJSONManagement(w, r, dst, httpserver.DefaultJSONBodyLimit); err != nil {
		return errAnswered
	}
	return nil
}

func (s *Service) handleView(w http.ResponseWriter, r *http.Request, c *chat, _ *teams.Space) error {
	httpx.WriteJSON(w, http.StatusOK, localize(httpserver.Language(r), c.after(0)))
	return nil
}

func (s *Service) handleEvents(w http.ResponseWriter, r *http.Request, c *chat, _ *teams.Space) error {
	after, _ := strconv.Atoi(r.URL.Query().Get("after"))
	c.wait(r.Context(), after, longPoll)
	httpx.WriteJSON(w, http.StatusOK, localize(httpserver.Language(r), c.after(after)))
	return nil
}

type messageBody struct {
	Text string `json:"text"`
}

func (s *Service) handleMessage(w http.ResponseWriter, r *http.Request, c *chat, space *teams.Space) error {
	var body messageBody
	if err := decode(w, r, &body); err != nil {
		return err
	}
	text := strings.TrimSpace(body.Text)
	if text == "" || len(text) > maxMessage {
		return httpserver.New(http.StatusBadRequest, "VALIDATION_ERROR", "text: Write a message of up to 4000 characters.")
	}
	return s.begin(w, r, c, space, agent.Event{Type: "user", Text: text}, func(ctx context.Context, runner *agent.Runner, st *agent.State) {
		runner.Send(ctx, st, text)
	})
}

type decisionBody struct {
	Approve bool `json:"approve"`
}

func (s *Service) handleDecision(w http.ResponseWriter, r *http.Request, c *chat, space *teams.Space) error {
	var body decisionBody
	if err := decode(w, r, &body); err != nil {
		return err
	}
	id := r.PathValue("id")
	c.mu.Lock()
	pending := c.state.Pending
	c.mu.Unlock()
	if pending == nil || pending.ID != id {
		return httpserver.New(http.StatusNotFound, "NOT_FOUND", "This request is no longer waiting for an answer.")
	}
	note := agent.Event{Type: "decision", Text: pending.Confirm.Title, Outcome: "declined"}
	if body.Approve {
		note.Outcome = "approved"
	}
	return s.begin(w, r, c, space, note, func(ctx context.Context, runner *agent.Runner, st *agent.State) {
		if err := runner.Decide(ctx, st, id, body.Approve); err != nil {
			runner.Emit(agent.Event{Type: "end", Outcome: agent.OutcomeError, Text: err.Error()})
		}
	})
}

// begin records the person's own event and starts the run.
func (s *Service) begin(w http.ResponseWriter, r *http.Request, c *chat, space *teams.Space, first agent.Event, fn func(context.Context, *agent.Runner, *agent.State)) error {
	c.mu.Lock()
	busy, gen, seq := c.running, c.gen, c.seq
	c.mu.Unlock()
	if busy {
		return errBusy
	}
	c.add(gen, s.opts.Now(), first)
	if err := s.start(r, c, space.OwnerID, fn); err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusAccepted, map[string]int{"after": seq})
	return nil
}

func (s *Service) handleStop(w http.ResponseWriter, _ *http.Request, c *chat, _ *teams.Space) error {
	c.mu.Lock()
	if c.cancel != nil {
		c.cancel()
	}
	c.mu.Unlock()
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (s *Service) handleReset(w http.ResponseWriter, _ *http.Request, c *chat, _ *teams.Space) error {
	if err := s.reset(c); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}
