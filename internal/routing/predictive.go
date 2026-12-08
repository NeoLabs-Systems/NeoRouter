package routing

import (
	"math"
	"math/bits"
	"time"
)

// The forecast describes a common workload, rather than rewarding a provider
// simply because its model tends to produce fewer tokens.
type requestForecast struct {
	inputTokens  int
	outputTokens float64
	confidence   float64
}

type weightedOutput struct {
	sum    float64
	weight float64
}

func (w *weightedOutput) add(output, weight float64) {
	w.sum += output * weight
	w.weight += weight
}

func (w weightedOutput) blend(prior float64) float64 {
	return (w.sum + prior*predictionPriorSamples) / (w.weight + predictionPriorSamples)
}

type outputBucket struct {
	task string
	size int
}

// outputProfile is immutable after loading. It retains aggregates, not rows
// or raw requests. The hierarchy falls back to general demand for new tasks.
type outputProfile struct {
	all    weightedOutput
	sizes  map[int]weightedOutput
	tasks  map[string]weightedOutput
	groups map[outputBucket]weightedOutput
}

func newOutputProfile() *outputProfile {
	return &outputProfile{
		sizes:  make(map[int]weightedOutput),
		tasks:  make(map[string]weightedOutput),
		groups: make(map[outputBucket]weightedOutput),
	}
}

func (p *outputProfile) add(taskName string, input int, output, weight float64) {
	if input <= 0 || !positiveFinite(output) || !positiveFinite(weight) {
		return
	}
	p.all.add(output, weight)
	size := bits.Len(uint(input))
	bySize := p.sizes[size]
	bySize.add(output, weight)
	p.sizes[size] = bySize
	if taskName != "" {
		byTask := p.tasks[taskName]
		byTask.add(output, weight)
		p.tasks[taskName] = byTask
		key := outputBucket{task: taskName, size: size}
		byGroup := p.groups[key]
		byGroup.add(output, weight)
		p.groups[key] = byGroup
	}
}

func (p *outputProfile) forecast(taskName string, input int, maxOutput *int) *requestForecast {
	if p == nil || p.all.weight < predictionMinSamples || input <= 0 || (maxOutput != nil && *maxOutput <= 0) {
		return nil
	}
	size := bits.Len(uint(input))
	output := p.sizes[size].blend(p.all.sum / p.all.weight)
	if taskName != "" {
		output = p.tasks[taskName].blend(output)
		output = p.groups[outputBucket{task: taskName, size: size}].blend(output)
	}
	if maxOutput != nil {
		output = math.Min(output, float64(*maxOutput))
	}
	if !positiveFinite(output) {
		return nil
	}
	return &requestForecast{
		inputTokens:  input,
		outputTokens: math.Max(1, output),
		confidence:   p.all.weight / (p.all.weight + predictionPriorSamples),
	}
}

func positiveFinite(v float64) bool {
	return v > 0 && !math.IsNaN(v) && !math.IsInf(v, 0)
}

func nonnegativeFinite(v float64) bool {
	return v == 0 || positiveFinite(v)
}

func blendPrediction(prior, estimate, confidence float64) float64 {
	return prior + clamp01(confidence)*(estimate-prior)
}

// predictedSpeed estimates completion time from first-token latency and
// throughput. Missing, invalid and non-stream measurements are not invented.
func predictedSpeed(snapshot StatsRow, forecast *requestForecast) (float64, bool) {
	if forecast == nil || !positiveFinite(forecast.outputTokens) || snapshot.TTFTMs == nil || snapshot.TPS == nil ||
		!positiveFinite(*snapshot.TTFTMs) || !positiveFinite(*snapshot.TPS) {
		return 0, false
	}
	duration := *snapshot.TTFTMs + 1000*math.Max(0, forecast.outputTokens-1)/(*snapshot.TPS)
	scaled, ok := logScale(duration, latencyRange[0], latencyRange[1])
	return 1 - scaled, ok
}

// predictedCost uses the same price scale as the legacy feature, with the
// estimated token mix. For this shared workload, ranking by blended unit
// price is equivalent to ranking by total estimated token cost. Do not mix
// in cache discounts here: the existing affinity bonus already covers them.
func predictedCost(entry *Entry, forecast *requestForecast) (float64, bool) {
	if forecast == nil || forecast.inputTokens <= 0 || !positiveFinite(forecast.outputTokens) ||
		entry.IsFree || entry.IsPlan || entry.IsFlatRate || entry.UnitPrice != nil ||
		entry.PriceIn == nil || entry.PriceOut == nil ||
		!nonnegativeFinite(*entry.PriceIn) || !nonnegativeFinite(*entry.PriceOut) {
		return 0, false
	}
	input := float64(forecast.inputTokens)
	output := forecast.outputTokens
	share := input / (input + output)
	price := share*(*entry.PriceIn) + (1-share)*(*entry.PriceOut)
	if price == 0 {
		return 1, true
	}
	scaled, ok := logScale(price, priceRange[0], priceRange[1])
	return 1 - scaled, ok
}

// Fresh measurements and sufficient evidence gradually replace legacy
// features. Stale or sparse observations must not dominate a routing decision.
// The legacy score remains the fallback; hard filters, budget reservations,
// source tiers, and user profile weights are never modified here.
func applyForecast(features *Features, entry *Entry, snapshot StatsRow, forecast *requestForecast, now time.Time) {
	if speed, ok := predictedSpeed(snapshot, forecast); ok && snapshot.LastSuccessAt != nil && snapshot.Samples > 0 {
		age := now.Sub(time.UnixMilli(*snapshot.LastSuccessAt))
		if age >= 0 {
			freshness := math.Exp2(-float64(age) / float64(predictionSpeedHalfLife))
			samples := float64(snapshot.Samples)
			confidence := forecast.confidence * freshness * samples / (samples + predictionPriorSamples)
			features.Speed = blendPrediction(features.Speed, speed, confidence)
		}
	}
	if cost, ok := predictedCost(entry, forecast); ok {
		features.Cost = blendPrediction(features.Cost, cost, forecast.confidence)
	}
}
