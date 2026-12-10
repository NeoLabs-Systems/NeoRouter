package devin

// Stream adaptation: Devin's Connect frames carry typed deltas (message id,
// thinking text, answer text, tool-call fragments, usage, stop). An OpenAI client
// wants chat.completion.chunk objects with a delta. This file turns one into the
// other, in the shape the rest of NeoRouter's adapters already emit, so a Devin
// stream is indistinguishable from any other provider's on the wire.

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"io"
	"iter"
	"strings"
	"time"

	"github.com/NeoLabs-Systems/neolabs-go/llm/transport"
)

// chunkIDPrefix is the id every completion this adapter emits starts with.
const chunkIDPrefix = "chatcmpl-"

// randomHex is a hex string of size random bytes, for completion ids.
func randomHex(size int) string {
	buf := make([]byte, size)
	if _, err := rand.Read(buf); err != nil {
		return strings.Repeat("0", size*2)
	}
	return hex.EncodeToString(buf)
}

// nowSeconds is the unix time a chunk is stamped with.
func nowSeconds() int64 { return time.Now().Unix() }

// streamState accumulates the little that spans deltas: the completion id, the
// OpenAI tool-call index a fragment belongs to, and the finish reason.
type streamState struct {
	id      string
	created int64
	// toolIndex maps a Devin tool-call id to the OpenAI index it was opened at.
	// A fragment with no id continues the last call, which is how Devin
	// streams arguments.
	toolIndex   map[string]int
	nextIndex   int
	lastToolIdx int
	sawTool     bool
	started     bool
	finished    bool
	// usage is the usage delta when it arrived before the stop, sent with the
	// finish chunk.
	usage *Delta
}

// Chunks reads a Connect stream and yields OpenAI chat.completion.chunk objects.
// Nothing is emitted until the first delta arrives, so a stream that fails
// before answering yields its error and no empty completion. A stream that ends
// without a stop or usage delta was cut off, and yields an *Error of kind
// ErrTruncated after what it did say.
func Chunks(body io.Reader, modelID string) iter.Seq2[json.RawMessage, error] {
	return func(yield func(json.RawMessage, error) bool) {
		state := &streamState{id: chunkIDPrefix + randomHex(12), created: nowSeconds(), toolIndex: map[string]int{}, lastToolIdx: -1}
		reader := &frameReader{body: body}
		for {
			frames, err := reader.next()
			if err != nil {
				if err == io.EOF {
					break
				}
				yield(nil, err)
				return
			}
			for _, frame := range frames {
				if frame.Trailer {
					if message := TrailerError(frame.Payload); message != "" {
						yield(nil, streamFailure(message))
						return
					}
					continue
				}
				deltas, decodeErr := DecodeChatResponse(frame.Payload)
				if decodeErr != nil {
					continue
				}
				for _, chunk := range state.apply(deltas, modelID) {
					if !yield(chunk, nil) {
						return
					}
				}
			}
		}
		if state.finished {
			return
		}
		if state.usage != nil {
			// Usage is the backend's last word on a turn: finish with it.
			for _, chunk := range state.apply([]Delta{{Type: "stop"}}, modelID) {
				if !yield(chunk, nil) {
					return
				}
			}
			return
		}
		yield(nil, &Error{Kind: ErrTruncated, Message: "Devin's answer ended before it was complete."})
	}
}

