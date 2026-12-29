package claudeproxy

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"
)

const (
	catalogCacheTTL      = 30 * time.Second
	catalogFetchTimeout  = 8 * time.Second
	maxCatalogBodyBytes  = 4 << 20
	anthropicAPIVersion  = "2023-06-01"
	defaultCreatedAtTime = "2026-01-01T00:00:00Z"
)

// CatalogModel describes one chat model or routing entry advertised by NeoRouter.
type CatalogModel struct {
	ID            string
	Name          string
	OwnedBy       string
	ContextLength int
	MaxOutput     int
	SupportsTools *bool
	Auto          bool
	KeyDefault    bool
	Group         string
	Free          bool
	Plan          bool
}

// AnthropicModelItem is one entry in Anthropic's GET /v1/models response.
type AnthropicModelItem struct {
	Type           string `json:"type"`
	ID             string `json:"id"`
	DisplayName    string `json:"display_name"`
	CreatedAt      string `json:"created_at"`
	MaxInputTokens int    `json:"max_input_tokens,omitempty"`
	MaxTokens      int    `json:"max_tokens,omitempty"`
}

// AnthropicModelList is Anthropic's GET /v1/models envelope.
type AnthropicModelList struct {
	Data    []AnthropicModelItem `json:"data"`
	HasMore bool                 `json:"has_more"`
	FirstID any                  `json:"first_id"`
	LastID  any                  `json:"last_id"`
}

// PickerOption is one row of Claude Code's ~/.claude/settings.json modelPicker.options.
type PickerOption struct {
	Model       string `json:"model"`
	Label       string `json:"label"`
	Description string `json:"description"`
	BehavesAs   string `json:"behavesAs"`
}

type catalogCache struct {
	mu        sync.Mutex
	items     []CatalogModel
	expiresAt time.Time
}

func (c *catalogCache) get(now time.Time) ([]CatalogModel, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.items) > 0 && now.Before(c.expiresAt) {
		out := make([]CatalogModel, len(c.items))
		copy(out, c.items)
		return out, true
	}
	return nil, false
}

func (c *catalogCache) stale() []CatalogModel {
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.items) == 0 {
		return nil
	}
	out := make([]CatalogModel, len(c.items))
	copy(out, c.items)
	return out
}

func (c *catalogCache) set(items []CatalogModel, now time.Time) {
	c.mu.Lock()
	defer c.mu.Unlock()
	copied := make([]CatalogModel, len(items))
	copy(copied, items)
	c.items = copied
	c.expiresAt = now.Add(catalogCacheTTL)
}

func (c *catalogCache) count() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.items)
}

func (c *catalogCache) invalidate() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.expiresAt = time.Time{}
}

// FetchCatalog queries NeoRouter's GET /v1/models endpoint using the configured
// NeoRouter router key (never Anthropic credentials).
func FetchCatalog(ctx context.Context, client *http.Client, gatewayURL, apiKey string) ([]CatalogModel, error) {
	base, err := normalizeBaseURL(gatewayURL, true)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(apiKey) == "" {
		return nil, fmt.Errorf("NeoRouter API key is missing")
	}
	if client == nil {
		client = &http.Client{Timeout: catalogFetchTimeout}
	}
	reqCtx, cancel := context.WithTimeout(ctx, catalogFetchTimeout)
	defer cancel()

	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, base+"/v1/models", nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+strings.TrimSpace(apiKey))
	req.Header.Set("Accept", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxCatalogBodyBytes))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GET %s/v1/models returned %d", base, resp.StatusCode)
	}
	return parseCatalogResponse(body)
}

