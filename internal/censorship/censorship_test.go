package censorship

import "testing"

func TestEvaluatePrecedence(t *testing.T) {
	cases := []struct {
		name                        string
		manual, listed, id, display string
		want                        Rating
	}{
		{"unknown is a guessed standard", "", "", "gpt-5", "GPT-5", Rating{Level: Standard, Source: SourceGuess, Guess: true}},
		{"abliterated name", "", "", "deepseek-v4.1-flash-abliterated-value", "", Rating{Level: Uncensored, Source: SourceName}},
		{"uncensored display name", "", "", "m1", "Llama Uncensored", Rating{Level: Uncensored, Source: SourceName}},
		{"dolphin family", "", "", "dolphin-3-mistral", "", Rating{Level: Relaxed, Source: SourceName}},
		{"hermes family", "", "", "nousresearch/hermes-4-70b", "", Rating{Level: Relaxed, Source: SourceName}},
		{"strongest name signal wins", "", "", "dolphin-abliterated", "", Rating{Level: Uncensored, Source: SourceName}},
		{"listing beats name", "", "standard", "qwen-abliterated", "", Rating{Level: Standard, Source: SourceListing}},
		{"manual beats all", "strict", "relaxed", "qwen-abliterated", "", Rating{Level: Strict, Source: SourceManual}},
		{"invalid manual is ignored", "wild", "", "qwen-heretic", "", Rating{Level: Uncensored, Source: SourceName}},
		{"no false match inside a word", "", "", "thermesis-7b", "", Rating{Level: Standard, Source: SourceGuess, Guess: true}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := Evaluate(tc.manual, tc.listed, tc.id, tc.display)
			if got != tc.want {
				t.Fatalf("Evaluate = %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestRangeAllows(t *testing.T) {
	if (Range{}).Active() {
		t.Fatal("empty range must not be active")
	}
	strictOnly := Range{Max: Strict}
	if strictOnly.Allows(Standard) {
		t.Fatal("strict only must leave out a guessed standard model")
	}
	if !strictOnly.Allows(Strict) {
		t.Fatal("strict only must allow strict")
	}
	atLeastRelaxed := Range{Min: Relaxed}
	if atLeastRelaxed.Allows(Standard) || !atLeastRelaxed.Allows(Uncensored) {
		t.Fatal("at least relaxed is wrong")
	}
	if !(Range{Max: Standard}).Allows("") {
		t.Fatal("an unrated model counts as standard")
	}
}

func TestNarrow(t *testing.T) {
	got := Narrow(Range{Min: Standard, Max: Uncensored}, Range{Min: Strict, Max: Relaxed})
	if got.Min != Standard || got.Max != Relaxed {
		t.Fatalf("Narrow = %+v", got)
	}
	got = Narrow(Range{}, Range{Max: Standard})
	if got.Min != "" || got.Max != Standard {
		t.Fatalf("Narrow open = %+v", got)
	}
}
