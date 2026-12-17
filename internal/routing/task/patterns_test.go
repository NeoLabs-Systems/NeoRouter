package task

import "testing"

func TestWordPatternsKeepEachAlternativesBoundary(t *testing.T) {
	p := words("java$", "debug", "repo(s)?$")
	for _, tc := range []struct {
		text         string
		offset, hits int
	}{
		{"java", 0, 1},
		{"JavaScript debugging", 11, 1},
		{"repository", -1, 0},
		{"debugging repos", 0, 2},
		{"élève JAVA?", 8, 1},
	} {
		t.Run(tc.text, func(t *testing.T) {
			if got := p.findIndex(tc.text); got != tc.offset {
				t.Errorf("first match at %d, want %d", got, tc.offset)
			}
			if got := p.hits(tc.text); got != tc.hits {
				t.Errorf("distinct matches %d, want %d", got, tc.hits)
			}
			if got := p.test(tc.text); got != (tc.hits > 0) {
				t.Errorf("test = %v, hits = %d", got, tc.hits)
			}
		})
	}
}
