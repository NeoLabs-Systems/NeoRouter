// Package claudeproxy implements a loopback-only hybrid model proxy for Claude
// Code. Native Claude models pass straight through to Anthropic with the
// caller's own subscription authentication; NeoRouter models route to a
// NeoRouter gateway with a dedicated router key, keeping credentials isolated
// and conversation history compatible across mid-session /model switches.
package claudeproxy

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/NeoLabs-Systems/neolabs-go/cli/envfile"
	"github.com/NeoLabs-Systems/neolabs-go/runtimecfg"
)

const (
	// DefaultPort is the loopback port the Claude Code proxy listens on when
	// NEOROUTER_CLAUDE_PROXY_PORT is unset.
	DefaultPort = 4601
	// DefaultAnthropicURL is the upstream Anthropic API base URL.
	DefaultAnthropicURL = "https://api.anthropic.com"
	// DefaultMaxPickerModels bounds how many models are written to Claude
	// Code's interactive /model picker when syncing from a large catalog.
	DefaultMaxPickerModels = 30
	// PickerMarker identifies modelPicker rows managed by NeoRouter in
	// ~/.claude/settings.json so user-defined rows are never touched.
	PickerMarker = "via NeoRouter"
)

// Environment variable keys stored in claude-proxy.env or passed via env.
const (
	EnvPort            = "NEOROUTER_CLAUDE_PROXY_PORT"
	EnvGatewayURL      = "NEOROUTER_CLAUDE_GATEWAY_URL"
	EnvAPIKey          = "NEOROUTER_CLAUDE_API_KEY"
	EnvAnthropicURL    = "NEOROUTER_CLAUDE_ANTHROPIC_URL"
	EnvPassthroughRE   = "NEOROUTER_CLAUDE_PASSTHROUGH_RE"
	EnvModels          = "NEOROUTER_CLAUDE_MODELS"
	EnvSubagentModel   = "NEOROUTER_CLAUDE_SUBAGENT_MODEL"
	EnvMaxPickerModels = "NEOROUTER_CLAUDE_MAX_PICKER_MODELS"
)

// Config holds the validated configuration of one local Claude Code proxy.
type Config struct {
	Port               int
	GatewayURL         string
	APIKey             string
	AnthropicURL       string
	PassthroughPattern string
	Models             []string
	SubagentModel      string
	MaxPickerModels    int

	passthroughRE *regexp.Regexp
}

// ListenAddr returns the loopback-only TCP address this proxy binds.
func (c Config) ListenAddr() string {
	port := c.Port
	if port <= 0 {
		port = DefaultPort
	}
	return "127.0.0.1:" + strconv.Itoa(port)
}

// ProxyURL returns the loopback HTTP base URL Claude Code connects to.
func (c Config) ProxyURL() string {
	return "http://" + c.ListenAddr()
}

// ValidateReady ensures the configuration has a valid gateway URL and router
// key required to forward NeoRouter requests.
func (c Config) ValidateReady() error {
	if strings.TrimSpace(c.GatewayURL) == "" {
		return errors.New("claudeproxy: NeoRouter gateway URL is required")
	}
	if _, err := normalizeBaseURL(c.GatewayURL, true); err != nil {
		return fmt.Errorf("claudeproxy: invalid gateway URL: %w", err)
	}
	if strings.TrimSpace(c.APIKey) == "" {
		return errors.New("claudeproxy: NeoRouter API key is required")
	}
	if _, err := normalizeBaseURL(c.AnthropicURL, false); err != nil {
		return fmt.Errorf("claudeproxy: invalid Anthropic URL: %w", err)
	}
	return nil
}

// Load reads configuration from filePath (missing files are ignored) with
// process environment overrides from getenv.
func Load(filePath string, getenv func(string) string) (Config, error) {
	if getenv == nil {
		getenv = os.Getenv
	}
	fileValues := map[string]string{}
	if strings.TrimSpace(filePath) != "" {
		loaded, err := envfile.Load(filePath)
		if err != nil {
			return Config{}, fmt.Errorf("claudeproxy: load %s: %w", filePath, err)
		}
		fileValues = loaded
	}
	lookup := func(key string) string {
		if v := strings.TrimSpace(getenv(key)); v != "" {
			return v
		}
		return strings.TrimSpace(fileValues[key])
	}
	return parseConfig(lookup)
}

// Save writes cfg atomically with 0600 permissions to filePath.
func Save(filePath string, cfg Config) error {
	normalized, err := normalizeConfig(cfg)
	if err != nil {
		return err
	}
	if err := runtimecfg.EnsurePrivateDir(filepath.Dir(filePath)); err != nil {
		return fmt.Errorf("claudeproxy: prepare directory: %w", err)
	}
	lines := []string{
		"# NeoRouter Claude Code hybrid proxy configuration",
		fmt.Sprintf("%s=%d", EnvPort, normalized.Port),
	}
	if normalized.GatewayURL != "" {
		lines = append(lines, EnvGatewayURL+"="+quoteIfNeeded(normalized.GatewayURL))
	}
	if normalized.APIKey != "" {
		lines = append(lines, EnvAPIKey+"="+quoteIfNeeded(normalized.APIKey))
	}
	if normalized.AnthropicURL != "" && normalized.AnthropicURL != DefaultAnthropicURL {
		lines = append(lines, EnvAnthropicURL+"="+quoteIfNeeded(normalized.AnthropicURL))
	}
	if normalized.PassthroughPattern != "" {
		lines = append(lines, EnvPassthroughRE+"="+quoteIfNeeded(normalized.PassthroughPattern))
	}
	if len(normalized.Models) > 0 {
		lines = append(lines, EnvModels+"="+quoteIfNeeded(strings.Join(normalized.Models, ",")))
	}
	if normalized.SubagentModel != "" {
		lines = append(lines, EnvSubagentModel+"="+quoteIfNeeded(normalized.SubagentModel))
	}
	if normalized.MaxPickerModels > 0 && normalized.MaxPickerModels != DefaultMaxPickerModels {
		lines = append(lines, fmt.Sprintf("%s=%d", EnvMaxPickerModels, normalized.MaxPickerModels))
	}
	content := strings.Join(lines, "\n") + "\n"
	if err := envfile.WriteAtomic(filePath, []byte(content), 0o600); err != nil {
		return fmt.Errorf("claudeproxy: save %s: %w", filePath, err)
	}
	return nil
}