// apply turns one frame's deltas into the chunks a client should see.
func (s *streamState) apply(deltas []Delta, modelID string) []json.RawMessage {
	var out []json.RawMessage
	emit := func(delta *transport.Obj, finish any, usage *transport.Obj) {
		chunk := transport.NewObj().
			Set("id", s.id).
			Set("object", "chat.completion.chunk").
			Set("created", s.created).
			Set("model", modelID).
			Set("choices", []any{transport.NewObj().
				Set("index", 0).
				Set("delta", delta).
				Set("finish_reason", finish)})
		if usage != nil {
			chunk.Set("usage", usage)
		}
		if raw, err := json.Marshal(chunk); err == nil {
			out = append(out, json.RawMessage(raw))
		}
	}
	// roleOpener is the delta that announces the assistant turn. It is emitted
	// once, immediately before the first piece of real content, so a
	// thinking-only prefix never looks like an empty answer.
	roleOpener := func() bool {
		if s.started {
			return false
		}
		s.started = true
		return true
	}

	for _, delta := range deltas {
		switch delta.Type {
		case "text":
			if delta.Text == "" {
				continue
			}
			if roleOpener() {
				emit(transport.NewObj().Set("role", "assistant").Set("content", ""), nil, nil)
			}
			emit(transport.NewObj().Set("content", delta.Text), nil, nil)
		case "thinking":
			if delta.Text == "" {
				continue
			}
			emit(transport.NewObj().Set("reasoning_content", delta.Text), nil, nil)
		case "tool":
			s.sawTool = true
			index := s.toolSlot(delta)
			call := transport.NewObj().Set("index", index)
			if delta.ID != "" {
				call.Set("id", delta.ID)
			}
			function := transport.NewObj()
			if delta.Name != "" {
				function.Set("name", delta.Name)
			}
			if delta.ArgsJSON != "" {
				function.Set("arguments", delta.ArgsJSON)
			}
			call.Set("function", function)
			emit(transport.NewObj().Set("tool_calls", []any{call}), nil, nil)
		case "usage":
			if s.finished {
				// Usage after the finish: a usage-only chunk, as OpenAI sends it.
				chunk := transport.NewObj().
					Set("id", s.id).
					Set("object", "chat.completion.chunk").
					Set("created", s.created).
					Set("model", modelID).
					Set("choices", []any{}).
					Set("usage", usageObject(delta))
				if raw, err := json.Marshal(chunk); err == nil {
					out = append(out, json.RawMessage(raw))
				}
				continue
			}
			// Held for the finish chunk: the finish reason depends on whether
			// the turn called tools, and a tool call can still follow.
			usage := delta
			s.usage = &usage
		case "stop":
			if s.finished {
				continue
			}
			s.finished = true
			finish := "stop"
			if s.sawTool {
				finish = "tool_calls"
			}
			var usage *transport.Obj
			if s.usage != nil {
				usage = usageObject(*s.usage)
			}
			emit(transport.NewObj(), finish, usage)
		}
	}
	return out
}

// toolSlot picks the OpenAI tool-call index a fragment belongs to: an id opens a
// new call, a fragment with no id continues the last one.
func (s *streamState) toolSlot(delta Delta) int {
	if delta.ID != "" {
		if index, ok := s.toolIndex[delta.ID]; ok {
			s.lastToolIdx = index
			return index
		}
		index := s.nextIndex
		s.nextIndex++
		s.toolIndex[delta.ID] = index
		s.lastToolIdx = index
		return index
	}
	if s.lastToolIdx < 0 {
		s.lastToolIdx = 0
		s.nextIndex = 1
	}
	return s.lastToolIdx
}

// usageObject is the OpenAI usage block for one Devin usage delta.
func usageObject(delta Delta) *transport.Obj {
	total := delta.Input + delta.Output
	usage := transport.NewObj().
		Set("prompt_tokens", delta.Input).
		Set("completion_tokens", delta.Output).
		Set("total_tokens", total)
	if delta.CacheRead > 0 {
		usage.Set("prompt_tokens_details", transport.NewObj().Set("cached_tokens", delta.CacheRead))
	}
	return usage
}

// Error kinds a Devin stream fails with. The adapter maps each to the
// gateway's failure kinds.
const (
	ErrServer    = "server"
	ErrAuth      = "auth"
	ErrRateLimit = "rate_limit"
	ErrTruncated = "truncated"
)

// Error is a classified Devin stream failure.
type Error struct {
	Kind    string
	Message string
}

func (e *Error) Error() string { return e.Message }

// streamFailure classifies a Devin trailer error. A backend internal error is
// a server failure, worth trying another model for; a refused credential is an
// auth failure.
func streamFailure(message string) error {
	lowered := strings.ToLower(message)
	kind := ErrServer
	switch {
	case strings.Contains(lowered, "internal error"):
		kind = ErrServer
	case strings.Contains(lowered, "unauthor"), strings.Contains(lowered, "unauthent"), strings.Contains(lowered, "forbidden"), strings.Contains(lowered, "permission denied"):
		kind = ErrAuth
	case strings.Contains(lowered, "rate limit"), strings.Contains(lowered, "resource exhausted"):
		kind = ErrRateLimit
	}
	return &Error{Kind: kind, Message: message}
}

// frameReader reads Connect frames incrementally off one body.
type frameReader struct {
	body io.Reader
	rest []byte
}

// next returns the frames available from the next read.
func (r *frameReader) next() ([]Frame, error) {
	buffer := make([]byte, 32<<10)
	read, err := r.body.Read(buffer)
	if read > 0 {
		r.rest = append(r.rest, buffer[:read]...)
	}
	frames, rest, parseErr := ParseFrames(r.rest)
	r.rest = rest
	if parseErr != nil {
		return nil, parseErr
	}
	if len(frames) > 0 {
		return frames, nil
	}
	if err != nil {
		if err == io.EOF && len(r.rest) > 0 {
			// A partial trailing frame is not an answer; the caller reports
			// the stream as cut off unless it already finished.
			return nil, io.EOF
		}
		return nil, err
	}
	return nil, nil
}
