package pdavoice

import (
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"unsafe"

	"github.com/NeoLabs-Systems/neorouter/internal/dylib"
	"github.com/ebitengine/purego"
)

// Voice is a loaded offline TTS voice. Implementations must be safe for
// concurrent use.
type Voice interface {
	Synthesize(text string, speed float32) ([]byte, error)
	Close()
}

// VoiceFiles holds the on-disk paths required by sherpa-onnx for one Piper VITS
// voice.
type VoiceFiles struct {
	RuntimeDir string
	Model      string
	Tokens     string
	EspeakDir  string
	Threads    int
}

// ErrClosed is returned when Synthesize is called on a closed voice.
var ErrClosed = errors.New("pdavoice: voice is closed")

// C ABI structs matching k2-fsa/sherpa-onnx v1.13.8 sherpa-onnx/c-api/c-api.h.
type cVitsModelConfig struct {
	model       *byte
	lexicon     *byte
	tokens      *byte
	dataDir     *byte
	noiseScale  float32
	noiseScaleW float32
	lengthScale float32
	dictDir     *byte
}

//lint:ignore U1000 C ABI layout matching sherpa-onnx/c-api/c-api.h
type cMatchaModelConfig struct {
	acousticModel *byte
	vocoder       *byte
	lexicon       *byte
	tokens        *byte
	dataDir       *byte
	noiseScale    float32
	lengthScale   float32
	dictDir       *byte
}

//lint:ignore U1000 C ABI layout matching sherpa-onnx/c-api/c-api.h
type cKokoroModelConfig struct {
	model       *byte
	voices      *byte
	tokens      *byte
	dataDir     *byte
	lengthScale float32
	dictDir     *byte
	lexicon     *byte
	lang        *byte
}

//lint:ignore U1000 C ABI layout matching sherpa-onnx/c-api/c-api.h
type cKittenModelConfig struct {
	model       *byte
	voices      *byte
	tokens      *byte
	dataDir     *byte
	lengthScale float32
}

//lint:ignore U1000 C ABI layout matching sherpa-onnx/c-api/c-api.h
type cZipvoiceModelConfig struct {
	tokens        *byte
	encoder       *byte
	decoder       *byte
	vocoder       *byte
	dataDir       *byte
	lexicon       *byte
	featScale     float32
	tShift        float32
	targetRMS     float32
	guidanceScale float32
}

//lint:ignore U1000 C ABI layout matching sherpa-onnx/c-api/c-api.h
type cPocketModelConfig struct {
	lmFlow                     *byte
	lmMain                     *byte
	encoder                    *byte
	decoder                    *byte
	textConditioner            *byte
	vocabJSON                  *byte
	tokenScoresJSON            *byte
	voiceEmbeddingCacheCapcity int32
}

//lint:ignore U1000 C ABI layout matching sherpa-onnx/c-api/c-api.h
type cSupertonicModelConfig struct {
	durationPredictor *byte
	textEncoder       *byte
	vectorEstimator   *byte
	vocoder           *byte
	ttsJSON           *byte
	unicodeIndexer    *byte
	voiceStyle        *byte
}

type cOfflineTtsModelConfig struct {
	vits       cVitsModelConfig
	numThreads int32
	debug      int32
	provider   *byte
	matcha     cMatchaModelConfig     //lint:ignore U1000 C ABI layout
	kokoro     cKokoroModelConfig     //lint:ignore U1000 C ABI layout
	kitten     cKittenModelConfig     //lint:ignore U1000 C ABI layout
	zipvoice   cZipvoiceModelConfig   //lint:ignore U1000 C ABI layout
	pocket     cPocketModelConfig     //lint:ignore U1000 C ABI layout
	supertonic cSupertonicModelConfig //lint:ignore U1000 C ABI layout
}

type cOfflineTtsConfig struct {
	model           cOfflineTtsModelConfig
	ruleFsts        *byte
	maxNumSentences int32
	ruleFars        *byte
	silenceScale    float32
}

type cGeneratedAudio struct {
	samples    *float32
	n          int32
	sampleRate int32
}

