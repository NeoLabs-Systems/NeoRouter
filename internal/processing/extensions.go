package processing

import (
	"context"

	"github.com/NeoLabs-Systems/neorouter/internal/extensions"
)

// The privacy shield and compression are two extensions over one request
// pipeline: they share the settings blob, the preview and the API, and each has
// its own switch.
const (
	ShieldID      = "privacy_shield"
	CompressionID = "compression"
)

// Extensions are the two extension descriptors.
func (s *Service) Extensions() []*extensions.Extension {
	teamRights := []string{"processing.view", "processing.edit"}
	return []*extensions.Extension{
		{
			// The shield protects people, so no admin can take it away.
			ID:              ShieldID,
			Scope:           extensions.Personal,
			Default:         extensions.Everyone,
			Fixed:           true,
			TeamPermissions: teamRights,
			SwitchRight:     "processing.edit",
			Switch: &extensions.Switch{
				On: func(ctx context.Context, ownerID string) bool {
					return s.GetSettings(ctx, ownerID).Privacy.Enabled
				},
				Set: func(ctx context.Context, ownerID string, on bool) error {
					settings := s.GetSettings(ctx, ownerID)
					settings.Privacy.Enabled = on
					_, err := s.SaveSettings(ctx, ownerID, settings)
					return err
				},
			},
			// One set of endpoints serves both extensions.
			Routes: s.Routes,
		},
		{
			ID:              CompressionID,
			Scope:           extensions.Personal,
			Default:         extensions.Everyone,
			TeamPermissions: teamRights,
			SwitchRight:     "processing.edit",
			Switch: &extensions.Switch{
				On: func(ctx context.Context, ownerID string) bool {
					return s.GetSettings(ctx, ownerID).Compression.Level != "off"
				},
				// Switching on picks the level that loses nothing and keeps a
				// level already chosen.
				Set: func(ctx context.Context, ownerID string, on bool) error {
					settings := s.GetSettings(ctx, ownerID)
					switch {
					case !on:
						settings.Compression.Level = "off"
					case settings.Compression.Level == "off":
						settings.Compression.Level = "lossless"
					}
					_, err := s.SaveSettings(ctx, ownerID, settings)
					return err
				},
			},
		},
	}
}
