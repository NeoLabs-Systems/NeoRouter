package gateway

import (
	"github.com/NeoLabs-Systems/neolabs-go/llm"
)

// Models write their reasoning in many shapes: a separate field, or inline as
// <think>…</think>, Gemma's <|channel>thought…<channel|>, Harmony channels and
// more. The gateway moves inline reasoning out of the answer into the
// reasoning field, so every client gets the answer alone and each dialect
// shows the reasoning its own way (a thinking block, a reasoning item).

// splitMessageReasoning moves inline reasoning in a canonical message's text
// content into its reasoning field.
func splitMessageReasoning(message *Obj) {
	if message == nil {
		return
	}
	content, ok := get(message, "content")
	if !ok {
		return
	}
	text, isText := content.(string)
	if !isText || text == "" {
		return
	}
	reply := llm.SplitReply(text)
	if reply.Thinking == "" && reply.Answer == text {
		return
	}
	if reply.Answer == "" && len(getList(message, "tool_calls")) > 0 {
		message.Set("content", nil)
	} else {
		message.Set("content", reply.Answer)
	}
	addReasoning(message, reply.Thinking, "\n\n")
}

// addReasoning appends text to the reasoning field the object already uses,
// reasoning_content by default (translators read that one first).
func addReasoning(object *Obj, text, separator string) {
	if text == "" {
		return
	}
	key := "reasoning_content"
	if getString(object, key) == "" {
		if _, isText := getValue(object, "reasoning").(string); isText {
			key = "reasoning"
		}
	}
	existing := getString(object, key)
	if existing != "" && separator != "" {
		existing += separator
	}
	object.Set(key, existing+text)
}

// chunkSplitter splits inline reasoning out of a stream of canonical chunks.
// Text that could still be the start of a marker is held back and released
// with a later chunk, at the latest with the one that ends the answer.
type chunkSplitter struct {
	splitter llm.ReplySplitter
	pending  bool // text is held back
	flushed  bool
}

// apply rewrites one chunk in place.
func (c *chunkSplitter) apply(chunk *Obj) {
	if c == nil || chunk == nil || c.flushed {
		return
	}
	for _, item := range getList(chunk, "choices") {
		choice := asObj(item)
		if index, ok := getNumber(choice, "index"); ok && index != 0 {
			continue
		}
		delta := getObj(choice, "delta")
		if delta == nil {
			continue
		}
		var step llm.ReplyDelta
		if content, ok := get(delta, "content"); ok {
			if text, isText := content.(string); isText && text != "" {
				step = c.splitter.Feed(text)
				c.pending = true
			}
		}
		if finish := getString(choice, "finish_reason"); finish != "" {
			tail := c.splitter.Flush()
			step.Thinking += tail.Thinking
			step.Answer += tail.Answer
			c.flushed = true
		}
		c.write(delta, step)
	}
}

// tail releases held-back text when the stream ended without a finish
// reason; nil when nothing is left.
func (c *chunkSplitter) tail(template *Obj) *Obj {
	if c == nil || c.flushed || !c.pending {
		return nil
	}
	c.flushed = true
	step := c.splitter.Flush()
	if step.Thinking == "" && step.Answer == "" {
		return nil
	}
	delta := newObj()
	c.write(delta, step)
	created, _ := getNumber(template, "created")
	return BuildChunk(getString(template, "id"), getString(template, "model"), int64(created), delta, nil, nil)
}

// write puts one split step into a delta. A late closer (a template that
// opened the reasoning in the prompt) cannot take back answer text a client
// already has, so after it the stream simply goes on with the answer.
func (c *chunkSplitter) write(delta *Obj, step llm.ReplyDelta) {
	if _, ok := get(delta, "content"); ok || step.Answer != "" {
		if step.Answer == "" {
			delta.Delete("content")
		} else {
			delta.Set("content", step.Answer)
		}
	}
	addReasoning(delta, step.Thinking, "")
}
