// Package tokenusage holds the rules for reading the detail parts of a
// provider's usage block, shared by the gateway and the provider adapters so
// both normalize usage the same way.
package tokenusage

import "github.com/NeoLabs-Systems/neolabs-go/llm/transport"

// completionDetailKeys are the places providers put the breakdown of the
// output tokens, in order of preference: OpenAI Chat Completions (and every
// OpenAI-compatible provider) use completion_tokens_details; the Responses API
// (ChatGPT/Codex, OpenAI Responses) uses output_tokens_details.
var completionDetailKeys = []string{"completion_tokens_details", "output_tokens_details"}

// CompletionDetails is the usage block's output-token breakdown in the
// OpenAI completion_tokens_details shape (reasoning_tokens and friends), or
// nil when the provider reports none.
func CompletionDetails(block *transport.Obj) any {
	if block == nil {
		return nil
	}
	for _, key := range completionDetailKeys {
		if details, ok := block.Get(key); ok && details != nil {
			return details
		}
	}
	return nil
}

// ReasoningDetails is a completion_tokens_details block for providers that
// report only a reasoning (thinking) token count, such as Gemini's
// thoughtsTokenCount. Nil when there were none.
func ReasoningDetails(reasoning float64) *transport.Obj {
	if reasoning <= 0 {
		return nil
	}
	return transport.NewObj().Set("reasoning_tokens", reasoning)
}
