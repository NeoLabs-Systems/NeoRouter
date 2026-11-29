package claudeproxy

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

const (
	envBaseURLKey       = "ANTHROPIC_BASE_URL"
	envAuthTokenKey     = "ANTHROPIC_AUTH_TOKEN"
	envAPIKey           = "ANTHROPIC_API_KEY"
	envSubagentModelKey = "CLAUDE_CODE_SUBAGENT_MODEL"
)

// SettingsOptions describes the desired Claude Code settings.json state.
type SettingsOptions struct {
	ProxyURL      string
	SubagentModel string
	Picker        []PickerOption
}

// SettingsResult reports what ApplySettings changed in ~/.claude/settings.json.
type SettingsResult struct {
	Changed       bool
	FrontMode     bool
	ClearedRouter bool
	PickerAdded   int
	PickerRemoved int
}

// ApplySettings updates Claude Code's settings.json atomically:
//   - Points env.ANTHROPIC_BASE_URL at opts.ProxyURL (unless loopback HTTPS_PROXY
//     front-mode is intentionally active).
//   - Clears stale nrt_ NeoRouter keys from env.ANTHROPIC_AUTH_TOKEN /
//     env.ANTHROPIC_API_KEY so Claude Code uses its native subscription login.
//   - Reconciles modelPicker.options entries marked with PickerMarker while
//     leaving every user-defined setting and picker entry untouched.
func ApplySettings(settingsPath string, opts SettingsOptions) (SettingsResult, error) {
	var res SettingsResult
	root, perm, exists, err := readSettingsObject(settingsPath)
	if err != nil {
		return res, err
	}

	envMap := ensureChildMap(root, "env")
	if isLoopbackFrontMode(envMap) {
		res.FrontMode = true
	} else if str, _ := envMap[envBaseURLKey].(string); str != opts.ProxyURL {
		envMap[envBaseURLKey] = opts.ProxyURL
		res.Changed = true
	}

	// If a user previously pasted a NeoRouter nrt_... key into Claude Code's env,
	// keeping it overrides Claude Code's Pro/Max subscription OAuth. Strip only
	// nrt_ keys; any non-NeoRouter key is left alone.
	for _, key := range []string{envAuthTokenKey, envAPIKey} {
		if val, _ := envMap[key].(string); strings.HasPrefix(strings.TrimSpace(val), "nrt_") {
			delete(envMap, key)
			res.ClearedRouter = true
			res.Changed = true
		}
	}

	if opts.SubagentModel != "" {
		if cur, _ := envMap[envSubagentModelKey].(string); cur != opts.SubagentModel {
			envMap[envSubagentModelKey] = opts.SubagentModel
			res.Changed = true
		}
	}

	pickerMap := ensureChildMap(root, "modelPicker")
	existingOpts, _ := pickerMap["options"].([]any)
	wantedByModel := make(map[string]PickerOption, len(opts.Picker))
	for _, p := range opts.Picker {
		wantedByModel[p.Model] = p
	}

	reconciled := make([]any, 0, len(existingOpts)+len(opts.Picker))
	seenManaged := map[string]bool{}
	userModels := map[string]bool{}

	for _, raw := range existingOpts {
		row, ok := raw.(map[string]any)
		if !ok {
			reconciled = append(reconciled, raw)
			continue
		}
		model, _ := row["model"].(string)
		desc, _ := row["description"].(string)
		if desc != PickerMarker {
			if model != "" {
				userModels[model] = true
			}
			reconciled = append(reconciled, row)
			continue
		}
		want, keep := wantedByModel[model]
		if !keep || seenManaged[model] {
			res.PickerRemoved++
			res.Changed = true
			continue
		}
		seenManaged[model] = true
		if pickerRowNeedsUpdate(row, want) {
			res.Changed = true
		}
		reconciled = append(reconciled, pickerRowMap(want))
	}

	for _, want := range opts.Picker {
		if seenManaged[want.Model] || userModels[want.Model] {
			continue
		}
		reconciled = append(reconciled, pickerRowMap(want))
		res.PickerAdded++
		res.Changed = true
	}

	pickerMap["options"] = reconciled
	if !res.Changed && exists {
		return res, nil
	}
	if err := writeSettingsObject(settingsPath, root, perm); err != nil {
		return res, err
	}
	return res, nil
}

// RemoveSettings removes NeoRouter's loopback proxy URL and managed picker
// entries from Claude Code's settings.json, preserving all other settings.
func RemoveSettings(settingsPath, proxyURL string) (bool, error) {
	if _, err := os.Stat(settingsPath); os.IsNotExist(err) {
		return false, nil
	}
	root, perm, _, err := readSettingsObject(settingsPath)
	if err != nil {
		return false, err
	}
	changed := false

	if envMap, ok := root["env"].(map[string]any); ok {
		if cur, _ := envMap[envBaseURLKey].(string); isSameLoopbackProxy(cur, proxyURL) {
			delete(envMap, envBaseURLKey)
			changed = true
		}
		if len(envMap) == 0 {
			delete(root, "env")
		}
	}

	if pickerMap, ok := root["modelPicker"].(map[string]any); ok {
		if existingOpts, ok := pickerMap["options"].([]any); ok {
			kept := make([]any, 0, len(existingOpts))
			for _, raw := range existingOpts {
				row, isMap := raw.(map[string]any)
				if isMap {
					if desc, _ := row["description"].(string); desc == PickerMarker {
						changed = true
						continue
					}
				}
				kept = append(kept, raw)
			}
			if len(kept) == 0 {
				delete(pickerMap, "options")
			} else {
				pickerMap["options"] = kept
			}
		}
		if len(pickerMap) == 0 {
			delete(root, "modelPicker")
		}
	}

	if !changed {
		return false, nil
	}
	return true, writeSettingsObject(settingsPath, root, perm)
}

