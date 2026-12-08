package routing

import (
	"math"
	"math/bits"
	"time"
)

// Bounded local metadata history; the cache uses the same expiry and history
// horizon as allowance pacing. No prompt, response or embedding is retained.
const (
	predictionHistoryLimit = 512
	predictionCacheLimit   = 128
)

type outputObservation struct {
	task         string
	inputTokens  int
	outputTokens float64
	weight       float64
}

type requestForecast struct {
	inputTokens  int
	outputTokens float64
}

type weightedOutput struct {
	sum    float64
	weight float64
}

func (w *weightedOutput) add(sample outputObservation) {
	w.sum += sample.outputTokens * sample.weight
	w.weight += sample.weight
}

func (w weightedOutput) blend(prior float64) float64 {
	return (w.sum + prior*policyOutputPriorSamples) / (w.weight + policyOutputPriorSamples)
}

// forecastFromHistory shrinks increasingly specific estimates towards their
// parent. A task/size bucket with one observation cannot overwhelm the
// account's broader history. A shared forecast compares candidates for the
// same amount of work rather than rewarding models for shorter past answers.
func forecastFromHistory(history []outputObservation, taskName string, input int, maxOutput *int) *requestForecast {
	var all, sameTask, sameSize weightedOutput
	bucket := bits.Len(uint(input))
	for _, sample := range history {
		all.add(sample)
		if taskName != "" && sample.task != taskName {
			continue
		}
		sameTask.add(sample)
		if bits.Len(uint(sample.inputTokens)) == bucket {
			sameSize.add(sample)
		}
	}
	if all.weight == 0 || input <= 0 {
		return nil
	}
	output := all.sum / all.weight
	output = sameTask.blend(output)
	output = sameSize.blend(output)
	if maxOutput != nil && *maxOutput > 0 {
		output = math.Min(output, float64(*maxOutput))
	}
	return &requestForecast{inputTokens: input, outputTokens: math.Max(1, output)}
}

// predictionHistoryFor uses only successful local chat usage with reported
// output tokens. Unknown usage, errors and non-chat capabilities do not teach
// an output-size distribution. Read failures leave legacy scoring in place.
func (s *Service) predictionHistoryFor(userID string, now time.Time) []outputObservation {
	if s.opts.DB == nil || userID == "" {
		return nil
	}
	ms := now.UnixMilli()
	s.smoother.mu.Lock()
	defer s.smoother.mu.Unlock()
	if hit, ok := s.smoother.forecasts[userID]; ok && ms >= hit.at && ms-hit.at < policyCacheMs {
		return hit.value
	}
	rows, err := s.opts.DB.R.Query(`SELECT COALESCE(task, ''), input_tokens, output_tokens, created_at
		FROM requests WHERE user_id = ? AND capability = 'chat' AND status = 'success'
		AND input_tokens > 0 AND output_tokens > 0 AND created_at >= ? AND created_at <= ?
		ORDER BY created_at DESC, id DESC LIMIT ?`, userID, ms-policyHistoryMs, ms, predictionHistoryLimit)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var history []outputObservation
	for rows.Next() {
		var sample outputObservation
		var createdAt int64
		if err := rows.Scan(&sample.task, &sample.inputTokens, &sample.outputTokens, &createdAt); err != nil {
			return nil
		}
		sample.weight = math.Pow(0.5, float64(ms-createdAt)/float64(policyHistoryHalfLifeMs))
		history = append(history, sample)
	}
	if rows.Err() != nil {
		return nil
	}
	if len(s.smoother.forecasts) >= predictionCacheLimit {
		oldestAt := ms
		oldest := userID
		for user, cached := range s.smoother.forecasts {
			if cached.at <= oldestAt {
				oldest, oldestAt = user, cached.at
			}
		}
		delete(s.smoother.forecasts, oldest)
	}
	s.smoother.forecasts[userID] = cacheEntry[[]outputObservation]{at: ms, value: history}
	return history
}

func (s *Service) forecastRequest(p *RoutingPlan, now time.Time) *requestForecast {
	taskName := ""
	if p.Task != nil {
		taskName = p.Task.Primary
	}
	return forecastFromHistory(s.predictionHistoryFor(p.UserID, now), taskName, p.InputTokens, p.Request.MaxTokens)
}

// predictedSpeed estimates end-to-end generation from the measured first-token
// delay and generation rate. When either is unknown, the existing score is
// the fallback; non-streaming/media latencies are not invented.
func predictedSpeed(snapshot StatsRow, forecast *requestForecast) (float64, bool) {
	if snapshot.TTFTMs == nil || snapshot.TPS == nil || *snapshot.TTFTMs <= 0 || *snapshot.TPS <= 0 {
		return 0, false
	}
	duration := *snapshot.TTFTMs + 1000*math.Max(0, forecast.outputTokens-1)/(*snapshot.TPS)
	scaled, ok := logScale(duration, latencyRange[0], latencyRange[1])
	return 1 - scaled, ok
}

// predictedCost retains the existing price scale, but uses the expected
// input/output ratio instead of a fixed 3:1 ratio. Free, plan, media and
// unknown prices keep their existing semantics. Budget reservations are
// intentionally independent and still use the conservative budget estimate.
func predictedCost(entry *Entry, forecast *requestForecast) (float64, bool) {
	if entry.IsFree || entry.IsPlan || entry.UnitPrice != nil || entry.PriceIn == nil || entry.PriceOut == nil {
		return 0, false
	}
	input := float64(forecast.inputTokens)
	output := forecast.outputTokens
	price := (input*(*entry.PriceIn) + output*(*entry.PriceOut)) / (input + output)
	if price == 0 {
		return 1, true
	}
	scaled, ok := logScale(price, priceRange[0], priceRange[1])
	return 1 - scaled, ok
}
