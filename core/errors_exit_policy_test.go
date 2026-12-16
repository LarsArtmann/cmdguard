package core

import (
	"context"
	"errors"
	"fmt"
	"os"
	"slices"
	"syscall"
	"testing"
)

func TestExitCodePolicyFold(t *testing.T) {
	t.Parallel()

	plain := errors.New("plain")
	exit7, err := NewExitError(7, errors.New("seven"))
	if err != nil {
		t.Fatalf("NewExitError: %v", err)
	}

	tests := []struct {
		name   string
		policy ExitCodePolicy
		err    error
		sig    os.Signal
		want   int
	}{
		{
			name:   "zero policy is the default: every failure is 1",
			policy: ExitCodePolicy{OnTimeout: 0, ByClass: nil, OnCancel: nil},
			err:    plain,
			sig:    nil,
			want:   1,
		},
		{
			name:   "nil error is success under any policy",
			policy: ExitCodePolicy{OnTimeout: 124, ByClass: nil, OnCancel: nil},
			err:    nil,
			sig:    nil,
			want:   0,
		},
		{
			name:   "SIGINT maps to 130",
			policy: ExitCodePolicy{OnTimeout: 0, ByClass: nil, OnCancel: map[os.Signal]int{syscall.SIGINT: 130}},
			err:    context.Canceled,
			sig:    syscall.SIGINT,
			want:   130,
		},
		{
			name:   "SIGTERM maps to 143",
			policy: ExitCodePolicy{OnTimeout: 0, ByClass: nil, OnCancel: map[os.Signal]int{syscall.SIGTERM: 143}},
			err:    context.Canceled,
			sig:    syscall.SIGTERM,
			want:   143,
		},
		{
			name:   "unmapped signal stays 1",
			policy: ExitCodePolicy{OnTimeout: 0, ByClass: nil, OnCancel: map[os.Signal]int{syscall.SIGINT: 130}},
			err:    context.Canceled,
			sig:    syscall.SIGTERM,
			want:   1,
		},
		{
			name:   "timeout maps to 124",
			policy: ExitCodePolicy{OnTimeout: 124, ByClass: nil, OnCancel: nil},
			err:    fmt.Errorf("wrapped: %w", ErrCommandTimeout),
			sig:    nil,
			want:   124,
		},
		{
			name:   "deadline exceeded maps to 124",
			policy: ExitCodePolicy{OnTimeout: 124, ByClass: nil, OnCancel: nil},
			err:    fmt.Errorf("wrapped: %w", context.DeadlineExceeded),
			sig:    nil,
			want:   124,
		},
		{
			name:   "class map maps a flag error to 2",
			policy: ExitCodePolicy{OnTimeout: 0, ByClass: map[string]int{"flag": 2}, OnCancel: nil},
			err:    fmt.Errorf("wrapped: %w", ErrRequiredFlag),
			sig:    nil,
			want:   2,
		},
		{
			name:   "unknown class is a class like any other",
			policy: ExitCodePolicy{OnTimeout: 0, ByClass: map[string]int{"unknown": 9}, OnCancel: nil},
			err:    plain,
			sig:    nil,
			want:   9,
		},
		{
			name:   "ExitCoder beats the policy",
			policy: ExitCodePolicy{OnTimeout: 124, ByClass: map[string]int{"command": 2}, OnCancel: nil},
			err:    exit7,
			sig:    nil,
			want:   7,
		},
		{
			name:   "out-of-range policy code is ignored",
			policy: ExitCodePolicy{OnTimeout: 0, ByClass: map[string]int{"flag": 256}, OnCancel: nil},
			err:    fmt.Errorf("wrapped: %w", ErrRequiredFlag),
			sig:    nil,
			want:   1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := tt.policy.ExitCode(tt.err, tt.sig); got != tt.want {
				t.Errorf("ExitCodePolicy.ExitCode(%v, %v) = %d, want %d", tt.err, tt.sig, got, tt.want)
			}
		})
	}
}

// TestExitCodeClassPartition proves the envelope classes partition the sentinel
// space: every sentinel belongs to exactly one class, every class can receive a
// distinct portable code, and a ByClass map covering the live class set resolves
// every sentinel.
func TestExitCodeClassPartition(t *testing.T) {
	t.Parallel()

	facts := sentinelFacts()

	classes := make(map[string]struct{})
	codes := make(map[string]struct{})

	for _, fact := range facts {
		if fact.class == "" {
			t.Errorf("%s has an empty class", fact.name)
		}

		if fact.code == "" {
			t.Errorf("%s has an empty machine error code", fact.name)
		}

		if _, dup := codes[fact.code]; dup {
			t.Errorf("machine error code %q appears more than once; codes must be unique", fact.code)
		}

		codes[fact.code] = struct{}{}
		classes[fact.class] = struct{}{}
	}

	sortedClasses := make([]string, 0, len(classes))
	for class := range classes {
		sortedClasses = append(sortedClasses, class)
	}

	slices.Sort(sortedClasses)

	for _, class := range sortedClasses {
		if !slices.Contains(referenceClassOrder, class) {
			t.Errorf(
				"class %q is live but missing from referenceClassOrder; the generated reference would drop it",
				class,
			)
		}
	}

	if len(sortedClasses)+1 > 255 {
		t.Fatalf("%d live classes cannot receive distinct codes in 1..255", len(sortedClasses))
	}

	// Assign distinct codes 2..n+1 so no two classes share a code: a shared
	// code would make the exit status ambiguous about which class fired.
	policy := ExitCodePolicy{OnTimeout: 0, ByClass: make(map[string]int, len(sortedClasses)), OnCancel: nil}
	for i, class := range sortedClasses {
		policy.ByClass[class] = 2 + i
	}

	seen := make(map[int]string, len(sortedClasses))
	for _, class := range sortedClasses {
		code := policy.ByClass[class]
		if other, dup := seen[code]; dup {
			t.Errorf("classes %q and %q both map to %d", other, class, code)
		}

		seen[code] = class
	}

	for _, fact := range facts {
		got := policy.ExitCode(fmt.Errorf("wrapped: %w", fact.match), nil)
		if got != policy.ByClass[fact.class] {
			t.Errorf("%s (class %s): code %d, want %d", fact.name, fact.class, got, policy.ByClass[fact.class])
		}
	}
}
