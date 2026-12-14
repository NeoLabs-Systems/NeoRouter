package app

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/NeoLabs-Systems/neorouter/internal/extensions"
	"github.com/NeoLabs-Systems/neorouter/internal/pdavoice"
)

type fakePDAVoice struct {
	lang string
}

func (f *fakePDAVoice) Synthesize(_ string, _ float32) ([]byte, error) {
	// Return a valid minimal 16-bit mono PCM WAV whose sample count encodes the language.
	samples := []float32{0.1, -0.1, 0.2, -0.2}
	if f.lang == "de" {
		samples = append(samples, 0.3, -0.3)
	}
	return encodeTestWAV(samples, 22050), nil
}

func (f *fakePDAVoice) Close() {}

func encodeTestWAV(samples []float32, rate int) []byte {
	n := uint32(2 * len(samples))
	b := make([]byte, 0, 44+n)
	b = append(b, "RIFF"...)
	b = append(b, byte(36+n), byte((36+n)>>8), byte((36+n)>>16), byte((36+n)>>24))
	b = append(b, "WAVEfmt "...)
	b = append(b, 16, 0, 0, 0, 1, 0, 1, 0)
	b = append(b, byte(rate), byte(rate>>8), byte(rate>>16), byte(rate>>24))
	br := 2 * rate
	b = append(b, byte(br), byte(br>>8), byte(br>>16), byte(br>>24))
	b = append(b, 2, 0, 16, 0)
	b = append(b, "data"...)
	b = append(b, byte(n), byte(n>>8), byte(n>>16), byte(n>>24))
	for range samples {
		b = append(b, 0, 0)
	}
	return b
}

