package pdavoice

import (
	"archive/tar"
	"compress/bzip2"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/NeoLabs-Systems/neolabs-go/ssrf"
)

const (
	// SherpaVersion is the pinned k2-fsa/sherpa-onnx release matching the C ABI
	// structs in sherpa.go and subnautica-voice-sdk's espeak-ng VITS pipeline.
	SherpaVersion = "v1.13.8"
	// SDKCommit is the pinned revision of neooriginal/subnautica-voice-sdk for
	// tokens.txt, espeak-ng-data and the German ONNX model.
	SDKCommit = "87b02def092d05f0611c23e278a55a35267f9e8f"

	englishModelURL    = "https://huggingface.co/Aquaaa123/piper-tts-pda-subnautica/resolve/e163d4a8022202b1e8692a73bfde2c3d94d8b291/pda.onnx"
	englishModelSHA256 = "3673408c1124e69f3a6eb1276f8504186164319b22508990e4a1eb7f552c5921"
	germanModelSHA256  = "05ace285c9e3ea06b6a238e32ec853df6a32eaf33ff87f16eb4cbd4f88864217"

	sdkRawBase = "https://raw.githubusercontent.com/neooriginal/subnautica-voice-sdk/" + SDKCommit + "/"

	downloadStall = 60 * time.Second
)

// VoiceSpec describes one language voice from subnautica-voice-sdk.
type VoiceSpec struct {
	Lang        string
	ModelID     string
	Label       string
	EspeakVoice string
	Language    string
	SizeMB      int
	SampleText  string
	ModelFile   string
	TokensFile  string
	ModelURL    string
	ModelSHA256 string
	TokensURL   string
	EspeakFiles []string
}

// Voices is the ordered list of voices offered by this extension.
var Voices = []VoiceSpec{
	{
		Lang:        "en",
		ModelID:     "pda-en",
		Label:       "Subnautica PDA (English)",
		EspeakVoice: "en-us",
		Language:    "English",
		SizeMB:      63,
		SampleText:  "Welcome aboard, captain. All systems online.",
		ModelFile:   "pda-en.onnx",
		TokensFile:  "en-tokens.txt",
		ModelURL:    englishModelURL,
		ModelSHA256: englishModelSHA256,
		TokensURL:   sdkRawBase + "tokens.txt",
		EspeakFiles: []string{
			"espeak-ng-data/COPYING",
			"espeak-ng-data/en_dict",
			"espeak-ng-data/intonations",
			"espeak-ng-data/lang/gmw/en-US",
			"espeak-ng-data/phondata",
			"espeak-ng-data/phonindex",
			"espeak-ng-data/phontab",
		},
	},
	{
		Lang:        "de",
		ModelID:     "pda-de",
		Label:       "Subnautica PDA (German)",
		EspeakVoice: "de",
		Language:    "German",
		SizeMB:      64,
		SampleText:  "Willkommen an Bord, Captain. Alle Systeme sind online.",
		ModelFile:   "pda-de.onnx",
		TokensFile:  "de-tokens.txt",
		ModelURL:    sdkRawBase + "de/de_pda.onnx",
		ModelSHA256: germanModelSHA256,
		TokensURL:   sdkRawBase + "de/tokens.txt",
		EspeakFiles: []string{
			// Base espeak-ng tables (shared with English) plus the German dictionary.
			"espeak-ng-data/COPYING",
			"espeak-ng-data/intonations",
			"espeak-ng-data/phondata",
			"espeak-ng-data/phonindex",
			"espeak-ng-data/phontab",
			"de/espeak-ng-data/de_dict",
			"de/espeak-ng-data/lang/gmw/de",
		},
	},
}

// VoiceSpecByLang finds a voice spec by language code ("en" or "de").
func VoiceSpecByLang(lang string) (VoiceSpec, bool) {
	for _, v := range Voices {
		if v.Lang == lang {
			return v, true
		}
	}
	return VoiceSpec{}, false
}

// VoiceSpecByModelID finds a voice spec by catalog model id ("pda-en" or "pda-de").
func VoiceSpecByModelID(modelID string) (VoiceSpec, bool) {
	for _, v := range Voices {
		if v.ModelID == modelID {
			return v, true
		}
	}
	return VoiceSpec{}, false
}

// RuntimeDir returns where the sherpa-onnx shared libraries are stored.
func RuntimeDir(baseDir string) string {
	return filepath.Join(baseDir, "runtime", SherpaVersion)
}

