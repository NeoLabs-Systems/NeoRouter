package routing

import "testing"

func TestForecastUsesTaskAndInputSize(t *testing.T) {
	var history []outputObservation
	for i := 0; i < 50; i++ {
		history = append(history,
			outputObservation{task: "chat", inputTokens: 32, outputTokens: 20, weight: 1},
			outputObservation{task: "coding", inputTokens: 2048, outputTokens: 800, weight: 1},
		)
	}
	short := forecastFromHistory(history, "chat", 32, nil)
	long := forecastFromHistory(history, "coding", 2048, nil)
	if short == nil || long == nil || short.outputTokens >= long.outputTokens {
		t.Fatalf("short = %+v, long = %+v", short, long)
	}
	cap := 64
	if got := forecastFromHistory(history, "coding", 2048, &cap); got == nil || got.outputTokens != 64 {
		t.Fatalf("capped forecast = %+v", got)
	}
	if got := forecastFromHistory(nil, "chat", 32, nil); got != nil {
		t.Fatalf("cold-start forecast = %+v, want nil", got)
	}
}

func TestPredictedSpeedChangesWithOutputLength(t *testing.T) {
	fastStart := StatsRow{TTFTMs: floatPtr(300), TPS: floatPtr(40)}
	fastDecode := StatsRow{TTFTMs: floatPtr(1800), TPS: floatPtr(150)}
	for _, tc := range []struct {
		output float64
		first  bool
	}{
		{10, true},
		{1000, false},
	} {
		f := &requestForecast{inputTokens: 100, outputTokens: tc.output}
		a, aOK := predictedSpeed(fastStart, f)
		b, bOK := predictedSpeed(fastDecode, f)
		if !aOK || !bOK || (a > b) != tc.first {
			t.Fatalf("output %v: speed scores %v/%v, valid %v/%v", tc.output, a, b, aOK, bOK)
		}
	}
	if _, ok := predictedSpeed(StatsRow{TTFTMs: floatPtr(300)}, &requestForecast{inputTokens: 100, outputTokens: 10}); ok {
		t.Fatal("predicted speed without measured throughput")
	}
}

func TestPredictedCostChangesWithTokenMix(t *testing.T) {
	cheapInput := &Entry{PriceIn: floatPtr(1), PriceOut: floatPtr(10)}
	cheapOutput := &Entry{PriceIn: floatPtr(5), PriceOut: floatPtr(1)}
	for _, tc := range []struct {
		input  int
		output float64
		first  bool
	}{
		{2000, 20, true},
		{20, 2000, false},
	} {
		f := &requestForecast{inputTokens: tc.input, outputTokens: tc.output}
		a, aOK := predictedCost(cheapInput, f)
		b, bOK := predictedCost(cheapOutput, f)
		if !aOK || !bOK || (a > b) != tc.first {
			t.Fatalf("token mix %+v: cost scores %v/%v, valid %v/%v", tc, a, b, aOK, bOK)
		}
	}
	if _, ok := predictedCost(&Entry{IsPlan: true}, &requestForecast{inputTokens: 100, outputTokens: 10}); ok {
		t.Fatal("plan pricing must continue to use allowance scoring")
	}
}

func TestPredictionHistoryIsLocalAndChatOnly(t *testing.T) {
	f := newFixture(t)
	now := testNow()
	for _, row := range []struct {
		id, user, capability, status string
		output                       int
	}{
		{"own", "u", "chat", "success", 64},
		{"other", "v", "chat", "success", 9000},
		{"media", "u", "embedding", "success", 5000},
		{"error", "u", "chat", "error", 4000},
		{"unknown", "u", "chat", "success", 0},
	} {
		if _, err := f.db.W.Exec(`INSERT INTO requests
			(id, user_id, created_at, api_format, requested_model, status, input_tokens, output_tokens, capability, task)
			VALUES (?, ?, ?, 'openai', 'auto', ?, 100, ?, ?, 'chat')`,
			row.id, row.user, now.UnixMilli(), row.status, row.output, row.capability); err != nil {
			t.Fatalf("insert request: %v", err)
		}
	}
	history := f.svc.predictionHistoryFor("u", now)
	if len(history) != 1 || history[0].outputTokens != 64 {
		t.Fatalf("history = %+v", history)
	}
}
