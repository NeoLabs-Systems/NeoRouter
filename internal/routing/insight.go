package routing

import (
	"math"
	"sort"
	"time"
)

// What routing learned about one person's demand, for the Learned view: the
// weekly rhythm free allowances are paced by, and how long the answers to their
// prompts tend to be (the forecasts completion times are estimated from).
// Read-only views of the same aggregates routing decides on.

// OutputRow is one expected answer length: for a task, a prompt size or both.
type OutputRow struct {
	Task string `json:"task,omitempty"`
	// Size is the prompt-size bucket: prompts of up to 2^Size tokens (and more
	// than 2^(Size-1)).
	Size int `json:"size,omitempty"`
	// Tokens is the expected answer length, blended towards the broader
	// estimate while evidence is thin.
	Tokens float64 `json:"tokens"`
	// Weight is the time-decayed number of answers behind it.
	Weight float64 `json:"weight"`
}

// DemandInsight is the learned demand of one person.
type DemandInsight struct {
	// Week is each hour of the week's share of requests, by UTC weekday
	// (0 = Sunday) × 24 + hour, summing to 1. Empty without history.
	Week []float64 `json:"week"`
	// Samples is the time-decayed number of chat answers forecasts learn from.
	Samples float64 `json:"samples"`
	// Confidence is how far forecasts have moved from the general prior, 0–1.
	Confidence float64 `json:"confidence"`
	// Ready says whether there is enough history to forecast at all.
	Ready   bool        `json:"ready"`
	Typical float64     `json:"typical"`
	ByTask  []OutputRow `json:"byTask"`
	BySize  []OutputRow `json:"bySize"`
	Groups  []OutputRow `json:"groups"`
}

// MemorySettings are the constants that decide how fast routing forgets and
// how much evidence it wants, for the Learned view's advanced part.
type MemorySettings struct {
	OutcomeHalfLifeHours float64 `json:"outcomeHalfLifeHours"`
	PenaltyHalfLifeMins  float64 `json:"penaltyHalfLifeMinutes"`
	DemandWindowDays     float64 `json:"demandWindowDays"`
	DemandHalfLifeDays   float64 `json:"demandHalfLifeDays"`
	PriorSamples         float64 `json:"priorSamples"`
	MinSamples           int     `json:"minSamples"`
	HistoryLimit         int     `json:"historyLimit"`
	RhythmBlend          float64 `json:"rhythmBlend"`
	// Speed by hour of day.
	HourHalfLifeDays float64 `json:"hourHalfLifeDays"`
	HourMinSamples   float64 `json:"hourMinSamples"`
	// Value for money: how much better a pricier model must be (shares of
	// quality) on the balanced style.
	ValueSimilar     float64 `json:"valueSimilar"`
	ValuePerDoubling float64 `json:"valuePerDoubling"`
	ValueTenX        float64 `json:"valueTenX"`
	ValueBarMax      float64 `json:"valueBarMax"`
}

// Memory is the routing memory's constants.
func Memory() MemorySettings {
	return MemorySettings{
		OutcomeHalfLifeHours: float64(outcomeHalfLifeMs) / float64(hourMs),
		PenaltyHalfLifeMins:  float64(penaltyHalfLifeMs) / float64(minuteMs),
		DemandWindowDays:     float64(policyHistoryMs) / float64(dayMs),
		DemandHalfLifeDays:   float64(policyHistoryHalfLifeMs) / float64(dayMs),
		PriorSamples:         policyOutputPriorSamples,
		MinSamples:           predictionMinSamples,
		HistoryLimit:         predictionHistoryLimit,
		RhythmBlend:          policyProfileBlend,
		HourHalfLifeDays:     float64(hourSpeedHalfLifeMs) / float64(dayMs),
		HourMinSamples:       hourSpeedMinSamples,
		ValueSimilar:         similarQuality,
		ValuePerDoubling:     valuePerDoubling,
		ValueTenX:            round2(valueBar(float64Ptr(10), float64Ptr(1), valueCostShare)),
		ValueBarMax:          valueBarMax,
	}
}

