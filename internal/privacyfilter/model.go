// Package privacyfilter is the local privacy filter extension: a model running on
// this server that finds names, addresses, account numbers and other private
// values, for the privacy shield (internal/processing) to hide.
//
// It is OpenAI's open privacy filter (openai/privacy-filter, Apache 2.0), a
// small token classifier, so no provider ever sees the raw text. An admin makes
// the extension available; the weights then download in the background, load on
// first use and unload again after a while without requests.
package privacyfilter

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/NeoLabs-Systems/neorouter/internal/config"
	"github.com/NeoLabs-Systems/neorouter/internal/processing"
)

const (
	// PrivacyModelID is the model the filter downloads.
	PrivacyModelID = "openai/privacy-filter"
	// PrivacyModelDType is the quantisation of the ONNX weights.
	PrivacyModelDType = "q4"
	// PrivacyModelMemoryMB is roughly what it takes while loaded.
	PrivacyModelMemoryMB = 2048
	// PrivacyModelMaxChars is how much of a text the model reads.
	PrivacyModelMaxChars = 20000
	// PrivacyModelMinScore drops low-confidence spans.
	PrivacyModelMinScore = 0.5
	// PrivacyModelIdle is how long the model may sit unused before it is unloaded.
	PrivacyModelIdle = 15 * time.Minute
)

// CategoryOf maps the model's labels to the shield's categories.
var CategoryOf = map[string]string{
	"private_person":  "person",
	"private_address": "address",
	"private_email":   "email",
	"private_phone":   "phone",
	"account_number":  "id",
	"private_date":    "birthdate",
	"secret":          "secret",
}

// RawEntity is one span as the model returns it, before CATEGORY_OF, MIN_SCORE and
// tidy() are applied. It is what a fake pipeline produces in tests.
type RawEntity struct {
	EntityGroup string  `json:"entity_group"`
	Entity      string  `json:"entity"`
	Word        string  `json:"word"`
	Score       float64 `json:"score"`
}

// Pipeline is a loaded token-classification model.
type Pipeline interface {
	// Classify runs the model over one text.
	Classify(ctx context.Context, text string) ([]RawEntity, error)
	// Dispose frees the model's memory.
	Dispose() error
}

// Loader loads the pipeline. progress reports the download fraction (0..1).
// Tests swap the loader out with SetLoader.
type Loader func(ctx context.Context, progress func(fraction float64)) (Pipeline, error)

// Model is the on-server privacy filter and its lifecycle.
type Model struct {
	Cfg func() config.Config
	Log *slog.Logger
	// On reports whether the server offers the filter to anyone, Allowed
	// whether one person may use it (the extension registry answers both).
	On      func(ctx context.Context) bool
	Allowed func(ctx context.Context, userID string) bool
	// Idle overrides PrivacyModelIdle (tests).
	Idle time.Duration
	// Load overrides how the pipeline is loaded (tests swap in a fake).
	Load Loader

	mu       sync.Mutex
	status   string
	progress *float64
	errText  *string
	pipe     Pipeline
	loading  chan struct{}
	idle     *time.Timer
	// off is set while the filter is switched off, so a load that is still
	// running cannot bring it back.
	off bool
}

// New builds the filter in its starting state ("off").
func New(cfg func() config.Config, log *slog.Logger) *Model {
	return &Model{Cfg: cfg, Log: log, status: "off"}
}

func (m *Model) log() *slog.Logger {
	if m.Log != nil {
		return m.Log
	}
	return slog.Default()
}

func (m *Model) idleTimeout() time.Duration {
	if m.Idle > 0 {
		return m.Idle
	}
	return PrivacyModelIdle
}

// CacheDir is where the weights live: DATA_DIR/models.
func (m *Model) CacheDir() string {
	if m.Cfg == nil {
		return filepath.Join("models")
	}
	cfg := m.Cfg()
	if cfg.Paths.Data == "" {
		return "models"
	}
	return filepath.Join(cfg.Paths.Data, "models")
}

// ModelDir is the directory of the downloaded model.
func (m *Model) ModelDir() string {
	parts := append([]string{m.CacheDir()}, strings.Split(PrivacyModelID, "/")...)
	return filepath.Join(parts...)
}