func parseConfig(lookup func(string) string) (Config, error) {
	cfg := Config{
		Port:               DefaultPort,
		GatewayURL:         lookup(EnvGatewayURL),
		APIKey:             lookup(EnvAPIKey),
		AnthropicURL:       lookup(EnvAnthropicURL),
		PassthroughPattern: lookup(EnvPassthroughRE),
		Models:             splitList(lookup(EnvModels)),
		SubagentModel:      lookup(EnvSubagentModel),
		MaxPickerModels:    DefaultMaxPickerModels,
	}
	if raw := lookup(EnvPort); raw != "" {
		port, err := strconv.Atoi(raw)
		if err != nil || port < 1 || port > 65535 {
			return Config{}, fmt.Errorf("%s must be an integer between 1 and 65535.", EnvPort)
		}
		cfg.Port = port
	}
	if raw := lookup(EnvMaxPickerModels); raw != "" {
		limit, err := strconv.Atoi(raw)
		if err != nil || limit < 1 || limit > 500 {
			return Config{}, fmt.Errorf("%s must be an integer between 1 and 500.", EnvMaxPickerModels)
		}
		cfg.MaxPickerModels = limit
	}
	return normalizeConfig(cfg)
}

func normalizeConfig(cfg Config) (Config, error) {
	if cfg.Port == 0 {
		cfg.Port = DefaultPort
	}
	if cfg.Port < 1 || cfg.Port > 65535 {
		return Config{}, fmt.Errorf("%s must be an integer between 1 and 65535.", EnvPort)
	}
	if cfg.MaxPickerModels <= 0 {
		cfg.MaxPickerModels = DefaultMaxPickerModels
	}
	if strings.TrimSpace(cfg.AnthropicURL) == "" {
		cfg.AnthropicURL = DefaultAnthropicURL
	}
	anthropicURL, err := normalizeBaseURL(cfg.AnthropicURL, false)
	if err != nil {
		return Config{}, fmt.Errorf("invalid Anthropic URL: %w", err)
	}
	cfg.AnthropicURL = anthropicURL
	if strings.TrimSpace(cfg.GatewayURL) != "" {
		gatewayURL, err := normalizeBaseURL(cfg.GatewayURL, true)
		if err != nil {
			return Config{}, fmt.Errorf("invalid NeoRouter URL: %w", err)
		}
		cfg.GatewayURL = gatewayURL
	}
	cfg.APIKey = strings.TrimSpace(cfg.APIKey)
	cfg.PassthroughPattern = strings.TrimSpace(cfg.PassthroughPattern)
	if cfg.PassthroughPattern != "" {
		re, err := regexp.Compile("(?i)" + cfg.PassthroughPattern)
		if err != nil {
			return Config{}, fmt.Errorf("invalid %s regular expression: %w", EnvPassthroughRE, err)
		}
		cfg.passthroughRE = re
	} else {
		cfg.passthroughRE = nil
	}
	cfg.Models = dedupeStrings(cfg.Models)
	cfg.SubagentModel = strings.TrimSpace(cfg.SubagentModel)
	return cfg, nil
}

// NormalizeGatewayURL cleans a user-supplied NeoRouter URL (removing a trailing
// /v1 or slash) and validates its scheme and host.
func NormalizeGatewayURL(raw string) (string, error) {
	return normalizeBaseURL(raw, true)
}

func normalizeBaseURL(raw string, stripV1 bool) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", errors.New("URL is empty")
	}
	parsed, err := url.Parse(trimmed)
	if err != nil || parsed.Host == "" {
		return "", fmt.Errorf("must be an http:// or https:// URL")
	}
	scheme := strings.ToLower(parsed.Scheme)
	if scheme != "http" && scheme != "https" {
		return "", fmt.Errorf("scheme must be http or https")
	}
	if parsed.User != nil || parsed.RawQuery != "" || parsed.Fragment != "" {
		return "", fmt.Errorf("URL must not contain credentials, query parameters or fragments")
	}
	cleanPath := strings.TrimRight(parsed.Path, "/")
	if stripV1 && strings.HasSuffix(cleanPath, "/v1") {
		cleanPath = strings.TrimSuffix(cleanPath, "/v1")
	}
	parsed.Scheme = scheme
	parsed.Path = cleanPath
	parsed.RawPath = ""
	return strings.TrimRight(parsed.String(), "/"), nil
}

func splitList(raw string) []string {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	var out []string
	for _, part := range strings.Split(raw, ",") {
		if v := strings.TrimSpace(part); v != "" {
			out = append(out, v)
		}
	}
	return dedupeStrings(out)
}

func dedupeStrings(items []string) []string {
	if len(items) == 0 {
		return nil
	}
	seen := make(map[string]bool, len(items))
	out := make([]string, 0, len(items))
	for _, item := range items {
		v := strings.TrimSpace(item)
		if v == "" || seen[v] {
			continue
		}
		seen[v] = true
		out = append(out, v)
	}
	return out
}

func quoteIfNeeded(value string) string {
	if strings.ContainsAny(value, " \t#\"'") {
		return strconv.Quote(value)
	}
	return value
}