// DemandInsight is what routing learned about userID's demand.
func (s *Service) DemandInsight(userID string, now time.Time) DemandInsight {
	out := DemandInsight{Week: []float64{}, ByTask: []OutputRow{}, BySize: []OutputRow{}, Groups: []OutputRow{}}
	profile := s.demand.profile(userID, now, true)
	if profile == nil {
		return out
	}
	if len(profile.requests.values) == 168 && profile.total.weight > 0 {
		// The stored shape is blended with an even week; undo that for display.
		even := (1 - policyProfileBlend) / 168
		week := make([]float64, 168)
		sum := 0.0
		for i, value := range profile.requests.values {
			week[i] = math.Max(0, (value-even)/policyProfileBlend)
			sum += week[i]
		}
		if sum > 0 {
			for i := range week {
				week[i] /= sum
			}
			out.Week = week
		}
	}
	chat := profile.chat
	if chat == nil || chat.all.weight <= 0 {
		return out
	}
	overall := chat.all.mean()
	out.Samples = round2(chat.all.weight)
	out.Confidence = round2(chat.all.weight / (chat.all.weight + policyOutputPriorSamples))
	out.Ready = chat.all.weight >= predictionMinSamples
	out.Typical = math.Round(overall)
	byTask := map[string]float64{}
	for name, value := range chat.tasks {
		tokens := value.blend(overall)
		byTask[name] = tokens
		out.ByTask = append(out.ByTask, OutputRow{Task: name, Tokens: math.Round(tokens), Weight: round2(value.weight)})
	}
	for size, value := range chat.sizes {
		out.BySize = append(out.BySize, OutputRow{Size: size, Tokens: math.Round(value.blend(overall)), Weight: round2(value.weight)})
	}
	for key, value := range chat.groups {
		// The same chain forecasts follow: overall → prompt size → task → both.
		prior := chat.sizes[key.size].blend(overall)
		if task, ok := chat.tasks[key.task]; ok {
			prior = task.blend(prior)
		}
		out.Groups = append(out.Groups, OutputRow{Task: key.task, Size: key.size, Tokens: math.Round(value.blend(prior)), Weight: round2(value.weight)})
	}
	sort.Slice(out.ByTask, func(i, j int) bool { return out.ByTask[i].Weight > out.ByTask[j].Weight })
	sort.Slice(out.BySize, func(i, j int) bool { return out.BySize[i].Size < out.BySize[j].Size })
	sort.Slice(out.Groups, func(i, j int) bool {
		if out.Groups[i].Task != out.Groups[j].Task {
			return out.Groups[i].Task < out.Groups[j].Task
		}
		return out.Groups[i].Size < out.Groups[j].Size
	})
	return out
}

// StreamSpeed is the streaming measurement completion forecasts use: time to
// the first token and writing speed, with how much and how fresh the evidence is.
type StreamSpeed struct {
	TTFTMs     *float64
	TPS        *float64
	Samples    float64
	At         int64
	Confidence float64
}

// StreamSpeed is the row's streaming measurement as of now.
func (r StatsRow) StreamSpeed(now time.Time) StreamSpeed {
	return StreamSpeed{
		TTFTMs:     r.streamSpeed.ttftMs,
		TPS:        r.streamSpeed.tps,
		Samples:    r.streamSpeed.samples,
		At:         r.streamSpeed.at,
		Confidence: r.streamSpeed.confidence(now),
	}
}

func round2(v float64) float64 {
	return math.Round(v*100) / 100
}

// SpeedByHour is the model's usual speed at each UTC hour against its own
// average (1.2 = 20% more tokens per second), or nil while too little is known.
func (r StatsRow) SpeedByHour(now time.Time) []float64 {
	return r.hourSpeed.factors(now)
}
