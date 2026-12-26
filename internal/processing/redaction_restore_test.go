package processing

import (
	"encoding/json"
	"strings"
	"testing"
)

// TestPlaceholderIsFoundHoweverAModelWritesIt covers the spellings a model may
// use.
func TestPlaceholderIsFoundHoweverAModelWritesIt(t *testing.T) {
	fixture := loadVaultFixture(t)
	engine := testEngine(t)
	vault := vaultWith(t, engine, restoreModes(), fixture.Key)
	for _, written := range []string{
		"[SECRET_1]", "[Secret_1]", "[ SECRET 1 ]", "[SECRET-1]", `\[SECRET_1\]`, `[SECRET\_1]`,
		"<SECRET_1>", "{SECRET_1}", "【SECRET_1】", "SECRET_1", "`[SECRET_1]`", "**[SECRET_1]**",
	} {
		restored := vault.RestoreText("use "+written+".", false)
		if !strings.Contains(restored, fixture.Key) {
			t.Errorf("%s is restored: %q", written, restored)
		}
		if strings.Contains(strings.ToUpper(restored), "SECRET") {
			t.Errorf("%s leaves nothing behind: %q", written, restored)
		}
	}
}

// TestURLEncodedPlaceholderIsRestored covers placeholders inside links, whole
// and split across stream chunks.
func TestURLEncodedPlaceholderIsRestored(t *testing.T) {
	vault := NewVault(nil, map[string]string{"email": "restore"})
	vault.TokenFor("email", "a b+c@example.com", "")
	want := "?q=a%20b%2Bc%40example.com&x=1"
	for _, written := range []string{
		"%5BEMAIL_1%5D", "%5bemail_1%5d", "%5B%20EMAIL%201%20%5D", "%7BEMAIL_1%7D", "%3CEMAIL_1%3E",
	} {
		text := "?q=" + written + "&x=1"
		if restored := vault.RestoreText(text, false); restored != want {
			t.Errorf("%s is restored: %q", written, restored)
		}
		for cut := 1; cut < len(text); cut++ {
			stream := NewStreamRestorer(vault)
			restored := stream.Take("k", text[:cut], false, false) + stream.Take("k", text[cut:], true, false)
			if restored != want {
				t.Errorf("%s split at %d: %q", written, cut, restored)
			}
		}
	}
}

// TestOnlyTheVaultsOwnTokensAreRestored covers look-alikes.
func TestOnlyTheVaultsOwnTokensAreRestored(t *testing.T) {
	fixture := loadVaultFixture(t)
	engine := testEngine(t)
	vault := vaultWith(t, engine, restoreModes(), fixture.Key)
	text := "SECRET_2 and MY_SECRET_1 and SECRET_10 and SECRET_1X stay"
	if restored := vault.RestoreText(text, false); restored != text {
		t.Fatalf("look-alikes changed: %q", restored)
	}
}

// TestValuesHiddenByChoiceStayHidden covers "hidden for good".
func TestValuesHiddenByChoiceStayHidden(t *testing.T) {
	fixture := loadVaultFixture(t)
	engine := testEngine(t)
	redaction := RedactRequest(engine, userMessage(fixture.Key), RequestRedactOptions{Modes: hideSecretModes()})
	if redaction == nil {
		t.Fatal("the key should be hidden")
	}
	if restored := redaction.Vault.RestoreText("[SECRET_1]", false); restored != "[SECRET_1]" {
		t.Fatalf("a hidden value came back: %q", restored)
	}
	if redaction.Vault.Size() != 1 {
		t.Fatalf("vault holds %d values", redaction.Vault.Size())
	}
}

