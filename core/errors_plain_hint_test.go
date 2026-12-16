package core

import (
	"bytes"
	"fmt"
	"testing"

	"github.com/larsartmann/cmdguard/v5/pkg/testutil"
)

// Moved from the root module's errors_hints_render_test.go in the core/root
// split: writePlainErrorHint and isMachineReadableFormat are core internals.
// The fixture CLI runs executor-nil (plain cobra), which is core's default;
// the root module keeps the fang-styled hint rendering tests.

func TestWritePlainErrorHint_SkipsMachineReadableFormat(t *testing.T) {
	t.Parallel()

	cli, err := NewCLI(
		"app", "App", testConfig{},
				WithOutputFormat(output.FormatJSON),
	)
	testutil.AssertNoError(t, err)

	var stderr bytes.Buffer

	cli.RootCommand().SetErr(&stderr)
	cli.writePlainErrorHint(fmt.Errorf("%w: name", ErrRequiredFlag))

	if stderr.Len() != 0 {
		t.Errorf("expected no plain hint for JSON output, got: %s", stderr.String())
	}
}

func TestIsMachineReadableFormat(t *testing.T) {
	t.Parallel()

	readable := []OutputFormat{
		output.FormatJSON,
		output.FormatJSONL,
		output.FormatYAML,
		output.FormatTOML,
	}

	for _, format := range readable {
		if !isMachineReadableFormat(format) {
			t.Errorf("expected %q to be machine-readable", format)
		}
	}

	notReadable := []OutputFormat{"", output.FormatTable, output.FormatCSV}

	for _, format := range notReadable {
		if isMachineReadableFormat(format) {
			t.Errorf("expected %q not to be machine-readable", format)
		}
	}
}
