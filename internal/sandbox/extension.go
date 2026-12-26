package sandbox

import (
	"context"
	"net/http"

	"github.com/NeoLabs-Systems/neorouter/internal/extensions"
	"github.com/NeoLabs-Systems/neorouter/internal/httpserver"
)

// ExtensionID is the stable id on the Extensions page and API.
const ExtensionID = "sandboxes"

var errSandboxOff = httpserver.New(http.StatusForbidden, "EXTENSION_OFF", "Sandboxes is not switched on.")

func (s *Service) active(ctx context.Context, ownerID string) bool {
	return s.Active == nil || s.Active(ctx, ownerID)
}

// Extension declares Sandboxes as an optional personal extension: offered to
// everyone unless an admin says otherwise, with its own management, playground,
// and /v1/sandboxes key endpoints plus team permissions.
func (s *Service) Extension() *extensions.Extension {
	return &extensions.Extension{
		ID:              ExtensionID,
		Scope:           extensions.Personal,
		Default:         extensions.Everyone,
		TeamPermissions: []string{"sandboxes.view", "sandboxes.manage"},
		KeyRoutes:       s.APIRoutes,
		Routes: func(mux *http.ServeMux) {
			s.ManageRoutes(mux)
			s.PlaygroundRoutes(mux)
		},
		Status: func(ctx context.Context, ownerID string) (map[string]any, error) {
			running, err := s.activeCountForUser(ctx, ownerID)
			if err != nil {
				return nil, err
			}
			return map[string]any{"running": running}, nil
		},
	}
}
