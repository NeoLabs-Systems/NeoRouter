package routing

import (
	"context"
	"math"
	"sync"
	"time"

	"github.com/NeoLabs-Systems/neolabs-go/dbx"
)

// Independent from allowance pacing: forecasting neither requires nor
// changes quota smoothing. Bounds keep routing overhead predictable.
const (
	predictionHistoryLimit  = 512
	predictionCacheLimit    = 128
	predictionHistoryAge    = 14 * 24 * time.Hour
	predictionHalfLife      = 7 * 24 * time.Hour
	predictionSpeedHalfLife = 24 * time.Hour
	predictionCacheTTL      = time.Minute
	predictionQueryTimeout  = 250 * time.Millisecond
	predictionPriorSamples  = 10
	predictionMinSamples    = 8
)

type cachedPrediction struct {
	at      time.Time
	profile *outputProfile
}

type predictionStore struct {
	db      *dbx.DB
	mu      sync.Mutex
	cache   map[string]cachedPrediction
	loading map[string]bool
}

func newPredictionStore(db *dbx.DB) *predictionStore {
	return &predictionStore{
		db:      db,
		cache:   make(map[string]cachedPrediction),
		loading: make(map[string]bool),
	}
}

// profile returns a per-user snapshot. Do not hold the cache lock while
// accessing SQLite. A concurrent cold miss falls back to the existing router
// rather than waiting on another request or issuing another identical query.
func (s *predictionStore) profile(userID string, now time.Time) *outputProfile {
	if s == nil || s.db == nil || userID == "" {
		return nil
	}
	s.mu.Lock()
	if hit, ok := s.cache[userID]; ok {
		if age := now.Sub(hit.at); age >= 0 && age < predictionCacheTTL {
			s.mu.Unlock()
			return hit.profile
		}
		delete(s.cache, userID)
	}
	if s.loading[userID] || len(s.loading) >= predictionCacheLimit {
		s.mu.Unlock()
		return nil
	}
	s.loading[userID] = true
	s.mu.Unlock()

	profile := s.load(userID, now)

	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.loading, userID)
	// Cache failures briefly too, so a busy or unavailable DB does not cause
	// a query storm. Every failure falls back to the baseline.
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
	s.cache[userID] = cachedPrediction{at: now, profile: profile}
	return profile
}

// Only successful chat usage with reported tokens, already retained locally
// by NeoRouter, contributes to the estimate. No new persistent data, provider
// calls, prompts, responses or embeddings are needed.
func (s *predictionStore) load(userID string, now time.Time) *outputProfile {
	ctx, cancel := context.WithTimeout(context.Background(), predictionQueryTimeout)
	defer cancel()
	rows, err := s.db.R.QueryContext(ctx, `SELECT COALESCE(task, ''), input_tokens, output_tokens, created_at
		FROM requests WHERE user_id = ? AND capability = 'chat' AND status = 'success'
		AND input_tokens > 0 AND output_tokens > 0 AND created_at >= ? AND created_at <= ?
		ORDER BY created_at DESC, id DESC LIMIT ?`, userID, now.Add(-predictionHistoryAge).UnixMilli(), now.UnixMilli(), predictionHistoryLimit)
	if err != nil {
		return nil
	}
	defer rows.Close()
	profile := newOutputProfile()
	for rows.Next() {
		var taskName string
		var input int
		var output float64
		var createdAt int64
		if err := rows.Scan(&taskName, &input, &output, &createdAt); err != nil {
			return nil
		}
		age := now.Sub(time.UnixMilli(createdAt))
		weight := math.Exp2(-float64(age) / float64(predictionHalfLife))
		profile.add(taskName, input, output, weight)
	}
	if rows.Err() != nil {
		return nil
	}
	return profile
}

func (s *Service) forecastRequest(p *RoutingPlan, now time.Time) *requestForecast {
	taskName := ""
	if p.Task != nil {
		taskName = p.Task.Primary
	}
	return s.predictor.profile(p.UserID, now).forecast(taskName, p.InputTokens, p.Request.MaxTokens)
}