func parseCatalogResponse(raw []byte) ([]CatalogModel, error) {
	var envelope struct {
		Data []struct {
			ID            string `json:"id"`
			Name          string `json:"name"`
			DisplayName   string `json:"display_name"`
			OwnedBy       string `json:"owned_by"`
			ContextLength int    `json:"context_length"`
			MaxOutput     int    `json:"max_output_tokens"`
			SupportsTools *bool  `json:"supports_tools"`
			NeoRouter     *struct {
				Auto         bool   `json:"auto"`
				KeyDefault   bool   `json:"keyDefault"`
				RoutingGroup string `json:"routingGroup"`
				Free         bool   `json:"free"`
				Plan         bool   `json:"plan"`
				Tools        *bool  `json:"tools"`
			} `json:"neorouter"`
		} `json:"data"`
	}
	if err := json.Unmarshal(raw, &envelope); err != nil {
		return nil, err
	}
	out := make([]CatalogModel, 0, len(envelope.Data))
	seen := make(map[string]bool, len(envelope.Data))
	for _, item := range envelope.Data {
		id := strings.TrimSpace(item.ID)
		if id == "" || seen[id] {
			continue
		}
		seen[id] = true
		name := strings.TrimSpace(item.Name)
		if name == "" {
			name = strings.TrimSpace(item.DisplayName)
		}
		if name == "" {
			name = id
		}
		tools := item.SupportsTools
		var isAuto, keyDefault, free, plan bool
		var group string
		if item.NeoRouter != nil {
			isAuto = item.NeoRouter.Auto
			keyDefault = item.NeoRouter.KeyDefault
			group = item.NeoRouter.RoutingGroup
			free = item.NeoRouter.Free
			plan = item.NeoRouter.Plan
			if tools == nil && item.NeoRouter.Tools != nil {
				tools = item.NeoRouter.Tools
			}
		}
		out = append(out, CatalogModel{
			ID:            id,
			Name:          name,
			OwnedBy:       strings.TrimSpace(item.OwnedBy),
			ContextLength: item.ContextLength,
			MaxOutput:     item.MaxOutput,
			SupportsTools: tools,
			Auto:          isAuto,
			KeyDefault:    keyDefault,
			Group:         group,
			Free:          free,
			Plan:          plan,
		})
	}
	return out, nil
}

// BuildAnthropicModelList merges native Anthropic models (when available),
// NeoRouter catalog models, configured pinned models, and unambiguous short
// aliases into Anthropic's GET /v1/models shape.
func BuildAnthropicModelList(cfg Config, catalog []CatalogModel, upstream []AnthropicModelItem) AnthropicModelList {
	var items []AnthropicModelItem
	seen := map[string]bool{}
	add := func(item AnthropicModelItem) {
		id := strings.TrimSpace(item.ID)
		if id == "" || seen[id] {
			return
		}
		seen[id] = true
		if item.Type == "" {
			item.Type = "model"
		}
		if item.DisplayName == "" {
			item.DisplayName = id
		}
		if item.CreatedAt == "" {
			item.CreatedAt = defaultCreatedAtTime
		}
		items = append(items, item)
	}

	for _, item := range upstream {
		add(item)
	}
	for _, pinned := range cfg.Models {
		add(AnthropicModelItem{ID: pinned, DisplayName: pinned})
	}
	if len(catalog) == 0 {
		add(AnthropicModelItem{ID: "auto", DisplayName: "NeoRouter Auto"})
	}
	for _, entry := range catalog {
		add(AnthropicModelItem{
			ID:             entry.ID,
			DisplayName:    entry.Name,
			MaxInputTokens: entry.ContextLength,
			MaxTokens:      entry.MaxOutput,
		})
	}
	// Advertise unambiguous bare model names alongside provider/model IDs so
	// `claude --model qwen-coder` and subagents validate cleanly.
	shortCounts := map[string]int{}
	for _, entry := range catalog {
		if entry.Auto || entry.Group != "" {
			continue
		}
		if _, tail, ok := strings.Cut(entry.ID, "/"); ok && tail != "" && !strings.Contains(tail, "/") {
			shortCounts[strings.ToLower(tail)]++
		}
	}
	for _, entry := range catalog {
		if entry.Auto || entry.Group != "" {
			continue
		}
		_, tail, ok := strings.Cut(entry.ID, "/")
		if !ok || tail == "" || strings.Contains(tail, "/") {
			continue
		}
		lower := strings.ToLower(tail)
		if isNativeClaudeName(lower) || shortCounts[lower] != 1 {
			continue
		}
		add(AnthropicModelItem{
			ID:             tail,
			DisplayName:    entry.Name,
			MaxInputTokens: entry.ContextLength,
			MaxTokens:      entry.MaxOutput,
		})
	}

	var firstID, lastID any
	if len(items) > 0 {
		firstID = items[0].ID
		lastID = items[len(items)-1].ID
	}
	return AnthropicModelList{
		Data:    items,
		HasMore: false,
		FirstID: firstID,
		LastID:  lastID,
	}
}