type sherpaAPI struct {
	createOfflineTts              func(cfg *cOfflineTtsConfig) uintptr
	destroyOfflineTts             func(tts uintptr)
	offlineTtsGenerate            func(tts uintptr, text *byte, sid int32, speed float32) *cGeneratedAudio
	destroyOfflineTtsGeneratedAud func(audio *cGeneratedAudio)
}

var (
	sherpaMu     sync.Mutex
	sherpaLoaded *sherpaAPI
	// espeak-ng inside sherpa-onnx keeps process-wide C state that is not
	// thread-safe across multiple OfflineTts instances.
	sherpaExecMu sync.Mutex
)

func sherpaLibName() string {
	switch runtime.GOOS {
	case "darwin":
		return "libsherpa-onnx-c-api.dylib"
	case "windows":
		return "sherpa-onnx-c-api.dll"
	default:
		return "libsherpa-onnx-c-api.so"
	}
}

func sherpaSiblingLibs() []string {
	switch runtime.GOOS {
	case "darwin":
		return []string{"libonnxruntime.dylib"}
	case "windows":
		return []string{"onnxruntime.dll", "sherpa-onnx-cxx-api.dll"}
	default:
		return []string{"libonnxruntime.so"}
	}
}

func loadSherpaAPI(runtimeDir string) (*sherpaAPI, error) {
	sherpaMu.Lock()
	defer sherpaMu.Unlock()
	if sherpaLoaded != nil {
		return sherpaLoaded, nil
	}

	dirs := []string{}
	if runtimeDir != "" {
		dirs = append(dirs, runtimeDir)
	}
	if env := os.Getenv("NEOROUTER_RUNTIME_DIR"); env != "" {
		dirs = append(dirs, env)
	}
	if exe, err := os.Executable(); err == nil {
		dirs = append(dirs, filepath.Dir(exe), filepath.Join(filepath.Dir(exe), "runtime"))
	}

	name := sherpaLibName()
	var handle uintptr
	var lastErr error
	for _, dir := range dirs {
		candidate := filepath.Join(dir, name)
		if _, err := os.Stat(candidate); err != nil {
			continue
		}
		// Preload sibling libraries (such as onnxruntime) from the same folder
		// so the OS loader resolves our pinned version instead of a system one.
		for _, sib := range sherpaSiblingLibs() {
			sibPath := filepath.Join(dir, sib)
			if _, err := os.Stat(sibPath); err == nil {
				_, _ = dylib.Open(sibPath)
			}
		}
		opened, err := dylib.Open(candidate)
		if err != nil {
			lastErr = err
			continue
		}
		handle = opened
		break
	}
	if handle == 0 {
		opened, err := dylib.Open(name)
		if err != nil {
			if lastErr != nil {
				return nil, fmt.Errorf("pdavoice: open %s: %w", name, lastErr)
			}
			return nil, fmt.Errorf("pdavoice: sherpa-onnx runtime library %s not found: %w", name, err)
		}
		handle = opened
	}

	api := &sherpaAPI{}
	purego.RegisterLibFunc(&api.createOfflineTts, handle, "SherpaOnnxCreateOfflineTts")
	purego.RegisterLibFunc(&api.destroyOfflineTts, handle, "SherpaOnnxDestroyOfflineTts")
	purego.RegisterLibFunc(&api.offlineTtsGenerate, handle, "SherpaOnnxOfflineTtsGenerate")
	purego.RegisterLibFunc(&api.destroyOfflineTtsGeneratedAud, handle, "SherpaOnnxDestroyOfflineTtsGeneratedAudio")
	sherpaLoaded = api
	return api, nil
}

type sherpaVoice struct {
	mu  sync.Mutex
	api *sherpaAPI
	tts uintptr
}

