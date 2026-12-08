package routing

import (
	"context"
	"math"
	"sync"
	"time"

	"github.com/NeoLabs-Systems/neolabs-go/dbx"
)

// One local history store for allowance pacing and request prediction.
// Pacing needs the entire demand window; scoring alone needs recent chat
// samples. A complete snapshot also serves prediction.
const (
	predictionHistoryLimit = 512
	predictionCacheLimit   = 128
	predictionQueryTimeout = 250 * time.Millisecond
	predictionMinSamples   = 8
)

type demandProfile struct {
	requests profileShape
	tokens   profileShape
	output   map[string]weightedOutput
	total    weightedOutput
	chat     *outputProfile
}

type cachedDemand struct {
	at       time.Time
	profile  *demandProfile
	complete bool
}

type demandStore struct {
	db      *dbx.DB
	mu      sync.Mutex
	cache   map[string]cachedDemand
	loading map[string]chan struct{}
}

func newDemandStore(db *dbx.DB) *demandStore {
	return &demandStore{
		db:      db,
		cache:   make(map[string]cachedDemand),
		loading: make(map[string]chan struct{}),
	}
}

func (s *demandStore) reset() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cache = make(map[string]cachedDemand)
}

// Optional prediction falls back on a concurrent miss or timeout. Pacing
// waits for a complete snapshot, never using a bounded chat sample as full
// demand. No cache mutex is held across SQLite reads.
func (s *demandStore) profile(userID string, now time.Time, complete bool) *demandProfile {
	if s == nil || s.db == nil || userID == "" {
		return nil
	}
	for {
		s.mu.Lock()
		if hit, ok := s.cache[userID]; ok {
			age := now.Sub(hit.at)
			if age >= 0 && age < time.Duration(policyCacheMs)*time.Millisecond && (!complete || hit.complete) {
				s.mu.Unlock()
				return hit.profile
			}
		}
		if done, ok := s.loading[userID]; ok {
			s.mu.Unlock()
			if !complete {
				return nil
			}
			<-done
			continue
		}
		if !complete && len(s.loading) >= predictionCacheLimit {
			s.mu.Unlock()
			return nil
		}
		done := make(chan struct{})
		s.loading[userID] = done
		s.mu.Unlock()

		profile := s.load(userID, now, complete)
		// Preserve the existing pacing fallback on unavailable history.
		if profile == nil && complete {
			profile = emptyDemandProfile()
		}

		s.mu.Lock()
		if len(s.cache) >= predictionCacheLimit {
			var oldest string
			var oldestAt time.Time
			for user, item := range s.cache {
				if oldest == "" || item.at.Before(oldestAt) {
					oldest, oldestAt = user, item.at
				}
			}
			delete(s.cache, oldest)
		}
		s.cache[userID] = cachedDemand{at: now, profile: profile, complete: complete}
		delete(s.loading, userID)
		close(done)
		s.mu.Unlock()
		return profile
	}
}

func emptyDemandProfile() *demandProfile {
	return &demandProfile{
		requests: newProfileShape(make([]float64, 168)),
		tokens:   newProfileShape(make([]float64, 168)),
		output:   make(map[string]weightedOutput),
		chat:     newOutputProfile(),
	}
}

// Both consumers share the time window, decay, per-row aggregation and
// output prior. Full pacing history includes all successful usage; chat
// length estimates exclude unknown/zero tokens and non-chat capabilities.
func (s *demandStore) load(userID string, now time.Time, complete bool) *demandProfile {
	ctx := context.Background()
	if !complete {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, predictionQueryTimeout)
		defer cancel()
	}
	nowMs := now.UnixMilli()
	query := `SELECT created_at, model_ref, account_id, input_tokens, output_tokens, capability, COALESCE(task, '')
		FROM requests WHERE user_id = ? AND created_at >= ? AND created_at <= ? AND status = 'success'`
	args := []any{userID, nowMs - policyHistoryMs, nowMs}
	if !complete {
		query += ` AND capability = 'chat' AND input_tokens > 0 AND output_tokens > 0`
	}
	query += ` ORDER BY created_at DESC, id DESC`
	if !complete {
		query += ` LIMIT ?`
		args = append(args, predictionHistoryLimit)
	}
	rows, err := s.db.R.QueryContext(ctx, query, args...)
	if err != nil {
		return nil
	}
	defer rows.Close()

	profile := &demandProfile{output: make(map[string]weightedOutput), chat: newOutputProfile()}
	requests, tokens := make([]float64, 168), make([]float64, 168)
	chatCount := 0
	for rows.Next() {
		var createdAt int64
		var modelRef *int64
		var accountID *string
		var input int
		var output float64
		var capability, taskName string
		if err := rows.Scan(&createdAt, &modelRef, &accountID, &input, &output, &capability, &taskName); err != nil {
			return nil
		}
		if input < 0 || !nonnegativeFinite(output) {
			continue
		}
		weight := math.Exp2(-float64(nowMs-createdAt) / float64(policyHistoryHalfLifeMs))
		if complete {
			at := time.UnixMilli(createdAt).UTC()
			bin := int(at.Weekday())*24 + at.Hour()
			requests[bin] += weight
			tokens[bin] += weight * (float64(input) + output)
			profile.total.add(output, weight)
			for _, key := range []string{modelKey(modelRef), accountKey(accountID)} {
				if key != "" {
					value := profile.output[key]
					value.add(output, weight)
					profile.output[key] = value
				}
			}
		}
		if capability == capabilityChat && input > 0 && output > 0 && chatCount < predictionHistoryLimit {
			profile.chat.add(taskName, input, output, weight)
			chatCount++
		}
	}
	if rows.Err() != nil {
		return nil
	}
	if complete {
		profile.requests = newProfileShape(requests)
		profile.tokens = newProfileShape(tokens)
	}
	return profile
}

func (s *Service) demandProfileFor(userID string, now time.Time) *demandProfile {
	if profile := s.demand.profile(userID, now, true); profile != nil {
		return profile
	}
	return emptyDemandProfile()
}

func (s *Service) forecastRequest(p *RoutingPlan, now time.Time) *requestForecast {
	taskName := ""
	if p.Task != nil {
		taskName = p.Task.Primary
	}
	profile := s.demand.profile(p.UserID, now, false)
	if profile == nil {
		return nil
	}
	return profile.chat.forecast(taskName, p.InputTokens, p.Request.MaxTokens)
}
