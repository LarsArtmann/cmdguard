package v5

import (
	"strings"
	"testing"
)

// testConfig is the minimal config struct for wrapper-module tests that only
// exercise CLI construction and rendering behavior (fang styling, error
// hints). The flag-engine tests live in the core module and have their own.
type testConfig struct {
	Name string
}

// assertStringContains fails when s is missing any of the substrings.
func assertStringContains(t *testing.T, s string, substrings ...string) {
	t.Helper()

	for _, sub := range substrings {
		if !strings.Contains(s, sub) {
			t.Errorf("expected %q to contain %q", s, sub)
		}
	}
}

// jsonErrorEnvelope decodes the machine-readable error envelope the CLI
// writes to stderr for --output json style formats. Mirrors the core struct;
// test-local so the root module does not export envelope plumbing.
type jsonErrorEnvelope struct {
	Error struct {
		Type      string `json:"type"`
		Message   string `json:"message"`
		Hint      string `json:"hint,omitempty"`
		ErrorCode string `json:"error_code,omitempty"`
		Code      int    `json:"code,omitempty"`
	} `json:"error"`
}
