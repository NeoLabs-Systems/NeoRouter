package httpserver

import "testing"

// TestPickLanguage prefers ?lang=, then Accept-Language, then English.
func TestPickLanguage(t *testing.T) {
	cases := []struct{ lang, header, want string }{
		{"de", "", "de"},
		{"en", "de-DE", "en"},
		{"", "de", "de"},
		{"", "de-AT,de;q=0.9", "de"},
		{"", "en-US", "en"},
		{"", "denmark", "en"},
		{"", "", "en"},
	}
	for _, testCase := range cases {
		if got := PickLanguage(testCase.lang, testCase.header); got != testCase.want {
			t.Fatalf("PickLanguage(%q, %q) = %q, want %q", testCase.lang, testCase.header, got, testCase.want)
		}
	}
}
