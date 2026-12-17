package v5

import (
	"bytes"
	"errors"
	"fmt"
	"strings"
	"testing"

	"charm.land/fang/v2"
)

func TestWithUsageFooter(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		err         error
		wantFooters int
	}{
		{
			name: "wrapped parse failure gets the footer fang cannot see",
			err: fmt.Errorf(
				"%w: parsing flags for command %q: unknown flag: --verbos",
				ErrFlagParseFailed,
				"greet",
			),
			wantFooters: 1,
		},
		{
			name:        "a message fang already recognizes is not printed twice",
			err:         fmt.Errorf("unknown flag: --verbos (%w)", ErrFlagParseFailed),
			wantFooters: 1,
		},
		{
			name:        "any other failure has no footer",
			err:         errors.New("something unexpected"),
			wantFooters: 0,
		},
		{
			name:        "another sentinel has no footer",
			err:         fmt.Errorf("%w: name", ErrRequiredFlag),
			wantFooters: 0,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var buf bytes.Buffer

			withUsageFooter(writeErrorWithHint)(&buf, fang.Styles{}, tc.err)

			if got := strings.Count(buf.String(), "for usage."); got != tc.wantFooters {
				t.Errorf("usage footer printed %d time(s), want %d; output:\n%s", got, tc.wantFooters, buf.String())
			}
		})
	}
}

// TestFangUsagePrefixesMatchFang pins the mirrored prefix list against fang:
// fang prints its usage footer for every prefix the mirror declares, so a
// fang release that drops or renames one fails here instead of double-printing
// or losing the footer silently.
func TestFangUsagePrefixesMatchFang(t *testing.T) {
	t.Parallel()

	for _, prefix := range fangUsagePrefixes() {
		t.Run(prefix, func(t *testing.T) {
			t.Parallel()

			var buf bytes.Buffer

			fang.DefaultErrorHandler(&buf, fang.Styles{}, errors.New(prefix+" --x"))

			assertStringContains(t, buf.String(), "for usage.")
		})
	}
}

func TestWithUsageFooter_ComposesWithFangDefault(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer

	withUsageFooter(fang.DefaultErrorHandler)(&buf, fang.Styles{},
		fmt.Errorf("%w: unknown shorthand flag: 'z' in -z", ErrFlagParseFailed))

	assertStringContains(t, buf.String(), "unknown shorthand flag: 'z' in -z.")

	if strings.Count(buf.String(), "for usage.") != 1 {
		t.Errorf("expected exactly one usage footer, got:\n%s", buf.String())
	}
}