// HasRuntime reports whether the sherpa-onnx shared library is available on disk.
func HasRuntime(baseDir string) bool {
	if _, err := os.Stat(filepath.Join(RuntimeDir(baseDir), sherpaLibName())); err == nil {
		return true
	}
	if env := os.Getenv("NEOROUTER_RUNTIME_DIR"); env != "" {
		if _, err := os.Stat(filepath.Join(env, sherpaLibName())); err == nil {
			return true
		}
	}
	return false
}

// VoiceFilesFor returns the expected file paths for a voice under baseDir.
func VoiceFilesFor(baseDir string, spec VoiceSpec) VoiceFiles {
	return VoiceFiles{
		RuntimeDir: RuntimeDir(baseDir),
		Model:      filepath.Join(baseDir, spec.ModelFile),
		Tokens:     filepath.Join(baseDir, spec.TokensFile),
		EspeakDir:  filepath.Join(baseDir, "espeak-ng-data"),
	}
}

// VoiceInstalled reports whether a voice's model, tokens, and every required
// espeak-ng-data file are present on disk.
func VoiceInstalled(baseDir string, spec VoiceSpec) bool {
	files := VoiceFilesFor(baseDir, spec)
	if info, err := os.Stat(files.Model); err != nil || info.Size() == 0 {
		return false
	}
	if info, err := os.Stat(files.Tokens); err != nil || info.Size() == 0 {
		return false
	}
	for _, rel := range spec.EspeakFiles {
		dstRel := strings.TrimPrefix(rel, "de/")
		dst := filepath.Join(baseDir, filepath.FromSlash(dstRel))
		if info, err := os.Stat(dst); err != nil || info.Size() == 0 {
			return false
		}
	}
	return true
}

// RemoveVoiceFiles deletes a voice's ONNX model and tokens file from disk.
func RemoveVoiceFiles(baseDir string, spec VoiceSpec) error {
	files := VoiceFilesFor(baseDir, spec)
	for _, p := range []string{files.Model, files.Tokens} {
		if err := os.Remove(p); err != nil && !os.IsNotExist(err) {
			return err
		}
	}
	return nil
}

func sherpaArchiveName(goos, goarch string) (string, error) {
	switch goos + "/" + goarch {
	case "linux/amd64":
		return fmt.Sprintf("sherpa-onnx-%s-linux-x64-shared.tar.bz2", SherpaVersion), nil
	case "linux/arm64":
		return fmt.Sprintf("sherpa-onnx-%s-linux-aarch64-shared-cpu.tar.bz2", SherpaVersion), nil
	case "darwin/amd64":
		return fmt.Sprintf("sherpa-onnx-%s-osx-x64-shared.tar.bz2", SherpaVersion), nil
	case "darwin/arm64":
		return fmt.Sprintf("sherpa-onnx-%s-osx-arm64-shared.tar.bz2", SherpaVersion), nil
	case "windows/amd64":
		return fmt.Sprintf("sherpa-onnx-%s-win-x64-shared-MD-Release.tar.bz2", SherpaVersion), nil
	case "windows/arm64":
		return fmt.Sprintf("sherpa-onnx-%s-win-arm64-shared-MD-Release.tar.bz2", SherpaVersion), nil
	default:
		return "", fmt.Errorf("pdavoice: unsupported platform %s/%s for sherpa-onnx runtime", goos, goarch)
	}
}

func sherpaArchiveURL(goos, goarch string) (string, error) {
	name, err := sherpaArchiveName(goos, goarch)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("https://github.com/k2-fsa/sherpa-onnx/releases/download/%s/%s", SherpaVersion, name), nil
}

func downloadClient(override *http.Client) *http.Client {
	if override != nil {
		return override
	}
	client := ssrf.NewClient(ssrf.Options{})
	client.Timeout = 0
	return client
}