// InspectSettings reports whether settings.json currently points ANTHROPIC_BASE_URL
// at proxyURL and how many NeoRouter picker entries are configured.
func InspectSettings(settingsPath, proxyURL string) (configured bool, pickerCount int) {
	root, _, exists, err := readSettingsObject(settingsPath)
	if err != nil || !exists {
		return false, 0
	}
	if envMap, ok := root["env"].(map[string]any); ok {
		cur, _ := envMap[envBaseURLKey].(string)
		configured = isLoopbackFrontMode(envMap) || (proxyURL != "" && strings.TrimRight(cur, "/") == strings.TrimRight(proxyURL, "/"))
	}
	if pickerMap, ok := root["modelPicker"].(map[string]any); ok {
		if existingOpts, ok := pickerMap["options"].([]any); ok {
			for _, raw := range existingOpts {
				if row, ok := raw.(map[string]any); ok {
					if desc, _ := row["description"].(string); desc == PickerMarker {
						pickerCount++
					}
				}
			}
		}
	}
	return configured, pickerCount
}

func readSettingsObject(path string) (map[string]any, os.FileMode, bool, error) {
	perm := os.FileMode(0o600)
	info, err := os.Stat(path)
	if os.IsNotExist(err) {
		return map[string]any{}, perm, false, nil
	}
	if err != nil {
		return nil, perm, false, fmt.Errorf("stat %s: %w", path, err)
	}
	perm = info.Mode().Perm()
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, perm, true, fmt.Errorf("read %s: %w", path, err)
	}
	if strings.TrimSpace(string(raw)) == "" {
		return map[string]any{}, perm, true, nil
	}
	var root map[string]any
	if err := json.Unmarshal(raw, &root); err != nil || root == nil {
		return nil, perm, true, fmt.Errorf("%s is not a valid JSON object: %w", path, err)
	}
	return root, perm, true, nil
}

func writeSettingsObject(path string, root map[string]any, perm os.FileMode) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("create %s: %w", dir, err)
	}
	encoded, err := json.MarshalIndent(root, "", "  ")
	if err != nil {
		return fmt.Errorf("encode %s: %w", path, err)
	}
	encoded = append(encoded, '\n')
	tmp, err := os.CreateTemp(dir, ".settings-*.tmp")
	if err != nil {
		return fmt.Errorf("write %s: %w", path, err)
	}
	tmpName := tmp.Name()
	cleanup := func() { _ = os.Remove(tmpName) }
	if _, err := tmp.Write(encoded); err != nil {
		_ = tmp.Close()
		cleanup()
		return fmt.Errorf("write %s: %w", path, err)
	}
	if err := tmp.Chmod(perm); err != nil {
		_ = tmp.Close()
		cleanup()
		return fmt.Errorf("chmod %s: %w", path, err)
	}
	if err := tmp.Close(); err != nil {
		cleanup()
		return fmt.Errorf("close %s: %w", path, err)
	}
	if err := os.Rename(tmpName, path); err != nil {
		cleanup()
		return fmt.Errorf("replace %s: %w", path, err)
	}
	return nil
}

func ensureChildMap(parent map[string]any, key string) map[string]any {
	if child, ok := parent[key].(map[string]any); ok && child != nil {
		return child
	}
	child := map[string]any{}
	parent[key] = child
	return child
}

func pickerRowMap(opt PickerOption) map[string]any {
	behavesAs := opt.BehavesAs
	if behavesAs == "" {
		behavesAs = "sonnet"
	}
	return map[string]any{
		"model":       opt.Model,
		"label":       opt.Label,
		"description": PickerMarker,
		"behavesAs":   behavesAs,
	}
}

func pickerRowNeedsUpdate(existing map[string]any, want PickerOption) bool {
	label, _ := existing["label"].(string)
	behaves, _ := existing["behavesAs"].(string)
	wantBehaves := want.BehavesAs
	if wantBehaves == "" {
		wantBehaves = "sonnet"
	}
	return label != want.Label || behaves != wantBehaves
}

func isLoopbackFrontMode(envMap map[string]any) bool {
	proxyVal, _ := envMap["HTTPS_PROXY"].(string)
	if proxyVal == "" {
		proxyVal, _ = envMap["https_proxy"].(string)
	}
	if !isLoopbackURL(proxyVal) {
		return false
	}
	base, _ := envMap[envBaseURLKey].(string)
	trimmed := strings.TrimRight(strings.TrimSpace(base), "/")
	return trimmed == "" || strings.EqualFold(trimmed, DefaultAnthropicURL)
}

func isLoopbackURL(raw string) bool {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return false
	}
	if !strings.Contains(trimmed, "://") {
		trimmed = "http://" + trimmed
	}
	u, err := url.Parse(trimmed)
	if err != nil {
		return false
	}
	switch strings.ToLower(u.Hostname()) {
	case "127.0.0.1", "localhost", "::1":
		return true
	}
	return false
}

func isSameLoopbackProxy(current, proxyURL string) bool {
	cur := strings.TrimRight(strings.TrimSpace(current), "/")
	if cur == "" {
		return false
	}
	if proxyURL != "" && strings.EqualFold(cur, strings.TrimRight(proxyURL, "/")) {
		return true
	}
	return false
}
