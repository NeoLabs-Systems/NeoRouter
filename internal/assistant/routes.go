package assistant

import (
	"net/http"

	"github.com/NeoLabs-Systems/neolabs-go/agent/host"
	"github.com/NeoLabs-Systems/neolabs-go/apperr"
	"github.com/NeoLabs-Systems/neorouter/internal/httpserver"
	"github.com/NeoLabs-Systems/neorouter/internal/teams"
)

// usePermission is what a team member needs to talk to the assistant: its
// answers run on the owner's providers, like the playground.
const usePermission = "playground.use"

// Routes mounts the assistant API (see neolabs-go/agent/host).
func (s *Service) Routes(mux *http.ServeMux) { s.host.Routes(mux, "/api/v1/assistant") }

// caller is one person's conversation in one space; use requires the right to
// run the assistant.
func caller(r *http.Request, use bool) (host.Key, error) {
	space, _ := teams.SpaceFromContext(r.Context())
	if space == nil {
		return host.Key{}, httpserver.New(http.StatusUnauthorized, "AUTHENTICATION_REQUIRED", "A valid session is required.")
	}
	if use && !space.Can(usePermission) {
		return host.Key{}, httpserver.New(http.StatusForbidden, "PERMISSION_DENIED", "You need the playground right in this space to use the assistant.")
	}
	return host.Key{User: space.ActorID, Scope: space.OwnerID}, nil
}

// fromAppErr words the host's own refusals as NeoRouter errors.
func fromAppErr(err error) error {
	if e, ok := apperr.As(err); ok {
		return &httpserver.HttpError{Status: e.Status, Code: e.Code, Message: e.Message, Details: e.Details, RetryAfter: e.RetryAfter}
	}
	return err
}
