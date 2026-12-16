package core

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"testing"
)

// TestExitCodePrecedenceLattice pins the fold order that ExitCode implements.
//
// The lattice is the contract: nil is 0, a usable ExitCoder code wins, a zero
// or out-of-range ExitCoder code is "no override", and everything else is the
// generic failure code 1. Rows marked POLICY-CHANGE are the values the opt-in
// ExitCodePolicy can alter; with the default policy they must stay 1.
func TestExitCodePrecedenceLattice(t *testing.T) {
	t.Parallel()

	plain := errors.New("plain")
	exit7, err := NewExitError(7, errors.New("seven"))
	if err != nil {
		t.Fatalf("NewExitError: %v", err)
	}

	exit9, err := NewExitError(9, exit7)
	if err != nil {
		t.Fatalf("NewExitError: %v", err)
	}

	tests := []struct {
		name string
		err  error
		want int
	}{
		{"nil is success", nil, 0},
		{"plain error is 1", plain, 1},
		{"ExitCoder code wins", exit7, 7},
		{"wrapped three deep still wins", fmt.Errorf("a: %w", fmt.Errorf("b: %w", fmt.Errorf("c: %w", exit7))), 7},
		{"zero ExitCoder means no override", zeroExitError{plain}, 1},
		{"foreign code 256 is not success", rawExitError{plain, 256}, 1},
		{"foreign code out of range clamps", rawExitError{plain, -1}, 1},
		{"nested ExitError keeps the outer code", exit9, 9},
		{"join with ExitError first keeps 7", errors.Join(exit7, plain), 7},
		// First-match depth-first: Join(plain, exit7) still finds exit7 at
		// depth 1 of the joined chain, so order does not invert this case.
		{"join with ExitError second keeps 7", errors.Join(plain, exit7), 7},
		// POLICY-CHANGE rows: the default policy must keep these at 1.
		// Canceled/DeadlineExceeded become 130/124 only when a consumer
		// configures ExitCodePolicy.
		{"context canceled defaults to 1", context.Canceled, 1},
		{"deadline exceeded defaults to 1", context.DeadlineExceeded, 1},
		{"ErrCommandTimeout defaults to 1", ErrCommandTimeout, 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := ExitCode(tt.err); got != tt.want {
				t.Errorf("ExitCode(%v) = %d, want %d", tt.err, got, tt.want)
			}
		})
	}
}

// TestSentinelExitCodeSweep proves every documented sentinel maps to a usable
// failure code and that the JSON envelope agrees with the process code. It
// reads the canonical fact table, so a new sentinel is covered by adding its
// row — no hand-counted list can drift.
func TestSentinelExitCodeSweep(t *testing.T) {
	t.Parallel()

	facts := sentinelFacts()
	if len(facts) == 0 {
		t.Fatal("sentinelFacts() is empty")
	}

	for _, fact := range facts {
		t.Run(fact.name, func(t *testing.T) {
			t.Parallel()

			err := fmt.Errorf("wrapped: %w", fact.match)

			code := ExitCode(err)
			if code == 0 {
				t.Errorf("%s (class %s) maps to exit 0; a failure must never look like success", fact.name, fact.class)
			}

			if !isUsableExitCode(code) {
				t.Errorf("%s (class %s) maps to %d, outside the portable 1..255 range", fact.name, fact.class, code)
			}

			var buf bytes.Buffer
			if writeErr := writeJSONError(&buf, err, code); writeErr != nil {
				t.Fatalf("%s: writeJSONError: %v", fact.name, writeErr)
			}

			var envelope jsonErrorEnvelope
			if decErr := json.Unmarshal(buf.Bytes(), &envelope); decErr != nil {
				t.Fatalf("%s: decoding envelope: %v", fact.name, decErr)
			}

			if envelope.Error.Code != code {
				t.Errorf(
					"%s (class %s): envelope code %d != process code %d",
					fact.name,
					fact.class,
					envelope.Error.Code,
					code,
				)
			}

			if envelope.Error.ErrorCode == "" {
				t.Errorf("%s (class %s): envelope error_code is empty", fact.name, fact.class)
			}
		})
	}
}
