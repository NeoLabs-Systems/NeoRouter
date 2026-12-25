package privacyfilter

import (
	"context"

	"github.com/NeoLabs-Systems/neorouter/internal/extensions"
)

// ExtensionID is the stable id on the Extensions page and API.
const ExtensionID = "privacy_filter"

// Extension is the filter as the extension registry knows it: set up by an admin
// for the server, off until they do, and without a switch of its own because
// each person turns it on inside the privacy shield.
func (m *Model) Extension() *extensions.Extension {
	return &extensions.Extension{
		ID:       ExtensionID,
		Scope:    extensions.Server,
		Default:  extensions.Off,
		NoSwitch: true,
		Status: func(ctx context.Context, ownerID string) (map[string]any, error) {
			status := m.Status(ctx, ownerID)
			return map[string]any{
				"model": status.Model, "memoryMb": status.MemoryMB, "status": status.Status,
				"progress": status.Progress, "error": status.Error,
			}, nil
		},
		Start:          m.Resume,
		Stop:           m.Close,
		OnAvailability: m.Sync,
	}
}