// TestMultiLineSecretKeepsToolArgumentsValid covers private keys.
func TestMultiLineSecretKeepsToolArgumentsValid(t *testing.T) {
	fixture := loadVaultFixture(t)
	engine := testEngine(t)
	vault := vaultWith(t, engine, restoreModes(), fixture.Key, fixture.PEM)
	token := ""
	for _, item := range vault.Entries() {
		if strings.Contains(item.Entry.Value, "PRIVATE") {
			token = item.Token
		}
	}
	if token == "" {
		t.Fatalf("no placeholder for the private key in %d entries", vault.Size())
	}
	arguments, err := marshalJSON(map[string]any{
		"command": `echo "[` + token + `]" > key.pem`,
		"key":     "[SECRET_1]",
	})
	if err != nil {
		t.Fatal(err)
	}
	answer := map[string]any{"choices": []any{map[string]any{"message": map[string]any{
		"role":    "assistant",
		"content": "see [" + token + "]",
		"tool_calls": []any{map[string]any{"function": map[string]any{
			"arguments": arguments,
		}}},
	}}}}
	restored := RestoreResponse(answer, vault)
	message := restored["choices"].([]any)[0].(map[string]any)["message"].(map[string]any)
	call := message["tool_calls"].([]any)[0].(map[string]any)["function"].(map[string]any)
	var decoded map[string]any
	if err := json.Unmarshal([]byte(call["arguments"].(string)), &decoded); err != nil {
		t.Fatalf("restored arguments are not JSON: %v (%q)", err, call["arguments"])
	}
	if decoded["command"] != `echo "`+fixture.PEM+`" > key.pem` {
		t.Errorf("the private key arrives as written: %q", decoded["command"])
	}
	if decoded["key"] != fixture.Key {
		t.Errorf("the key arrives as written: %q", decoded["key"])
	}
	if content, _ := message["content"].(string); !strings.Contains(content, fixture.PEM) {
		t.Errorf("content is restored: %q", content)
	}
}

// TestReasoningIsRestored covers reasoning text.
func TestReasoningIsRestored(t *testing.T) {
	fixture := loadVaultFixture(t)
	engine := testEngine(t)
	vault := vaultWith(t, engine, restoreModes(), fixture.Key)
	answer := map[string]any{"choices": []any{map[string]any{"message": map[string]any{
		"content":           "a",
		"reasoning":         "think [SECRET_1]",
		"reasoning_content": "rc [SECRET_1]",
	}}}}
	message := RestoreResponse(answer, vault)["choices"].([]any)[0].(map[string]any)["message"].(map[string]any)
	if message["reasoning"] != "think "+fixture.Key || message["reasoning_content"] != "rc "+fixture.Key {
		t.Fatalf("reasoning: %q / %q", message["reasoning"], message["reasoning_content"])
	}
}

// TestStreamedPlaceholdersAreRestored covers chunk-by-chunk restore.
func TestStreamedPlaceholdersAreRestored(t *testing.T) {
	fixture := loadVaultFixture(t)
	engine := testEngine(t)
	vault := vaultWith(t, engine, restoreModes(), fixture.Key, fixture.PEM)
	token := ""
	for _, item := range vault.Entries() {
		if strings.Contains(item.Entry.Value, "PRIVATE") {
			token = item.Token
		}
	}
	chunk := func(delta map[string]any, finish any) map[string]any {
		return map[string]any{"id": "x", "choices": []any{map[string]any{"index": float64(0), "delta": delta, "finish_reason": finish}}}
	}
	textRestorer := NewStreamRestorer(vault)
	out := ""
	pieces := append(strings.Split("Use [SECRET_1] and \\[SECRET\\_1\\] and SECRET_1 now", ""), "")
	for index, piece := range pieces {
		var finish any
		if index == len(pieces)-1 {
			finish = "stop"
		}
		got := textRestorer.Process(chunk(map[string]any{"content": piece}, finish))
		delta := got["choices"].([]any)[0].(map[string]any)["delta"].(map[string]any)
		content, _ := delta["content"].(string)
		out += content
	}
	want := "Use " + fixture.Key + " and " + fixture.Key + " and " + fixture.Key + " now"
	if out != want {
		t.Fatalf("streamed text %q, want %q", out, want)
	}

	argumentsRestorer := NewStreamRestorer(vault)
	arguments, err := marshalJSON(map[string]any{"c": "[" + token + "]"})
	if err != nil {
		t.Fatal(err)
	}
	// A chunk without tool calls contributes nothing.
	argumentsOf := func(chunk map[string]any) string {
		out := ""
		delta := chunk["choices"].([]any)[0].(map[string]any)["delta"].(map[string]any)
		calls, _ := delta["tool_calls"].([]any)
		for _, raw := range calls {
			call := raw.(map[string]any)
			value, _ := call["function"].(map[string]any)["arguments"].(string)
			out += value
		}
		return out
	}
	joined := ""
	for _, piece := range strings.Split(arguments, "") {
		joined += argumentsOf(argumentsRestorer.Process(chunk(map[string]any{"tool_calls": []any{map[string]any{
			"index":    float64(0),
			"function": map[string]any{"arguments": piece},
		}}}, nil)))
	}
	joined += argumentsOf(argumentsRestorer.Process(chunk(map[string]any{}, "tool_calls")))
	var decoded map[string]any
	if err := json.Unmarshal([]byte(joined), &decoded); err != nil {
		t.Fatalf("streamed arguments are not JSON: %v (%q)", err, joined)
	}
	if decoded["c"] != fixture.PEM {
		t.Fatalf("streamed arguments restored %q", decoded["c"])
	}
}

