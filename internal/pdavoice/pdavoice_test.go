package pdavoice

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/NeoLabs-Systems/neolabs-go/dbx"
	"github.com/NeoLabs-Systems/neorouter/internal/config"
	"github.com/NeoLabs-Systems/neorouter/internal/providers"
	"github.com/NeoLabs-Systems/neorouter/internal/schema"
)

type fakeVoice struct {
	closed atomic.Bool
	calls  atomic.Int32
	lang   string
}

func (f *fakeVoice) Synthesize(text string, _ float32) ([]byte, error) {
	f.calls.Add(1)
	return encodeWAV([]float32{0.25, -0.25, 0.5, -0.5}, 22050), nil
}

func (f *fakeVoice) Close() { f.closed.Store(true) }

func newTestService(t *testing.T) (*Service, string) {
	t.Helper()
	dir := t.TempDir()
	svc := New(nil, func() config.Config {
		var c config.Config
		c.Paths.Data = dir
		return c
	}, nil)
	svc.idleTime = 50 * time.Millisecond
	t.Cleanup(svc.Close)
	return svc, dir
}

func seedVoiceOnDisk(t *testing.T, baseDir string, spec VoiceSpec) {
	t.Helper()
	if err := SeedVoiceForTest(baseDir, spec); err != nil {
		t.Fatal(err)
	}
}

func TestEncodeWAV(t *testing.T) {
	wav := encodeWAV([]float32{0, 1, -1, 0.5}, 22050)
	if !bytes.HasPrefix(wav, []byte("RIFF")) {
		t.Fatalf("missing RIFF header")
	}
	if string(wav[8:12]) != "WAVE" {
		t.Fatalf("missing WAVE marker")
	}
	if len(wav) != 44+4*2 {
		t.Fatalf("len = %d, want %d", len(wav), 44+8)
	}
}

func TestPiperMetadata(t *testing.T) {
	meta := piperMetadata("German", "de")
	for _, want := range []string{"model_type", "vits", "comment", "piper", "language", "German", "voice", "de", "has_espeak", "22050"} {
		if !bytes.Contains(meta, []byte(want)) {
			t.Fatalf("metadata missing %q", want)
		}
	}
}

func TestSherpaArchiveNameCoversAllTargets(t *testing.T) {
	targets := [][2]string{
		{"linux", "amd64"},
		{"linux", "arm64"},
		{"darwin", "amd64"},
		{"darwin", "arm64"},
		{"windows", "amd64"},
		{"windows", "arm64"},
	}
	for _, target := range targets {
		name, err := sherpaArchiveName(target[0], target[1])
		if err != nil || !strings.Contains(name, SherpaVersion) {
			t.Fatalf("sherpaArchiveName(%s, %s) = %q, %v", target[0], target[1], name, err)
		}
	}
	if _, err := sherpaArchiveName("plan9", "386"); err == nil {
		t.Fatal("expected error for unsupported platform")
	}
}

