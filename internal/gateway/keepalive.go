package gateway

import (
	"net/http"
	"sync"
	"time"

	"github.com/NeoLabs-Systems/neorouter/internal/providers"
)

// Keepalive intervals keep reverse proxies (such as Cloudflare's 100s HTTP 524
// origin timeout) from dropping long-running LLM requests while waiting for
// upstream failover, queuing, reasoning tokens, or mid-stream pauses.
// Fast requests and fast errors (< delay) are completely untouched so they
// still return normal HTTP status codes and response headers.
var (
	streamKeepaliveDelay    = 15 * time.Second
	streamKeepaliveInterval = 15 * time.Second
	jsonKeepaliveDelay      = 45 * time.Second
	jsonKeepaliveInterval   = 20 * time.Second
)

// responseKeepalive sends periodic keepalive bytes to w while Execute is
// waiting for an upstream attempt to commit. Callers MUST call Stop() before
// writing anything else to w; Stop() blocks until the background goroutine has
// exited so w is never accessed concurrently.
type responseKeepalive struct {
	w       http.ResponseWriter
	stream  bool
	started bool
	once    sync.Once
	cancel  chan struct{}
	done    chan struct{}
}

func newResponseKeepalive(w http.ResponseWriter, stream bool) *responseKeepalive {
	ka := &responseKeepalive{
		w:      w,
		stream: stream,
		cancel: make(chan struct{}),
		done:   make(chan struct{}),
	}
	delay := jsonKeepaliveDelay
	interval := jsonKeepaliveInterval
	if stream {
		delay = streamKeepaliveDelay
		interval = streamKeepaliveInterval
	}
	if delay <= 0 || interval <= 0 {
		close(ka.done)
		return ka
	}
	go ka.loop(delay, interval)
	return ka
}

func (ka *responseKeepalive) loop(delay, interval time.Duration) {
	defer close(ka.done)
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-ka.cancel:
		return
	case <-timer.C:
		ka.beat()
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ka.cancel:
			return
		case <-ticker.C:
			ka.beat()
		}
	}
}

func (ka *responseKeepalive) beat() {
	controller := http.NewResponseController(ka.w)
	if !ka.started {
		h := ka.w.Header()
		if ka.stream {
			h.Set("Content-Type", "text/event-stream; charset=utf-8")
			h.Set("Cache-Control", "no-cache, no-transform")
			h.Set("Connection", "keep-alive")
			h.Set("X-Accel-Buffering", "no")
		} else {
			h.Set("Content-Type", "application/json; charset=utf-8")
			h.Set("Cache-Control", "no-cache, no-transform")
			h.Set("X-Accel-Buffering", "no")
		}
		ka.w.WriteHeader(http.StatusOK)
		ka.started = true
	}
	if ka.stream {
		_, _ = ka.w.Write([]byte(": keepalive\n\n"))
	} else {
		// RFC 8259 §2: leading ASCII space before a JSON value is valid JSON.
		_, _ = ka.w.Write([]byte(" "))
	}
	_ = controller.Flush()
}

// Stop terminates the keepalive goroutine, waits for it to exit, and reports
// whether HTTP 200 headers were already flushed to the client.
func (ka *responseKeepalive) Stop() bool {
	if ka == nil {
		return false
	}
	ka.once.Do(func() { close(ka.cancel) })
	<-ka.done
	return ka.started
}

// nextWithinKeepalive waits for the next stream chunk up to idle, invoking
// onKeepalive every keepaliveInterval while waiting so proxies do not time out
// during mid-stream reasoning pauses.
func (r *streamReader) nextWithinKeepalive(idle, keepaliveInterval time.Duration, stalled string, onKeepalive func()) (*Obj, error) {
	idleTimer := time.NewTimer(idle)
	defer idleTimer.Stop()
	if keepaliveInterval <= 0 || onKeepalive == nil {
		return r.next(idleTimer.C, stalled)
	}
	kaTicker := time.NewTicker(keepaliveInterval)
	defer kaTicker.Stop()
	for {
		select {
		case step, open := <-r.steps:
			if !open {
				return nil, nil
			}
			return step.chunk, step.err
		case <-kaTicker.C:
			onKeepalive()
		case <-idleTimer.C:
			r.cancel()
			return nil, providers.NewError(providers.KindTimeout, stalled, providers.ErrorOptions{})
		case <-r.ctx.Done():
			return nil, providers.FromNetwork(r.ctx.Err())
		}
	}
}
