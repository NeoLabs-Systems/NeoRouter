package pdavoice

import (
	"context"
	"strings"

	"github.com/NeoLabs-Systems/neorouter/internal/providers"
)

// ProviderDefinition returns the extension-managed local provider definition
// registered on providers.Registry at startup.
func (s *Service) ProviderDefinition() providers.Definition {
	return providers.Definition{
		ID:          ProviderDefinitionID,
		Label:       "Subnautica PDA Voice (local)",
		Description: "Offline Subnautica PDA text-to-speech in English and German.",
		Category:    providers.CategoryLocal,
		Extension:   ExtensionID,
		Website:     "https://github.com/neooriginal/subnautica-voice-sdk",
		Media: providers.MediaSpec{
			Speech: true,
		},
		Auth: providers.Auth{
			Type: providers.AuthNone,
		},
		KeyOptional: true,
		Billing: providers.Billing{
			DefaultMode:      providers.BillingFreeTier,
			FreeTierAll:      true,
			LocalOnly:        true,
			KeylessOnly:      true,
			TrustListingFree: true,
			Note:             "Runs locally on this server with zero API cost.",
		},
		Limits: providers.Limits{
			Pool: "account",
		},
		Quirks: providers.Quirks{
			SpeechFormats:  []string{"wav"},
			MaxSpeechChars: MaxSpeechChars,
		},
	}
}

// AdapterFactory returns the providers.AdapterFactory for ProviderDefinitionID.
func (s *Service) AdapterFactory() providers.AdapterFactory {
	return func(def providers.Definition, _ providers.AdapterDeps) (providers.Adapter, error) {
		return &adapter{svc: s, def: def}, nil
	}
}

type adapter struct {
	svc *Service
	def providers.Definition
}

var (
	_ providers.Adapter = (*adapter)(nil)
	_ providers.Speaker = (*adapter)(nil)
	_ providers.Voicer  = (*adapter)(nil)
)

func (a *adapter) Definition() providers.Definition { return a.def }

func (a *adapter) Validate(_ context.Context) (providers.Validation, error) {
	if a.svc.hasAnyInstalledVoice() {
		return providers.ValidKey(), nil
	}
	return providers.UnknownKey("No Subnautica PDA voice is installed yet."), nil
}

func (a *adapter) ListModels(_ context.Context) ([]providers.Model, error) {
	base := a.svc.BaseDir()
	zero := 0.0
	unit := "mchar"
	models := make([]providers.Model, 0, len(Voices))
	for _, spec := range Voices {
		if !VoiceInstalled(base, spec) {
			continue
		}
		models = append(models, providers.Model{
			ID:         spec.ModelID,
			Name:       spec.Label,
			Kind:       providers.KindSpeech,
			PriceKnown: true,
			UnitPrice:  &zero,
			PriceUnit:  &unit,
			FreeHint:   true,
		})
	}
	return models, nil
}

func (a *adapter) FetchQuota(_ context.Context) ([]providers.QuotaWindow, error) { return nil, nil }

func (a *adapter) Supports(method providers.Capability) bool {
	return method == providers.CapSpeech || method == providers.CapVoices
}

func (a *adapter) TranscribeTranslate() bool  { return false }
func (a *adapter) TranscribeTimestamps() bool { return false }

func (a *adapter) Voices(_ context.Context, modelID string) ([]providers.Voice, error) {
	if spec, ok := VoiceSpecByModelID(modelID); ok {
		return []providers.Voice{{ID: spec.ModelID, Name: spec.Label}}, nil
	}
	base := a.svc.BaseDir()
	out := make([]providers.Voice, 0, len(Voices))
	for _, spec := range Voices {
		if VoiceInstalled(base, spec) {
			out = append(out, providers.Voice{ID: spec.ModelID, Name: spec.Label})
		}
	}
	return out, nil
}

func (a *adapter) Speech(ctx context.Context, req providers.SpeechRequest, call providers.Call) (*providers.SpeechResult, error) {
	lang := resolveLanguage(call.ModelID, req.Voice)
	speed := float32(1.0)
	if req.Speed != nil && *req.Speed > 0 {
		speed = float32(*req.Speed)
	}
	wav, err := a.svc.Synthesize(ctx, lang, req.Input, speed)
	if err != nil {
		return nil, providers.NewError(providers.KindServer, err.Error(), providers.ErrorOptions{})
	}
	return &providers.SpeechResult{
		Audio: wav,
		Mime:  "audio/wav",
	}, nil
}

func resolveLanguage(modelID, voice string) string {
	if spec, ok := VoiceSpecByModelID(modelID); ok {
		return spec.Lang
	}
	v := strings.ToLower(strings.TrimSpace(voice))
	if v == "de" || v == "pda-de" || v == "german" {
		return "de"
	}
	return "en"
}