// EnsureRuntime downloads and extracts the pinned sherpa-onnx shared libraries
// into RuntimeDir(baseDir) if they are not already present.
func EnsureRuntime(ctx context.Context, client *http.Client, baseDir string, progress func(float64)) error {
	if HasRuntime(baseDir) {
		if progress != nil {
			progress(1)
		}
		return nil
	}
	url, err := sherpaArchiveURL(runtime.GOOS, runtime.GOARCH)
	if err != nil {
		return err
	}
	rtDir := RuntimeDir(baseDir)
	if err := os.MkdirAll(rtDir, 0o755); err != nil {
		return fmt.Errorf("pdavoice: create runtime dir: %w", err)
	}
	tmpArchive := filepath.Join(rtDir, "sherpa-onnx.tar.bz2.part")
	defer os.Remove(tmpArchive)

	if err := downloadToFile(ctx, downloadClient(client), url, tmpArchive, func(loaded, total int64) {
		if progress != nil && total > 0 {
			progress(0.85 * float64(loaded) / float64(total))
		}
	}); err != nil {
		return err
	}
	if err := extractSherpaLibs(tmpArchive, rtDir); err != nil {
		return err
	}
	if !HasRuntime(baseDir) {
		return fmt.Errorf("pdavoice: archive did not contain %s", sherpaLibName())
	}
	if progress != nil {
		progress(1)
	}
	return nil
}

func extractSherpaLibs(archivePath, destDir string) error {
	f, err := os.Open(archivePath)
	if err != nil {
		return fmt.Errorf("pdavoice: open runtime archive: %w", err)
	}
	defer f.Close()

	tr := tar.NewReader(bzip2.NewReader(f))
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return fmt.Errorf("pdavoice: read runtime archive: %w", err)
		}
		if hdr.Typeflag != tar.TypeReg && hdr.Typeflag != tar.TypeSymlink {
			continue
		}
		// Only extract shared library files from the archive's lib/ directory.
		clean := path.Clean(hdr.Name)
		parts := strings.Split(clean, "/")
		if len(parts) < 3 || parts[len(parts)-2] != "lib" {
			continue
		}
		base := parts[len(parts)-1]
		if !isSharedLibFile(base) {
			continue
		}
		target := filepath.Join(destDir, base)
		if hdr.Typeflag == tar.TypeSymlink {
			// Skip symlinks pointing outside destDir.
			if strings.Contains(hdr.Linkname, "/") || strings.Contains(hdr.Linkname, "\\") {
				continue
			}
			_ = os.Remove(target)
			if err := os.Symlink(hdr.Linkname, target); err != nil {
				return fmt.Errorf("pdavoice: symlink %s: %w", base, err)
			}
			continue
		}
		data, err := io.ReadAll(io.LimitReader(tr, 250<<20))
		if err != nil {
			return fmt.Errorf("pdavoice: extract %s: %w", base, err)
		}
		if err := writeFileAtomic(target, data); err != nil {
			return err
		}
	}
	return nil
}

func isSharedLibFile(name string) bool {
	return strings.HasSuffix(name, ".so") ||
		strings.Contains(name, ".so.") ||
		strings.HasSuffix(name, ".dylib") ||
		strings.HasSuffix(name, ".dll")
}

// EnsureVoice downloads a voice's espeak-ng data, tokens, and ONNX weights into
// baseDir, appending Piper VITS metadata so sherpa-onnx can load it directly.
func EnsureVoice(ctx context.Context, client *http.Client, baseDir string, spec VoiceSpec, progress func(float64)) error {
	c := downloadClient(client)
	if err := os.MkdirAll(baseDir, 0o755); err != nil {
		return fmt.Errorf("pdavoice: create model dir: %w", err)
	}
	files := VoiceFilesFor(baseDir, spec)

	// 1. Download espeak-ng-data files (~10% of progress).
	for i, rel := range spec.EspeakFiles {
		dstRel := strings.TrimPrefix(rel, "de/")
		dst := filepath.Join(baseDir, filepath.FromSlash(dstRel))
		if info, err := os.Stat(dst); err != nil || info.Size() == 0 {
			if err := downloadToFile(ctx, c, sdkRawBase+rel, dst, nil); err != nil {
				return err
			}
		}
		if progress != nil {
			progress(0.08 * float64(i+1) / float64(len(spec.EspeakFiles)))
		}
	}

	// 2. Download tokens.txt.
	if info, err := os.Stat(files.Tokens); err != nil || info.Size() == 0 {
		if err := downloadToFile(ctx, c, spec.TokensURL, files.Tokens, nil); err != nil {
			return err
		}
	}
	if progress != nil {
		progress(0.10)
	}

	// 3. Download ONNX model, verify checksum (when pinned), and append Piper metadata.
	if info, err := os.Stat(files.Model); err != nil || info.Size() == 0 {
		rawPath := files.Model + ".raw.part"
		defer os.Remove(rawPath)
		if err := downloadToFile(ctx, c, spec.ModelURL, rawPath, func(loaded, total int64) {
			if progress != nil && total > 0 {
				progress(0.10 + 0.88*float64(loaded)/float64(total))
			}
		}); err != nil {
			return err
		}
		raw, err := os.ReadFile(rawPath)
		if err != nil {
			return fmt.Errorf("pdavoice: read downloaded model: %w", err)
		}
		if spec.ModelSHA256 != "" {
			sum := sha256.Sum256(raw)
			if hex.EncodeToString(sum[:]) != spec.ModelSHA256 {
				return fmt.Errorf("pdavoice: checksum mismatch for %s", spec.ModelFile)
			}
		}
		withMeta := append(raw, piperMetadata(spec.Language, spec.EspeakVoice)...)
		if err := writeFileAtomic(files.Model, withMeta); err != nil {
			return err
		}
	}
	if progress != nil {
		progress(1)
	}
	return nil
}