// SelectPickerOptions builds the rows written to Claude Code's /model picker.
// If cfg.Models is explicitly set, only those models are included; otherwise
// NeoRouter's default auto route, routing groups, local/plan models and
// tool-capable models are selected up to cfg.MaxPickerModels.
func SelectPickerOptions(cfg Config, catalog []CatalogModel) []PickerOption {
	limit := cfg.MaxPickerModels
	if limit <= 0 {
		limit = DefaultMaxPickerModels
	}
	byID := make(map[string]CatalogModel, len(catalog))
	for _, entry := range catalog {
		byID[entry.ID] = entry
	}

	var out []PickerOption
	seen := map[string]bool{}
	push := func(id, label string) {
		if id == "" || seen[id] || len(out) >= limit {
			return
		}
		seen[id] = true
		if label == "" {
			label = id + " (NeoRouter)"
		} else if !strings.Contains(strings.ToLower(label), "neorouter") {
			label = label + " · NeoRouter"
		}
		out = append(out, PickerOption{
			Model:       id,
			Label:       label,
			Description: PickerMarker,
			BehavesAs:   "sonnet",
		})
	}

	if len(cfg.Models) > 0 {
		for _, id := range cfg.Models {
			if entry, ok := byID[id]; ok {
				push(entry.ID, entry.Name)
			} else {
				push(id, id)
			}
		}
		return out
	}

	if len(catalog) == 0 {
		push("auto", "NeoRouter Auto")
		return out
	}

	// 1. Primary auto route, pool auto tiers and key routing groups (pool:*).
	for _, entry := range catalog {
		if entry.ID == "auto" || entry.ID == "auto-free-pool" || entry.ID == "auto-pool" || entry.KeyDefault || entry.Group != "" {
			push(entry.ID, entry.Name)
		}
	}
	// 2. Preset auto profiles (auto:fast, auto:best, auto:cheap, ...), skipping
	// combinatorial auto-free:* / auto-paid:* / auto-free-pool:* variants to
	// keep /model tidy.
	for _, entry := range catalog {
		if entry.Auto && strings.HasPrefix(entry.ID, "auto:") {
			push(entry.ID, entry.Name)
		}
	}
	// 3. Tool-capable concrete models: local & subscription plan models first,
	// then remaining catalog entries.
	toolCapable := func(entry CatalogModel) bool {
		return !entry.Auto && entry.Group == "" && (entry.SupportsTools == nil || *entry.SupportsTools)
	}
	isLocalProvider := func(ownedBy string) bool {
		switch strings.ToLower(ownedBy) {
		case "neorouter-local", "neorouter_local", "ollama", "lmstudio", "vllm", "llamacpp", "llama-cpp", "jan", "localai":
			return true
		}
		return false
	}
	for _, entry := range catalog {
		if toolCapable(entry) && (isLocalProvider(entry.OwnedBy) || entry.Plan) {
			push(entry.ID, entry.Name)
		}
	}
	for _, entry := range catalog {
		if toolCapable(entry) {
			push(entry.ID, entry.Name)
		}
	}
	if len(out) == 0 {
		push("auto", "NeoRouter Auto")
	}
	return out
}
