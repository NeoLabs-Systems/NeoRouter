package manager

import "testing"

func TestBrowserOpenerUsesReleasePlatformNames(t *testing.T) {
	for _, tc := range []struct{ platform, want string }{
		{"macos", "open"},
		{"linux", "xdg-open"},
		{"windows", "explorer"},
		{"freebsd", "xdg-open"},
	} {
		t.Run(tc.platform, func(t *testing.T) {
			if got := browserOpener(tc.platform); got != tc.want {
				t.Errorf("browser opener on %s = %q, want %q", tc.platform, got, tc.want)
			}
		})
	}
}