// Enabled reports whether the server offers the filter.
func (m *Model) Enabled(ctx context.Context) bool {
	return m.On != nil && m.On(ctx)
}

// Available reports whether userID's requests may be read by the filter.
func (m *Model) Available(ctx context.Context, userID string) bool {
	return m.Allowed != nil && m.Allowed(ctx, userID)
}

// Status is the state the shield's page shows userID.
func (m *Model) Status(ctx context.Context, userID string) processing.FilterStatus {
	available := m.Available(ctx, userID)
	m.mu.Lock()
	defer m.mu.Unlock()
	return processing.FilterStatus{
		Enabled:  available,
		Model:    PrivacyModelID,
		MemoryMB: PrivacyModelMemoryMB,
		Status:   m.status,
		Progress: m.progress,
		Error:    m.errText,
	}
}

// Sync follows the extension's availability: on starts the download right away,
// so the first request does not wait; off frees the model.
func (m *Model) Sync(ctx context.Context) {
	if !m.Enabled(ctx) {
		m.unload("off")
		return
	}
	m.mu.Lock()
	m.off = false
	loaded := m.pipe != nil
	if m.loading != nil {
		m.status = "loading"
	}
	m.mu.Unlock()
	if !loaded {
		m.loadInBackground(ctx)
	}
}

// Resume is the start-up step: finish a download that was cut short, otherwise
// load on first use.
func (m *Model) Resume(ctx context.Context) {
	if !m.Enabled(ctx) {
		return
	}
	m.mu.Lock()
	m.status = "idle"
	m.mu.Unlock()
	data := filepath.Join(m.ModelDir(), "onnx", "model_"+PrivacyModelDType+".onnx_data")
	if _, err := os.Stat(data); err != nil {
		m.loadInBackground(ctx)
	}
}

// Close frees the model.
func (m *Model) Close() { m.unload("off") }

func (m *Model) loadInBackground(ctx context.Context) {
	go func() {
		if _, err := m.load(context.WithoutCancel(ctx)); err != nil {
			m.log().Warn("Privacy filter could not load", "error", err)
		}
	}()
}

// load downloads (the first time) and loads the model; one load at a time.
func (m *Model) load(ctx context.Context) (Pipeline, error) {
	m.mu.Lock()
	if m.off {
		m.mu.Unlock()
		return nil, ErrPrivacyLoad
	}
	if m.pipe != nil {
		pipe := m.pipe
		m.mu.Unlock()
		return pipe, nil
	}
	if m.loading != nil {
		wait := m.loading
		m.mu.Unlock()
		select {
		case <-wait:
		case <-ctx.Done():
			return nil, ctx.Err()
		}
		m.mu.Lock()
		pipe := m.pipe
		m.mu.Unlock()
		if pipe == nil {
			return nil, ErrPrivacyLoad
		}
		return pipe, nil
	}
	done := make(chan struct{})
	m.loading = done
	m.status = "loading"
	m.errText = nil
	m.progress = nil
	loader := m.Load
	m.mu.Unlock()

	if loader == nil {
		if err := os.MkdirAll(m.CacheDir(), 0o755); err != nil {
			m.finishLoad(nil, err, done)
			return nil, err
		}
		loader = m.defaultLoader()
	}
	pipe, err := loader(ctx, func(fraction float64) {
		m.mu.Lock()
		if !m.off {
			m.status = "downloading"
			value := fraction
			m.progress = &value
		}
		m.mu.Unlock()
	})
	if !m.finishLoad(pipe, err, done) {
		return nil, ErrPrivacyLoad
	}
	if err != nil {
		return nil, err
	}
	return pipe, nil
}

// ErrPrivacyLoad is returned when a concurrent load failed and nothing is loaded.
var ErrPrivacyLoad = errors.New("privacy filter: not loaded")

