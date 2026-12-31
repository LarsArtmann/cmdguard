package core

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"io"
	"os"
	"testing"

	"github.com/larsartmann/cmdguard/core/testutil"
)

func TestOutputFlagAcrossRepeatedExecutes(t *testing.T) {
	t.Parallel()

	var seen []OutputFormat

	var cli *CLI[reuseConfig]

	cli, err := NewCLI("out-reuse", "Output flag reuse", reuseConfig{},
		WithOutputFormatName(string(FormatJSON)),
		WithRootHandler(func(_ context.Context, _ *reuseConfig) error {
			seen = append(seen, cli.OutputFormat())

			return nil
		}),
	)
	testutil.AssertNoError(t, err)
	cli.RootCommand().SetOut(io.Discard)
	cli.RootCommand().SetErr(io.Discard)

	runs := []struct {
		name string
		args []string
		want OutputFormat
	}{
		{name: "explicit flag", args: []string{"--output", "yaml"}, want: FormatYAML},
		{name: "default after an explicit run", args: nil, want: FormatJSON},
		{name: "shorthand flag", args: []string{"-o", "table"}, want: FormatTable},
		{name: "default again", args: nil, want: FormatJSON},
	}

	for _, run := range runs {
		testutil.AssertNoError(t, cli.ExecuteWithArgs(context.Background(), run.args))
	}

	if len(seen) != len(runs) {
		t.Fatalf("handler ran %d time(s), want %d", len(seen), len(runs))
	}

	for i, run := range runs {
		if seen[i] != run.want {
			t.Fatalf("run %d (%s): handler saw output format %q, want %q", i+1, run.name, seen[i], run.want)
		}
	}
}

// TestOutputFlagInvalidValueJSONEnvelope pins the machine contract for a bad
// --output value: the sentinel reaches the caller and the JSON envelope carries
// the stable error code, even though the configured format made the envelope
// the only thing printed.
//
//nolint:paralleltest // os.Stderr manipulation
func TestOutputFlagInvalidValueJSONEnvelope(t *testing.T) {
	cli, err := NewCLI("out-invalid", "Output flag invalid", reuseConfig{},
		WithOutputFormatName(string(FormatJSON)),
		WithRootHandler(func(_ context.Context, _ *reuseConfig) error { return nil }),
	)
	testutil.AssertNoError(t, err)
	cli.RootCommand().SetOut(io.Discard)
	cli.RootCommand().SetErr(io.Discard)

	oldStderr := os.Stderr

	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("pipe: %v", err)
	}

	os.Stderr = w

	execErr := cli.ExecuteWithArgs(t.Context(), []string{"--output", "no-such-format"})

	w.Close()
	os.Stderr = oldStderr

	var buf bytes.Buffer

	_, _ = buf.ReadFrom(r)
	_ = r.Close()

	testutil.AssertExpectedError(t, execErr)
	testutil.AssertErrorIs(t, execErr, ErrUnsupportedFormat)

	var envelope jsonErrorEnvelope

	testutil.AssertNoError(t, json.Unmarshal(buf.Bytes(), &envelope))

	if envelope.Error.ErrorCode != "unsupported_format" {
		t.Fatalf("error_code = %q, want unsupported_format (envelope: %s)", envelope.Error.ErrorCode, buf.String())
	}
}
