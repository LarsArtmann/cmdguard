package core

import (
	"context"
	"io"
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

func TestOutputFlagInvalidValueFailsWithSentinel(t *testing.T) {
	t.Parallel()

	cli, err := NewCLI("out-invalid", "Output flag invalid", reuseConfig{},
		WithOutputFormatName(string(FormatJSON)),
		WithRootHandler(func(_ context.Context, _ *reuseConfig) error { return nil }),
	)
	testutil.AssertNoError(t, err)
	cli.RootCommand().SetOut(io.Discard)
	cli.RootCommand().SetErr(io.Discard)

	err = cli.ExecuteWithArgs(context.Background(), []string{"--output", "no-such-format"})
	testutil.AssertExpectedError(t, err)
	testutil.AssertErrorIs(t, err, ErrUnsupportedFormat)
}