// finishLoad records how a load ended. It reports false when the filter was
// switched off meanwhile: the result is dropped and the model freed.
func (m *Model) finishLoad(pipe Pipeline, err error, done chan struct{}) bool {
	m.mu.Lock()
	if m.off {
		m.loading = nil
		close(done)
		m.mu.Unlock()
		if err == nil && pipe != nil {
			if derr := pipe.Dispose(); derr != nil {
				m.log().Debug("Privacy filter dispose", "error", derr)
			}
		}
		return false
	}
	if err != nil {
		m.status = "error"
		message := err.Error()
		m.errText = &message
		m.progress = nil
	} else {
		m.pipe = pipe
		m.status = "ready"
		m.progress = nil
	}
	m.loading = nil
	close(done)
	m.mu.Unlock()
	if err != nil {
		m.log().Warn("Privacy filter could not load", "error", err)
		return true
	}
	m.log().Info("Privacy filter loaded")
	m.touch()
	return true
}

// unload frees the model and leaves the filter in the given state.
func (m *Model) unload(status string) {
	m.mu.Lock()
	if m.idle != nil {
		m.idle.Stop()
		m.idle = nil
	}
	pipe := m.pipe
	m.pipe = nil
	m.status = status
	m.progress = nil
	if status == "off" {
		m.off = true
		m.errText = nil
	}
	m.mu.Unlock()
	if pipe != nil {
		if err := pipe.Dispose(); err != nil {
			m.log().Debug("Privacy filter dispose", "error", err)
		}
	}
}

// touch restarts the idle timer that frees the model.
func (m *Model) touch() {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.idle != nil {
		m.idle.Stop()
	}
	m.idle = time.AfterFunc(m.idleTimeout(), func() {
		m.mu.Lock()
		loaded := m.pipe
		m.pipe = nil
		if !m.off {
			m.status = "idle"
		} else {
			m.status = "off"
		}
		m.idle = nil
		m.mu.Unlock()
		if loaded != nil {
			if err := loaded.Dispose(); err != nil {
				m.log().Debug("Privacy filter dispose", "error", err)
			}
		}
		m.log().Info("Privacy filter unloaded after idling")
	})
}

// Detect is the private values in text, as {text, category} with exact
// substrings; nil when the filter is off.
func (m *Model) Detect(ctx context.Context, text string) ([]processing.Entity, error) {
	if !m.Enabled(ctx) {
		return nil, nil
	}
	pipe, err := m.load(ctx)
	if err != nil {
		return nil, err
	}
	m.touch()
	input := clipRunes(text, PrivacyModelMaxChars)
	raw, err := pipe.Classify(ctx, input)
	if err != nil {
		return nil, err
	}
	items := []processing.Entity{}
	for _, span := range raw {
		label := span.EntityGroup
		if label == "" {
			label = span.Entity
		}
		label = entityPrefixPattern.ReplaceAllString(label, "")
		category, ok := CategoryOf[label]
		if !ok || span.Score < PrivacyModelMinScore {
			continue
		}
		value := tidy(input, strings.TrimSpace(span.Word), category)
		if value != "" && len([]rune(value)) >= 2 {
			items = append(items, processing.Entity{Text: value, Category: category})
		}
	}
	return items, nil
}

var entityPrefixPattern = regexp.MustCompile(`^[BIES]-`)

// isPrivacyWord is [\p{L}\p{N}_] for one rune.
func isPrivacyWord(r rune) bool {
	return r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r)
}

var (
	// privacyDigits requires a digit, so "last month" is not a date.
	privacyDigits = regexp.MustCompile(`\d`)
	// privacyIPv4 is an IP address, which the IP rule names properly.
	privacyIPv4 = regexp.MustCompile(`\b\d{1,3}(\.\d{1,3}){3}\b`)
)

