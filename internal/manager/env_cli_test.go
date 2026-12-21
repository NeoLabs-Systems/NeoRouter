package manager

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestInvalidEnvCommandsDoNotCreateAnInstall(t *testing.T) {
	for _, tc := range []struct {
		name string
		args []string
	}{
		{"unknown action", []string{"env", "unste", "NAME"}},
		{"empty action", []string{"env", ""}},
		{"missing key", []string{"env", "get"}},
		{"invalid key", []string{"env", "set", "2BAD", "value"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := newTestSetup(t)
			if _, err := runCLI(t, s, tc.args...); err == nil {
				t.Fatal("expected a usage error")
			}
			if _, err := os.Stat(s.env["NEOROUTER_HOME"]); !os.IsNotExist(err) {
				t.Fatalf("invalid command left an install directory: %v", err)
			}
		})
	}
}

func TestEnvUnsetRejectsExtraArgumentsWithoutEditingConfig(t *testing.T) {
	s := newTestSetup(t)
	path := filepath.Join(s.env["NEOROUTER_HOME"], ".env")
	content := "NAME=saved\n"
	writeFile(t, path, content, 0o600)
	_, err := runCLI(t, s, "env", "unset", "NAME", "--typo")
	if err == nil || !strings.Contains(err.Error(), "Usage: neorouter env unset <KEY>") {
		t.Errorf("error = %v, want the unset usage", err)
	}
	if got := readFile(t, path); got != content {
		t.Errorf("env file = %q, want %q", got, content)
	}
}

func TestEnvSetPreservesLiteralMultiWordValues(t *testing.T) {
	s := newTestSetup(t)
	if _, err := runCLI(t, s, "env", "set", "NAME", "some", "--details", "value"); err != nil {
		t.Fatal(err)
	}
	got, err := runCLI(t, s, "env", "get", "NAME")
	if err != nil || strings.TrimSpace(got) != "some --details value" {
		t.Fatalf("env get = %q, err = %v", got, err)
	}
}

func TestEnvGetReadsAHandEditedName(t *testing.T) {
	s := newTestSetup(t)
	writeFile(t, filepath.Join(s.env["NEOROUTER_HOME"], ".env"), "MY-NAME=saved\n", 0o600)
	got, err := runCLI(t, s, "env", "get", "MY-NAME")
	if err != nil || strings.TrimSpace(got) != "saved" {
		t.Fatalf("env get = %q, err = %v", got, err)
	}
}

func TestEnvDetailsFlagShowsUsage(t *testing.T) {
	s := newTestSetup(t)
	got, err := runCLI(t, s, "env", "--details")
	if err != nil || !strings.Contains(got, "neorouter env list") {
		t.Fatalf("env --details = %q, err = %v", got, err)
	}
}
