package routing

import (
	"encoding/json"
	"math"
	"time"
)

// Providers get slower when their own users are busy, often at the same hours
// every day. Each model keeps how fast it was at each UTC hour of the day, so a
// speed measured at a quiet hour is not trusted unchanged at a busy one.
//
// The bins hold log-means (a twice-as-slow hour counts as much as a twice-as-
// fast one) with weights that fade, so last month's pattern gives way.
const (
	hourSpeedHalfLifeMs = 7 * dayMs
	// Samples an hour needs before its own pattern counts for half.
	hourSpeedPrior = 6.0
	// Total samples (across all hours) before any shift is applied, and how many
	// different hours they must cover.
	hourSpeedMinSamples = 24.0
	hourSpeedMinHours   = 3
	// The largest shift an hour can apply, either way.
	hourSpeedMaxShift = 2.0
)

type hourSpeedBin struct {
	TTFTLog    float64 `json:"t,omitempty"`
	TTFTWeight float64 `json:"tw,omitempty"`
	TPSLog     float64 `json:"s,omitempty"`
	TPSWeight  float64 `json:"sw,omitempty"`
	At         int64   `json:"at,omitempty"`
}

type hourSpeed [24]hourSpeedBin

func (b hourSpeedBin) fade(now time.Time) float64 {
	if b.At == 0 || now.UnixMilli() <= b.At {
		return 1
	}
	return pow(0.5, float64(now.UnixMilli()-b.At)/float64(hourSpeedHalfLifeMs))
}

// record adds one measurement to the hour it was taken in.
func (h *hourSpeed) record(ttftMs, tps *float64, now time.Time) {
	hour := now.UTC().Hour()
	bin := &h[hour]
	fade := bin.fade(now)
	bin.TTFTWeight *= fade
	bin.TPSWeight *= fade
	if ttftMs != nil && positiveFinite(*ttftMs) {
		bin.TTFTWeight++
		bin.TTFTLog += (math.Log(*ttftMs) - bin.TTFTLog) / bin.TTFTWeight
	}
	if tps != nil && positiveFinite(*tps) {
		bin.TPSWeight++
		bin.TPSLog += (math.Log(*tps) - bin.TPSLog) / bin.TPSWeight
	}
	bin.At = now.UnixMilli()
}

// deviations is each hour's log distance from the model's overall speed, with
// neighbouring hours lending a little evidence and thin hours pulled towards
// no difference. ok is false while there is too little to go on.
func (h *hourSpeed) deviations(now time.Time, tps bool) (out [24]float64, ok bool) {
	var means, weights [24]float64
	total, sum := 0.0, 0.0
	hours := 0
	for i, bin := range h {
		fade := bin.fade(now)
		mean, weight := bin.TTFTLog, bin.TTFTWeight*fade
		if tps {
			mean, weight = bin.TPSLog, bin.TPSWeight*fade
		}
		if weight <= 0 || math.IsNaN(mean) {
			continue
		}
		means[i], weights[i] = mean, weight
		total += weight
		sum += mean * weight
		if weight >= 1 {
			hours++
		}
	}
	if total < hourSpeedMinSamples || hours < hourSpeedMinHours {
		return out, false
	}
	overall := sum / total
	for i := range out {
		near, nearWeight := 0.0, 0.0
		for k, kernel := range [3]float64{0.25, 0.5, 0.25} {
			j := (i + k - 1 + 24) % 24
			w := kernel * weights[j]
			near += (means[j] - overall) * w
			nearWeight += w
		}
		if nearWeight <= 0 {
			continue
		}
		limit := math.Log(hourSpeedMaxShift)
		deviation := near / nearWeight * (nearWeight / (nearWeight + hourSpeedPrior*0.5))
		out[i] = math.Max(-limit, math.Min(limit, deviation))
	}
	return out, true
}

// shift is how much faster (tps, >1) or slower to answer (ttft, >1) the model
// usually is at `now`'s hour than at the hour `measuredAt` fell in.
func (h *hourSpeed) shift(measuredAt int64, now time.Time, tps bool) float64 {
	if measuredAt <= 0 {
		return 1
	}
	from := time.UnixMilli(measuredAt).UTC().Hour()
	to := now.UTC().Hour()
	if from == to {
		return 1
	}
	deviations, ok := h.deviations(now, tps)
	if !ok {
		return 1
	}
	return math.Exp(deviations[to] - deviations[from])
}

// Factors is the model's usual speed at each UTC hour relative to its own
// average (1.2 = 20% more tokens per second), or nil while there is too little
// to tell.
func (h *hourSpeed) factors(now time.Time) []float64 {
	deviations, ok := h.deviations(now, true)
	if !ok {
		return nil
	}
	out := make([]float64, 24)
	for i, deviation := range deviations {
		out[i] = round2(math.Exp(deviation))
	}
	return out
}

func (h *hourSpeed) marshal() string {
	if h == nil {
		return "[]"
	}
	empty := true
	for _, bin := range h {
		if bin.At != 0 {
			empty = false
			break
		}
	}
	if empty {
		return "[]"
	}
	data, err := json.Marshal(h)
	if err != nil {
		return "[]"
	}
	return string(data)
}

func parseHourSpeed(raw string) hourSpeed {
	var h hourSpeed
	if raw == "" || raw == "[]" {
		return h
	}
	var bins []hourSpeedBin
	if err := json.Unmarshal([]byte(raw), &bins); err != nil {
		return h
	}
	copy(h[:], bins)
	return h
}

// atThisHour is the record as routing should read it now: its speed
// measurements moved from the hour they were taken to this one.
func atThisHour(row StatsRow, now time.Time) StatsRow {
	if row.LastSuccessAt == nil {
		return row
	}
	at := *row.LastSuccessAt
	if row.TPS != nil {
		value := *row.TPS * row.hourSpeed.shift(at, now, true)
		row.TPS = &value
	}
	if row.TTFTMs != nil {
		value := *row.TTFTMs * row.hourSpeed.shift(at, now, false)
		row.TTFTMs = &value
	}
	if row.streamSpeed.at > 0 {
		if row.streamSpeed.tps != nil {
			value := *row.streamSpeed.tps * row.hourSpeed.shift(row.streamSpeed.at, now, true)
			row.streamSpeed.tps = &value
		}
		if row.streamSpeed.ttftMs != nil {
			value := *row.streamSpeed.ttftMs * row.hourSpeed.shift(row.streamSpeed.at, now, false)
			row.streamSpeed.ttftMs = &value
		}
	}
	return row
}