// TestSecretInToolCallArgumentsIsHiddenAsWritten covers JSON arguments.
func TestSecretInToolCallArgumentsIsHiddenAsWritten(t *testing.T) {
	fixture := loadVaultFixture(t)
	engine := testEngine(t)
	arguments, err := marshalJSON(map[string]any{"text": fixture.PEM})
	if err != nil {
		t.Fatal(err)
	}
	canonical := Canonical{"messages": []any{
		map[string]any{"role": "user", "content": "go"},
		map[string]any{"role": "assistant", "content": nil, "tool_calls": []any{map[string]any{
			"id": "c1", "type": "function", "function": map[string]any{"name": "write", "arguments": arguments},
		}}},
	}}
	redaction := RedactRequest(engine, canonical, RequestRedactOptions{Modes: restoreModes()})
	if redaction == nil {
		t.Fatal("the key inside the JSON string should be found")
	}
	sent := ""
	for _, message := range redaction.Canonical.Messages() {
		if messageRole(message) != "assistant" {
			continue
		}
		call := message["tool_calls"].([]any)[0].(map[string]any)["function"].(map[string]any)
		sent, _ = call["arguments"].(string)
	}
	if strings.Contains(sent, "PRIVATE KEY") {
		t.Fatalf("the key does not leave: %q", sent)
	}
	var decoded map[string]any
	if err := json.Unmarshal([]byte(sent), &decoded); err != nil {
		t.Fatalf("redacted arguments are not JSON: %v", err)
	}
	if !strings.HasPrefix(decoded["text"].(string), "[SECRET_") {
		t.Fatalf("arguments hold a placeholder: %q", decoded["text"])
	}
}

// TestSameValueSamePlaceholder covers the vault.
func TestSameValueSamePlaceholder(t *testing.T) {
	fixture := loadVaultFixture(t)
	engine := testEngine(t)
	vault := NewVault(engine, restoreModes())
	first := vault.TokenFor("secret", fixture.Key, "ai_provider_key")
	second := vault.TokenFor("secret", fixture.Key, "ai_provider_key")
	if first != second {
		t.Fatal("the same value got two placeholders")
	}
	text := vault.RedactText("a@b.de and again a@b.de, card 4111111111111111", RedactOptions{})
	if text != "[EMAIL_1] and again [EMAIL_1], card [CARD_1]" {
		t.Fatalf("redacted text %q", text)
	}
	if restored := vault.RestoreText("Write to [EMAIL_1] or [ email 1 ]. Card [CARD_1].", false); restored != "Write to a@b.de or a@b.de. Card [CARD_1]." {
		t.Fatalf("restored text %q", restored)
	}
}

// vaultWith hides the given values in one message and checks they all landed.
func vaultWith(t *testing.T, engine *Engine, modes map[string]string, secrets ...string) *Vault {
	t.Helper()
	redaction := RedactRequest(engine, userMessage(strings.Join(secrets, "\n")), RequestRedactOptions{Modes: modes})
	if redaction == nil {
		t.Fatalf("nothing was hidden in %q", secrets)
	}
	if redaction.Vault.Size() != len(secrets) {
		t.Fatalf("vault holds %d values, want %d", redaction.Vault.Size(), len(secrets))
	}
	return redaction.Vault
}
