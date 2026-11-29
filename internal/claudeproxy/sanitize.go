package claudeproxy

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"regexp"
	"strings"
)

var validAnthropicToolID = regexp.MustCompile(`^[a-zA-Z0-9_-]{1,64}$`)

// extraBlockKeys are non-Anthropic fields that OpenAI-compatible gateways
// sometimes emit on content blocks or messages and that Anthropic rejects with
// 400 "Extra inputs are not permitted".
var extraBlockKeys = []string{
	"provider_specific_fields",
	"reasoning_content",
	"reasoning",
}

// SanitizeForAnthropic cleans foreign-model artifacts from an Anthropic Messages
// request body before forwarding to api.anthropic.com, preserving conversation
// continuity after turns served by NeoRouter models.
//
// When no foreign artifacts are present, raw is returned byte-for-byte without
// re-marshaling so native Claude prompt caching stays untouched.
func SanitizeForAnthropic(raw []byte) ([]byte, int) {
	var payload map[string]any
	if err := json.Unmarshal(raw, &payload); err != nil || payload == nil {
		return raw, 0
	}
	rawMessages, ok := payload["messages"].([]any)
	if !ok || len(rawMessages) == 0 {
		return raw, 0
	}

	cleaned := 0
	idMap := map[string]string{}
	remapToolID := func(id string) (string, bool) {
		if id == "" || validAnthropicToolID.MatchString(id) {
			return id, false
		}
		if mapped, exists := idMap[id]; exists {
			return mapped, true
		}
		sum := sha256.Sum256([]byte(id))
		mapped := "toolu_" + hex.EncodeToString(sum[:12])
		idMap[id] = mapped
		return mapped, true
	}

	for _, rawMsg := range rawMessages {
		msg, ok := rawMsg.(map[string]any)
		if !ok {
			continue
		}
		for _, bad := range extraBlockKeys {
			if _, exists := msg[bad]; exists {
				delete(msg, bad)
				cleaned++
			}
		}
		blocks, isArray := msg["content"].([]any)
		if !isArray {
			continue
		}
		role, _ := msg["role"].(string)
		kept := make([]any, 0, len(blocks))
		removedThinking := false
		for _, rawBlock := range blocks {
			block, ok := rawBlock.(map[string]any)
			if !ok {
				kept = append(kept, rawBlock)
				continue
			}
			blockType, _ := block["type"].(string)
			// External reasoning models via NeoRouter emit thinking blocks with
			// an empty or missing cryptographic signature; Anthropic rejects the
			// entire conversation with 400 if an unsigned thinking block is sent.
			// Genuine Anthropic thinking blocks always carry a non-empty signature.
			if blockType == "thinking" {
				sig, _ := block["signature"].(string)
				if strings.TrimSpace(sig) == "" {
					cleaned++
					removedThinking = true
					continue
				}
			}
			for _, bad := range extraBlockKeys {
				if _, exists := block[bad]; exists {
					delete(block, bad)
					cleaned++
				}
			}
			switch blockType {
			case "tool_use":
				if id, ok := block["id"].(string); ok {
					if mapped, changed := remapToolID(id); changed {
						block["id"] = mapped
						cleaned++
					}
				}
			case "tool_result":
				if id, ok := block["tool_use_id"].(string); ok {
					if mapped, changed := remapToolID(id); changed {
						block["tool_use_id"] = mapped
						cleaned++
					}
				}
			}
			kept = append(kept, block)
		}
		if removedThinking && len(kept) == 0 && role == "assistant" {
			// Anthropic rejects assistant messages with an empty content array.
			kept = append(kept, map[string]any{"type": "text", "text": "..."})
		}
		if len(kept) != len(blocks) || removedThinking {
			msg["content"] = kept
		}
	}

	if cleaned == 0 {
		return raw, 0
	}
	encoded, err := json.Marshal(payload)
	if err != nil {
		return raw, 0
	}
	return encoded, cleaned
}

// InspectMessagePayload extracts the requested model name and whether the
// payload uses Anthropic's stateful Message Threads extension ("thread").
func InspectMessagePayload(raw []byte) (model string, hasThread bool, parsed map[string]any) {
	if err := json.Unmarshal(raw, &parsed); err != nil || parsed == nil {
		return "", false, nil
	}
	model, _ = parsed["model"].(string)
	_, hasThread = parsed["thread"]
	if hasThread && parsed["thread"] == nil {
		hasThread = false
	}
	return strings.TrimSpace(model), hasThread, parsed
}

// RewritePayloadModel returns raw with top-level "model" replaced by targetModel.
func RewritePayloadModel(raw []byte, parsed map[string]any, targetModel string) []byte {
	if parsed == nil {
		return raw
	}
	current, _ := parsed["model"].(string)
	if current == targetModel {
		return raw
	}
	parsed["model"] = targetModel
	encoded, err := json.Marshal(parsed)
	if err != nil {
		return raw
	}
	return encoded
}