func TestPDAVoiceEndToEndSpeechRoutingAndLanguageSelection(t *testing.T) {
	ctx := context.Background()
	h := &signInApp{App: openApp(t)}
	h.register(t)

	var adminID string
	if err := h.DB.R.QueryRow(`SELECT id FROM users LIMIT 1`).Scan(&adminID); err != nil {
		t.Fatal(err)
	}
	// Seed a second non-admin user to verify shared server-wide visibility.
	const memberID = "member-1"
	if _, err := h.DB.W.Exec(`INSERT INTO users (id, username, email, password_hash, role) VALUES (?, 'member', 'member@test.local', 'x', 'user')`, memberID); err != nil {
		t.Fatal(err)
	}

	// Inject fake loader so synthesis runs without downloading native binaries.
	h.svc.PDAVoice.SetTestHooks(
		func(files pdavoice.VoiceFiles) (pdavoice.Voice, error) {
			lang := "en"
			if strings.Contains(filepath.Base(files.Model), "de") {
				lang = "de"
			}
			return &fakePDAVoice{lang: lang}, nil
		},
		nil,
	)

	// Seed both English and German voices on disk and sync.
	for _, spec := range pdavoice.Voices {
		if err := pdavoice.SeedVoiceForTest(h.svc.PDAVoice.BaseDir(), spec); err != nil {
			t.Fatal(err)
		}
	}
	h.svc.PDAVoice.Resume(ctx)

	// Off by default: neither admin nor member sees the models.
	for _, uid := range []string{adminID, memberID} {
		entries, err := h.svc.Catalog.ListForUser(ctx, uid, "speech", false)
		if err != nil {
			t.Fatal(err)
		}
		if len(entries) != 0 {
			t.Fatalf("expected 0 speech models while extension is off for %s, got %d", uid, len(entries))
		}
	}

	// Admin makes the extension available to everyone.
	if err := h.svc.Extensions.SetAvailability(ctx, pdavoice.ExtensionID, extensions.Everyone); err != nil {
		t.Fatal(err)
	}

	// Both admin and member now see both pda-en and pda-de as speech models.
	adminEntries, err := h.svc.Catalog.ListForUser(ctx, adminID, "speech", false)
	if err != nil || len(adminEntries) != 2 {
		t.Fatalf("admin speech models = %+v, err = %v", adminEntries, err)
	}
	memberEntries, err := h.svc.Catalog.ListForUser(ctx, memberID, "speech", false)
	if err != nil || len(memberEntries) != 2 {
		t.Fatalf("member speech models = %+v, err = %v", memberEntries, err)
	}
	for _, e := range memberEntries {
		if !e.Shared {
			t.Fatalf("expected member entry %s to be marked Shared", e.ID)
		}
		if e.Privacy == nil || e.Privacy.Score == nil || *e.Privacy.Score != 10 || e.Privacy.Source != "local" {
			t.Fatalf("expected max local privacy (10/local) for %s, got %+v", e.ID, e.Privacy)
		}
	}

	// Extension provider and managed account do not leak into manual Connections lists.
	accounts, err := h.svc.Accounts.List(ctx, adminID)
	if err != nil {
		t.Fatal(err)
	}
	for _, acc := range accounts {
		if acc.DefinitionID == pdavoice.ProviderDefinitionID {
			t.Fatalf("extension account leaked into manual Connections list: %+v", acc)
		}
	}

	// Issue a router key for the member and verify GET /v1/models?capability=speech lists both models!
	_, secret, err := h.svc.Pools.RouterKeys.CreatePoolKey(ctx, memberID, "Speech test key")
	if err != nil {
		t.Fatal(err)
	}
	modelsReq := httptest.NewRequest(http.MethodGet, "/v1/models?type=speech", nil)
	modelsReq.Header.Set("Authorization", "Bearer "+secret)
	modelsRec := httptest.NewRecorder()
	h.Handler.ServeHTTP(modelsRec, modelsReq)
	if modelsRec.Code != http.StatusOK {
		t.Fatalf("GET /v1/models?type=speech = %d: %s", modelsRec.Code, modelsRec.Body.String())
	}
	var modelsResp struct {
		Data []struct {
			ID        string `json:"id"`
			OwnedBy   string `json:"owned_by"`
			NeoRouter struct {
				Kind string `json:"kind"`
				Free bool   `json:"free"`
			} `json:"neorouter"`
		} `json:"data"`
	}
	if err := json.Unmarshal(modelsRec.Body.Bytes(), &modelsResp); err != nil {
		t.Fatal(err)
	}
	foundSpeech := map[string]bool{}
	for _, m := range modelsResp.Data {
		if m.NeoRouter.Kind == "speech" && m.NeoRouter.Free && m.OwnedBy == pdavoice.AccountSlug {
			foundSpeech[m.ID] = true
		}
	}
	if !foundSpeech["subnautica-voice/pda-en"] || !foundSpeech["subnautica-voice/pda-de"] {
		t.Fatalf("GET /v1/models?type=speech missing pda models: %+v", modelsResp.Data)
	}

	callSpeech := func(model, text string) []byte {
		body, _ := json.Marshal(map[string]any{
			"model":           model,
			"input":           text,
			"response_format": "wav",
		})
		req := httptest.NewRequest(http.MethodPost, "/v1/audio/speech", bytes.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+secret)
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		h.Handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("POST /v1/audio/speech (%s) = %d: %s", model, rec.Code, rec.Body.String())
		}
		if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "audio/wav") {
			t.Fatalf("Content-Type = %q, want audio/wav", ct)
		}
		if !bytes.HasPrefix(rec.Body.Bytes(), []byte("RIFF")) {
			t.Fatalf("response is not WAV")
		}
		return rec.Body.Bytes()
	}

	enWAV := callSpeech("subnautica-voice/pda-en", "Welcome aboard, captain.")
	deWAV := callSpeech("subnautica-voice/pda-de", "Willkommen an Bord, Captain.")
	if len(enWAV) == len(deWAV) {
		t.Fatalf("expected distinct EN (%d bytes) and DE (%d bytes) synthesis outputs", len(enWAV), len(deWAV))
	}

	// Turning the extension off hides the models again for everyone (including the admin).
	if err := h.svc.Extensions.SetAvailability(ctx, pdavoice.ExtensionID, extensions.Off); err != nil {
		t.Fatal(err)
	}
	for _, uid := range []string{adminID, memberID} {
		entries, err := h.svc.Catalog.ListForUser(ctx, uid, "speech", false)
		if err != nil {
			t.Fatal(err)
		}
		if len(entries) != 0 {
			t.Fatalf("expected 0 speech models after turning off for %s, got %d", uid, len(entries))
		}
	}
}