func TestVoiceLifecycleInstallSynthesizeIdleUnloadAndRemove(t *testing.T) {
	ctx := context.Background()
	svc, _ := newTestService(t)

	var synced atomic.Int32
	svc.SyncCatalog = func(_ context.Context, accountID string) error {
		if accountID != AccountID {
			t.Errorf("sync accountID = %q, want %q", accountID, AccountID)
		}
		synced.Add(1)
		return nil
	}

	var loaded *fakeVoice
	svc.loader = func(files VoiceFiles) (Voice, error) {
		loaded = &fakeVoice{}
		return loaded, nil
	}
	svc.installer = func(_ context.Context, lang string, progress func(float64)) error {
		progress(0.5)
		spec, _ := VoiceSpecByLang(lang)
		seedVoiceOnDisk(t, svc.BaseDir(), spec)
		progress(1.0)
		return nil
	}

	// Initially nothing installed.
	initial := svc.Status(ctx)
	if len(initial.Voices) != 2 || initial.Voices[0].State != StateNotInstalled {
		t.Fatalf("initial status = %+v", initial)
	}

	// Install English voice.
	if _, err := svc.InstallVoice(ctx, "admin-1", "en"); err != nil {
		t.Fatalf("InstallVoice: %v", err)
	}
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		st := svc.Status(ctx)
		if st.Voices[0].State == StateReady && st.Voices[0].Installed {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	st := svc.Status(ctx)
	if st.Voices[0].State != StateReady || !st.Voices[0].Installed {
		t.Fatalf("after install status = %+v", st.Voices[0])
	}

	// Synthesize lazily loads the voice and produces WAV audio.
	wav, err := svc.Synthesize(ctx, "en", "Oxygen levels are critical.", 1.0)
	if err != nil {
		t.Fatalf("Synthesize: %v", err)
	}
	if !bytes.HasPrefix(wav, []byte("RIFF")) {
		t.Fatalf("expected WAV output, got %q", wav[:min(4, len(wav))])
	}
	if loaded == nil || loaded.calls.Load() != 1 {
		t.Fatalf("expected fake voice to be loaded and called once")
	}
	if st := svc.Status(ctx); st.Voices[0].State != StateLoaded || !st.Voices[0].Loaded {
		t.Fatalf("expected loaded state, got %+v", st.Voices[0])
	}

	// Idle timer unloads the voice automatically.
	time.Sleep(120 * time.Millisecond)
	if !loaded.closed.Load() {
		t.Fatal("expected idle timer to close loaded voice")
	}
	if st := svc.Status(ctx); st.Voices[0].State != StateReady || st.Voices[0].Loaded {
		t.Fatalf("expected ready (unloaded) state after idle, got %+v", st.Voices[0])
	}

	// Remove deletes files from disk.
	afterRemove, err := svc.RemoveVoice(ctx, "en")
	if err != nil {
		t.Fatalf("RemoveVoice: %v", err)
	}
	if afterRemove.Voices[0].Installed || afterRemove.Voices[0].State != StateNotInstalled {
		t.Fatalf("after remove = %+v", afterRemove.Voices[0])
	}
	spec, _ := VoiceSpecByLang("en")
	if _, err := os.Stat(VoiceFilesFor(svc.BaseDir(), spec).Model); !os.IsNotExist(err) {
		t.Fatalf("expected model file to be deleted, stat err = %v", err)
	}
}

func TestAdapterListsInstalledVoicesAndSpeaks(t *testing.T) {
	ctx := context.Background()
	svc, _ := newTestService(t)
	deSpec, _ := VoiceSpecByLang("de")
	seedVoiceOnDisk(t, svc.BaseDir(), deSpec)
	svc.loader = func(_ VoiceFiles) (Voice, error) { return &fakeVoice{lang: "de"}, nil }

	def := svc.ProviderDefinition()
	if def.Category != providers.CategoryLocal || def.Extension != ExtensionID {
		t.Fatalf("unexpected provider definition: %+v", def)
	}
	adp, err := svc.AdapterFactory()(def, providers.AdapterDeps{})
	if err != nil {
		t.Fatalf("AdapterFactory: %v", err)
	}
	if !adp.Supports(providers.CapSpeech) || !adp.Supports(providers.CapVoices) {
		t.Fatal("adapter must support speech and voices")
	}
	models, err := adp.ListModels(ctx)
	if err != nil || len(models) != 1 || models[0].ID != "pda-de" || models[0].Kind != providers.KindSpeech || !models[0].FreeHint {
		t.Fatalf("ListModels = %+v, %v", models, err)
	}
	voices, err := adp.(providers.Voicer).Voices(ctx, "pda-de")
	if err != nil || len(voices) != 1 || voices[0].ID != "pda-de" {
		t.Fatalf("Voices = %+v, %v", voices, err)
	}
	res, err := adp.(providers.Speaker).Speech(ctx, providers.SpeechRequest{Input: "Willkommen an Bord."}, providers.Call{ModelID: "pda-de"})
	if err != nil || res.Mime != "audio/wav" || !bytes.HasPrefix(res.Audio, []byte("RIFF")) {
		t.Fatalf("Speech = %+v, %v", res, err)
	}
}

func TestRoutesStatusAndPreview(t *testing.T) {
	svc, _ := newTestService(t)
	enSpec, _ := VoiceSpecByLang("en")
	seedVoiceOnDisk(t, svc.BaseDir(), enSpec)
	svc.loader = func(_ VoiceFiles) (Voice, error) { return &fakeVoice{lang: "en"}, nil }
	svc.Space = func(_ *http.Request) (Space, bool) { return Space{OwnerID: "u1", ActorID: "u1"}, true }
	active := true
	svc.Active = func(_ context.Context, _ string) bool { return active }

	mux := http.NewServeMux()
	svc.Routes(mux)
	svc.AdminRoutes(mux)

	// GET status
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/extensions/"+ExtensionID+"/status", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status code = %d, body = %s", rec.Code, rec.Body.String())
	}
	var snap StatusSnapshot
	if err := json.Unmarshal(rec.Body.Bytes(), &snap); err != nil {
		t.Fatal(err)
	}
	if len(snap.Voices) != 2 || !snap.Voices[0].Installed {
		t.Fatalf("unexpected snapshot: %+v", snap)
	}

	// POST preview while active
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/v1/extensions/"+ExtensionID+"/preview", strings.NewReader(`{"lang":"en"}`)))
	if rec.Code != http.StatusOK {
		t.Fatalf("preview code = %d, body = %s", rec.Code, rec.Body.String())
	}
	var preview struct {
		Audio string `json:"audio"`
		Mime  string `json:"mime"`
		Model string `json:"model"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &preview); err != nil {
		t.Fatal(err)
	}
	raw, err := base64.StdEncoding.DecodeString(preview.Audio)
	if err != nil || !bytes.HasPrefix(raw, []byte("RIFF")) || preview.Mime != "audio/wav" {
		t.Fatalf("unexpected preview: %+v, err=%v", preview, err)
	}

	// POST preview refused for non-admins while extension is off
	active = false
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/v1/extensions/"+ExtensionID+"/preview", strings.NewReader(`{"lang":"en"}`)))
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 when inactive for non-admin, got %d", rec.Code)
	}

	// Admins can still preview installed voices before publishing to everyone
	svc.IsAdmin = func(_ context.Context, _ string) bool { return true }
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/v1/extensions/"+ExtensionID+"/preview", strings.NewReader(`{"lang":"en"}`)))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 when inactive for admin, got %d: %s", rec.Code, rec.Body.String())
	}
}

func TestDownloadToFileConcurrentSameTarget(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("shared espeak-ng-data content"))
	}))
	defer srv.Close()

	target := filepath.Join(t.TempDir(), "espeak-ng-data", "COPYING")
	errs := make(chan error, 2)
	for range 2 {
		go func() {
			errs <- downloadToFile(context.Background(), srv.Client(), srv.URL, target, nil)
		}()
	}
	for range 2 {
		if err := <-errs; err != nil {
			t.Fatalf("concurrent downloadToFile failed: %v", err)
		}
	}
	got, err := os.ReadFile(target)
	if err != nil || string(got) != "shared espeak-ng-data content" {
		t.Fatalf("read target = %q, %v", got, err)
	}
}

// Deleting the admin who installed the voices must not take them from everyone:
// the shared connection moves to another admin first.
func TestTheVoiceConnectionMovesBeforeItsAdminIsDeleted(t *testing.T) {
	ctx := context.Background()
	db, err := dbx.Open(ctx, filepath.Join(t.TempDir(), "neorouter.sqlite3"), dbx.Options{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if err := schema.Ensure(ctx, db.W); err != nil {
		t.Fatal(err)
	}
	for _, user := range []string{"first", "second"} {
		if _, err := db.W.ExecContext(ctx, `INSERT INTO users (id, username, email, password_hash, role)
			VALUES (?, ?, ?, 'x', 'admin')`, user, user, user+"@example.test"); err != nil {
			t.Fatal(err)
		}
	}
	svc, _ := newTestService(t)
	svc.DB = db
	if err := svc.ensureAccountAndSync(ctx, "first"); err != nil {
		t.Fatal(err)
	}
	svc.Extension().AccountDeleting(ctx, "first")
	var owner string
	if err := db.R.QueryRowContext(ctx, `SELECT user_id FROM provider_accounts WHERE id = ?`, AccountID).Scan(&owner); err != nil || owner != "second" {
		t.Fatalf("owner = %q (%v), want second", owner, err)
	}
}