// piperMetadata returns the ONNX metadata_props (ModelProto field 14) that
// sherpa-onnx needs to treat a Piper ONNX model as VITS. Matches
// subnautica-voice-sdk/model.go.
func piperMetadata(language, voice string) []byte {
	kv := map[string]string{
		"model_type":  "vits",
		"comment":     "piper",
		"language":    language,
		"voice":       voice,
		"has_espeak":  "1",
		"n_speakers":  "1",
		"sample_rate": "22050",
	}
	keys := make([]string, 0, len(kv))
	for k := range kv {
		keys = append(keys, k)
	}
	slices.SortFunc(keys, strings.Compare)

	str := func(b []byte, tag byte, s string) []byte {
		return append(binary.AppendUvarint(append(b, tag), uint64(len(s))), s...)
	}
	var out []byte
	for _, k := range keys {
		entry := str(str(nil, 1<<3|2, k), 2<<3|2, kv[k])
		out = str(out, 14<<3|2, string(entry))
	}
	return out
}

func downloadToFile(ctx context.Context, client *http.Client, url, target string, report func(loaded, total int64)) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	stall := time.AfterFunc(downloadStall, cancel)
	defer stall.Stop()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return fmt.Errorf("pdavoice: download %s: %w", url, err)
	}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("pdavoice: download %s: %w", url, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("pdavoice: download %s: HTTP %d", url, resp.StatusCode)
	}
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return fmt.Errorf("pdavoice: create dir: %w", err)
	}
	f, err := os.CreateTemp(filepath.Dir(target), ".part-*")
	if err != nil {
		return fmt.Errorf("pdavoice: create %s: %w", target, err)
	}
	tmp := f.Name()
	total := resp.ContentLength
	var written int64
	buf := make([]byte, 256<<10)
	for {
		n, rerr := resp.Body.Read(buf)
		if n > 0 {
			stall.Reset(downloadStall)
			if _, werr := f.Write(buf[:n]); werr != nil {
				f.Close()
				os.Remove(tmp)
				return fmt.Errorf("pdavoice: write %s: %w", target, werr)
			}
			written += int64(n)
			if report != nil {
				report(written, total)
			}
		}
		if rerr == io.EOF {
			break
		}
		if rerr != nil {
			f.Close()
			os.Remove(tmp)
			return fmt.Errorf("pdavoice: download %s: %w", url, rerr)
		}
	}
	if err := f.Close(); err != nil {
		os.Remove(tmp)
		return fmt.Errorf("pdavoice: close %s: %w", target, err)
	}
	if err := os.Chmod(tmp, 0o644); err != nil {
		os.Remove(tmp)
		return fmt.Errorf("pdavoice: chmod %s: %w", target, err)
	}
	if err := os.Rename(tmp, target); err != nil {
		os.Remove(tmp)
		return fmt.Errorf("pdavoice: rename %s: %w", target, err)
	}
	return nil
}

func writeFileAtomic(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("pdavoice: create dir: %w", err)
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".tmp-*")
	if err != nil {
		return fmt.Errorf("pdavoice: temp file: %w", err)
	}
	defer os.Remove(tmp.Name())
	_, err = tmp.Write(data)
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return fmt.Errorf("pdavoice: write %s: %w", path, err)
	}
	if err := os.Chmod(tmp.Name(), 0o644); err != nil {
		return fmt.Errorf("pdavoice: chmod %s: %w", path, err)
	}
	return os.Rename(tmp.Name(), path)
}
