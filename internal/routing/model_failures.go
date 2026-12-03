package routing

import (
	"regexp"
	"time"
)

// A model is often reachable through several connections of one provider
// (google, google-2, …). Some failures are about the model or the request,
// not the connection: the provider's model is overloaded for everyone, it
// timed out on this input, or it refused this text. Trying the same model
// through the next connection then fails the same way and only costs time,
// so a request moves on to other models instead.

// modelFailures are the failure kinds that say the model (for this request)
// will fail on any connection.
var modelFailures = map[Kind]bool{
	KindBadRequest: true,
	KindServer:     true,
	KindTimeout:    true,
}

// ModelIdentity is the model behind an entry, the same for every connection
// of one provider.
func ModelIdentity(entry *Entry) string {
	provider := entry.ProviderKey
	if provider == "" {
		provider = entry.DefinitionID
	}
	return provider + "|" + entry.ModelID
}

// overloadMessage recognises a provider saying the model itself is overloaded
// (Google "high demand", Anthropic "overloaded", …), as opposed to one
// connection's error.
var overloadMessage = regexp.MustCompile(`(?i)high demand|overloaded|over capacity|at capacity|capacity constraints|currently unavailable due to load`)

// overloadPauseMs is how long an overloaded model is left alone on every
// connection. Short: overload passes quickly, and the model is still tried
// as a last resort.
const overloadPauseMs = 60 * secondMs

// noteOverloaded parks the entry's model on every connection for a while.
func (s *Service) noteOverloaded(entry *Entry, now time.Time) {
	s.overloadedMu.Lock()
	defer s.overloadedMu.Unlock()
	if len(s.overloaded) > 5000 {
		s.overloaded = map[string]int64{}
	}
	s.overloaded[ModelIdentity(entry)] = now.UnixMilli() + overloadPauseMs
}

// overloadedUntil is when the entry's model stops being parked (Unix ms), or
// 0 when it is not.
func (s *Service) overloadedUntil(entry *Entry, now time.Time) int64 {
	s.overloadedMu.Lock()
	defer s.overloadedMu.Unlock()
	until := s.overloaded[ModelIdentity(entry)]
	if until <= now.UnixMilli() {
		return 0
	}
	return until
}