// LoadSherpaVoice loads a Piper VITS voice using sherpa-onnx via purego.
func LoadSherpaVoice(files VoiceFiles) (Voice, error) {
	api, err := loadSherpaAPI(files.RuntimeDir)
	if err != nil {
		return nil, err
	}
	threads := files.Threads
	if threads <= 0 {
		threads = min(4, runtime.NumCPU())
	}

	modelC := cString(files.Model)
	tokensC := cString(files.Tokens)
	espeakC := cString(files.EspeakDir)
	providerC := cString("cpu")
	emptyC := cString("")

	cfg := cOfflineTtsConfig{
		model: cOfflineTtsModelConfig{
			vits: cVitsModelConfig{
				model:       &modelC[0],
				lexicon:     &emptyC[0],
				tokens:      &tokensC[0],
				dataDir:     &espeakC[0],
				noiseScale:  0.667,
				noiseScaleW: 0.8,
				lengthScale: 1.0,
				dictDir:     &emptyC[0],
			},
			numThreads: int32(threads),
			debug:      0,
			provider:   &providerC[0],
		},
		ruleFsts:        &emptyC[0],
		maxNumSentences: 1,
		ruleFars:        &emptyC[0],
		silenceScale:    0.2,
	}

	sherpaExecMu.Lock()
	tts := api.createOfflineTts(&cfg)
	sherpaExecMu.Unlock()
	runtime.KeepAlive(modelC)
	runtime.KeepAlive(tokensC)
	runtime.KeepAlive(espeakC)
	runtime.KeepAlive(providerC)
	runtime.KeepAlive(emptyC)
	runtime.KeepAlive(&cfg)

	if tts == 0 {
		return nil, errors.New("pdavoice: sherpa-onnx could not load the voice model")
	}
	return &sherpaVoice{api: api, tts: tts}, nil
}

func (v *sherpaVoice) Synthesize(text string, speed float32) ([]byte, error) {
	if strings.TrimSpace(text) == "" {
		return nil, errors.New("pdavoice: text is empty")
	}
	if speed <= 0 {
		speed = 1.0
	}
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.tts == 0 {
		return nil, ErrClosed
	}

	textC := cString(text)
	sherpaExecMu.Lock()
	audio := v.api.offlineTtsGenerate(v.tts, &textC[0], 0, speed)
	if audio == nil {
		sherpaExecMu.Unlock()
		runtime.KeepAlive(textC)
		return nil, errors.New("pdavoice: speech generation failed")
	}
	var wav []byte
	var genErr error
	if audio.n <= 0 || audio.samples == nil || audio.sampleRate <= 0 {
		genErr = errors.New("pdavoice: no audio was produced")
	} else {
		samples := unsafe.Slice(audio.samples, int(audio.n))
		wav = encodeWAV(samples, int(audio.sampleRate))
	}
	v.api.destroyOfflineTtsGeneratedAud(audio)
	sherpaExecMu.Unlock()
	runtime.KeepAlive(textC)
	if genErr != nil {
		return nil, genErr
	}
	return wav, nil
}

func (v *sherpaVoice) Close() {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.tts != 0 {
		sherpaExecMu.Lock()
		v.api.destroyOfflineTts(v.tts)
		sherpaExecMu.Unlock()
		v.tts = 0
	}
}

func cString(s string) []byte {
	b := make([]byte, len(s)+1)
	copy(b, s)
	return b
}

// encodeWAV returns mono float32 samples in [-1, 1] as a 16-bit PCM WAV file.
func encodeWAV(samples []float32, sampleRate int) []byte {
	n := uint32(2 * len(samples))
	le := binary.LittleEndian
	b := make([]byte, 0, 44+n)
	b = append(b, "RIFF"...)
	b = le.AppendUint32(b, 36+n)
	b = append(b, "WAVEfmt "...)
	b = le.AppendUint32(b, 16)
	b = le.AppendUint16(b, 1) // PCM
	b = le.AppendUint16(b, 1) // mono
	b = le.AppendUint32(b, uint32(sampleRate))
	b = le.AppendUint32(b, uint32(2*sampleRate))
	b = le.AppendUint16(b, 2)
	b = le.AppendUint16(b, 16)
	b = append(b, "data"...)
	b = le.AppendUint32(b, n)
	for _, s := range samples {
		b = le.AppendUint16(b, uint16(int16(max(-1, min(1, s))*32767)))
	}
	return b
}
