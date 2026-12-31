package providers

import "testing"

// The branch host decides where the stored key goes, and it is not covered by
// the "enter the key again" rule for a changed base URL: it must stay on Neon.
func TestNeonHostStaysOnNeon(t *testing.T) {
	registry, err := Load(nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	def, _ := registry.Get("neon")
	const host = "br-winter-pond-aptw82ef-api.ai.c-2.us-east-2.aws.neon.tech"
	for value, valid := range map[string]bool{
		host:                             true,
		" https://" + host + "/ ":        true,
		"https://" + host + "/v1":        true,
		"":                               false,
		"http://" + host:                 false,
		"evil.example":                   false,
		"evil.example/" + host:           false,
		host + ".evil.example":           false,
		host + "/@evil.example":          false,
		"user@evil.example#" + host:      false,
		"br-x-api.ai.evil.com/neon.tech": false,
		"ep-cool-name.c-2.us-east-2.aws.neon.tech": false,
	} {
		err := validateInput(def, "k", "", map[string]any{"host": value})
		if (err == nil) != valid {
			t.Errorf("host %q: err = %v, want valid %v", value, err, valid)
		}
	}
}
