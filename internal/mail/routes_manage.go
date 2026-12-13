package mail

import (
	"net/http"

	"github.com/NeoLabs-Systems/neolabs-go/httpx"
	"github.com/NeoLabs-Systems/neorouter/internal/httpserver"
)

// manageBodyLimit bounds mailbox settings bodies.
const manageBodyLimit = 64 << 10

// ManageRoutes registers the mailbox settings API under /api/v1/mail.
func (s *Service) ManageRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/v1/mail/presets", s.presets)
	mux.Handle("GET /api/v1/mail/mailboxes", s.guardActive("mail.view", s.listMailboxes))
	mux.Handle("POST /api/v1/mail/mailboxes", s.guardActive("mail.manage", s.createMailbox))
	mux.Handle("PATCH /api/v1/mail/mailboxes/{id}", s.guardActive("mail.manage", s.updateMailbox))
	mux.Handle("DELETE /api/v1/mail/mailboxes/{id}", s.guardActive("mail.delete", s.deleteMailbox))
	mux.Handle("POST /api/v1/mail/mailboxes/{id}/test", s.guardActive("mail.manage", s.testSaved))
	mux.Handle("POST /api/v1/mail/test", s.guardActive("mail.manage", s.testUnsaved))
}

func (s *Service) guardManage(permission string, handler http.HandlerFunc) http.Handler {
	if s.Require == nil {
		return handler
	}
	return s.Require(permission)(handler)
}

// guardActive wraps a mailbox management handler: it answers only while the
// mail extension is on for the space it works on.
func (s *Service) guardActive(permission string, handler http.HandlerFunc) http.Handler {
	return s.guardManage(permission, func(w http.ResponseWriter, r *http.Request) {
		space, err := s.space(r)
		if err != nil {
			s.fail(w, r, err)
			return
		}
		if !s.active(r.Context(), space.OwnerID) {
			s.fail(w, r, errMailOff)
			return
		}
		handler(w, r)
	})
}

func (s *Service) space(r *http.Request) (Space, error) {
	if s.Space != nil {
		if space, ok := s.Space(r); ok && space.ActorID != "" {
			return space, nil
		}
	}
	return Space{}, httpserver.New(http.StatusUnauthorized, "AUTHENTICATION_REQUIRED", "A valid session is required.")
}

func actorOf(space Space) Actor {
	return Actor{UserID: space.ActorID, Role: space.Role, IsOwner: space.IsOwner}
}

func (s *Service) fail(w http.ResponseWriter, r *http.Request, err error) {
	httpserver.WriteError(w, r, s.Log, err)
}

func (s *Service) presets(w http.ResponseWriter, _ *http.Request) {
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"presets": Presets})
}

func (s *Service) listMailboxes(w http.ResponseWriter, r *http.Request) {
	space, err := s.space(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	list, err := s.List(r.Context(), space.OwnerID)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	out := make([]PublicMailbox, 0, len(list))
	for _, m := range list {
		out = append(out, m.Public())
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"mailboxes": out})
}

func (s *Service) createMailbox(w http.ResponseWriter, r *http.Request) {
	space, err := s.space(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	var in Input
	if err := httpserver.ReadJSONManagement(w, r, &in, manageBodyLimit); err != nil {
		return
	}
	m, err := s.CreateMailbox(r.Context(), space.OwnerID, actorOf(space), in)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, map[string]any{"mailbox": m.Public()})
}

func (s *Service) updateMailbox(w http.ResponseWriter, r *http.Request) {
	space, err := s.space(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	var in Input
	if err := httpserver.ReadJSONManagement(w, r, &in, manageBodyLimit); err != nil {
		return
	}
	m, err := s.UpdateMailbox(r.Context(), space.OwnerID, actorOf(space), r.PathValue("id"), in)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"mailbox": m.Public()})
}

func (s *Service) deleteMailbox(w http.ResponseWriter, r *http.Request) {
	space, err := s.space(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if err := s.DeleteMailbox(r.Context(), space.OwnerID, r.PathValue("id")); err != nil {
		s.fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// testSaved signs in to a saved mailbox's servers and records the outcome.
func (s *Service) testSaved(w http.ResponseWriter, r *http.Request) {
	space, err := s.space(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	m, err := s.Get(r.Context(), space.OwnerID, r.PathValue("id"))
	if err != nil {
		s.fail(w, r, err)
		return
	}
	password, err := s.password(m)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	result := s.test(r.Context(), m, password, s.allowPrivate(r.Context(), m))
	var failure error
	if !result.OK {
		failure = testFailure(result)
	}
	s.recordCheck(r.Context(), m.ID, failure)
	s.conns.forget(m.ID)
	httpx.WriteJSON(w, http.StatusOK, result)
}

// testUnsaved signs in with settings that are not saved yet. With an id, the
// body changes that saved mailbox (an empty password keeps its stored one).
func (s *Service) testUnsaved(w http.ResponseWriter, r *http.Request) {
	space, err := s.space(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	var body struct {
		Input
		ID string `json:"id"`
	}
	if err := httpserver.ReadJSONManagement(w, r, &body, manageBodyLimit); err != nil {
		return
	}
	var m *Mailbox
	var password string
	if body.ID != "" {
		current, err := s.Get(r.Context(), space.OwnerID, body.ID)
		if err != nil {
			s.fail(w, r, err)
			return
		}
		if m, err = body.Input.apply(current); err != nil {
			s.fail(w, r, err)
			return
		}
		if body.Password != nil && *body.Password != "" {
			password = *body.Password
		} else if password, err = s.password(current); err != nil {
			s.fail(w, r, err)
			return
		}
	} else {
		if m, password, err = body.Input.newMailbox(); err != nil {
			s.fail(w, r, err)
			return
		}
	}
	allowPrivate := s.mayReachPrivate(r.Context(), space.OwnerID, actorOf(space)) ||
		(s.AllowAllPrivate != nil && s.AllowAllPrivate())
	httpx.WriteJSON(w, http.StatusOK, s.test(r.Context(), m, password, allowPrivate))
}

type testError string

func (e testError) Error() string { return string(e) }

func testFailure(result TestResult) error {
	if !result.IMAP.OK {
		return testError(result.IMAP.Error)
	}
	return testError(result.SMTP.Error)
}