// Tidy widens a model span to whole words and applies the date rules.
//
// Spans follow tokens, which can stop inside a word ("…, IB" of "IBAN", "xK2" of
// "9xK2"): widen them to whole words. A date must hold a digit, so "last month"
// is not a date, and words without digits around one are dropped.
//
// Two lookarounds would be natural here, which Go's RE2 engine does not have:
//
//	text.replace(/^(?:[^\d\s]+\s+)+(?=\S*\d)/u, '')
//	text.replace(/(?<=\d\S*)(?:\s+[^\d\s]+)+$/u, '')
//
// The lookahead at the end of the first pattern is a condition on where the
// leading words may stop; requiring that a digit is still ahead is the same as
// demanding that the remaining text holds a digit, so the condition is checked on
// the remainder. The trailing lookbehind says "the last whitespace-separated run
// follows a piece of text that starts with a digit"; the first rune of that piece
// is what the lookbehind reaches back to, so the rule is applied from the end of
// the last digit run instead. Both cases are covered by the tests.
func tidy(input, value, category string) string {
	start := strings.Index(input, value)
	if start < 0 {
		return ""
	}
	end := start + len(value)
	for start > 0 {
		previous, previousSize := utf8.DecodeLastRuneInString(input[:start])
		current, _ := utf8.DecodeRuneInString(input[start:])
		if !isPrivacyWord(previous) || !isPrivacyWord(current) {
			break
		}
		start -= previousSize
	}
	for end < len(input) {
		current, currentSize := utf8.DecodeRuneInString(input[end:])
		previous, _ := utf8.DecodeLastRuneInString(input[:end])
		if !isPrivacyWord(current) || !isPrivacyWord(previous) {
			break
		}
		end += currentSize
	}
	text := input[start:end]
	if category == "birthdate" {
		if !privacyDigits.MatchString(text) || privacyIPv4.MatchString(text) {
			return ""
		}
		text = trimLeadingWords(text)
		text = trimTrailingWords(text)
	}
	return text
}

// trimLeadingWords is /^(?:[^\d\s]+\s+)+(?=\S*\d)/: drop the leading words and
// their spacing, but only when the token that follows them holds a digit. The
// lookahead can only look into that one token (\S* stops at a space), and a
// stripped word can never hold a digit itself, so backtracking cannot help: the
// strip either happens for every leading word or for none.
func trimLeadingWords(text string) string {
	runes := []rune(text)
	position := 0
	for {
		end := position
		for end < len(runes) && !isDigitRune(runes[end]) && !processing.IsJSSpace(runes[end]) {
			end++
		}
		if end == position {
			break
		}
		spacing := end
		for spacing < len(runes) && processing.IsJSSpace(runes[spacing]) {
			spacing++
		}
		if spacing == end {
			break
		}
		position = spacing
	}
	if position == 0 || !tokenHasDigit(runes[position:]) {
		return text
	}
	return string(runes[position:])
}

// trimTrailingWords is /(?<=\d\S*)(?:\s+[^\d\s]+)+$/: drop the trailing words and
// their spacing, but only when the token in front of them holds a digit.
func trimTrailingWords(text string) string {
	runes := []rune(text)
	position := len(runes)
	for {
		start := position
		for start > 0 && !isDigitRune(runes[start-1]) && !processing.IsJSSpace(runes[start-1]) {
			start--
		}
		if start == position {
			break
		}
		spacing := start
		for spacing > 0 && processing.IsJSSpace(runes[spacing-1]) {
			spacing--
		}
		if spacing == start {
			break
		}
		position = spacing
	}
	if position == len(runes) || !tokenHasDigitBefore(runes[:position]) {
		return text
	}
	return string(runes[:position])
}

// tokenHasDigit reports whether the first token of runes holds a digit.
func tokenHasDigit(runes []rune) bool {
	for _, r := range runes {
		if processing.IsJSSpace(r) {
			return false
		}
		if isDigitRune(r) {
			return true
		}
	}
	return false
}

// tokenHasDigitBefore reports whether the last token of runes holds a digit.
func tokenHasDigitBefore(runes []rune) bool {
	for index := len(runes) - 1; index >= 0; index-- {
		if processing.IsJSSpace(runes[index]) {
			return false
		}
		if isDigitRune(runes[index]) {
			return true
		}
	}
	return false
}

func isDigitRune(r rune) bool { return r >= '0' && r <= '9' }

// clipRunes truncates text to n runes.
func clipRunes(text string, n int) string {
	runes := []rune(text)
	if len(runes) <= n {
		return text
	}
	return string(runes[:n])
}

// SetLoader replaces how the model is loaded and forgets what is loaded; the
// tests use it with a fake pipeline.
func (m *Model) SetLoader(loader Loader) {
	m.mu.Lock()
	if m.idle != nil {
		m.idle.Stop()
		m.idle = nil
	}
	m.pipe = nil
	m.loading = nil
	m.status = "off"
	m.off = false
	m.progress = nil
	m.errText = nil
	m.Load = loader
	m.mu.Unlock()
}

// defaultLoader is the real ONNX loader (onnx.go).
func (m *Model) defaultLoader() Loader { return m.loadONNX }
