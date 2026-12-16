package v5

import (
	"context"
	"testing"

	core "github.com/larsartmann/cmdguard/core"
	output "github.com/larsartmann/go-output"

	"github.com/larsartmann/cmdguard/v5/pkg/testutil"
)

type outputTestConfig struct {
	Name string `flag:"name" short:"n" default:"world" help:"Name"`
}

func TestWithOutputFormat(t *testing.T) {
	t.Parallel()

	t.Run("default_format_when_not_enabled", func(t *testing.T) {
		t.Parallel()

		cli, err := NewCLI("test", "test", outputTestConfig{})
		testutil.AssertNoError(t, err)

		format := cli.OutputFormat()
		testutil.AssertEqual(t, core.FormatTable, format)
	})

	t.Run("default_format_from_option", func(t *testing.T) {
		t.Parallel()

		cli, err := NewCLI(
			"test", "test", outputTestConfig{},
			WithOutputFormat(output.FormatJSON),
		)
		testutil.AssertNoError(t, err)

		format := cli.OutputFormat()
		testutil.AssertEqual(t, core.FormatJSON, format)
	})

	t.Run("set_format_at_runtime", func(t *testing.T) {
		t.Parallel()

		cli, err := NewCLI(
			"test", "test", outputTestConfig{},
			WithOutputFormat(output.FormatTable),
		)
		testutil.AssertNoError(t, err)

		cli.SetOutputFormat(core.FormatCSV)

		format := cli.OutputFormat()
		testutil.AssertEqual(t, core.FormatCSV, format)
	})

	t.Run("output_flag_parsed_from_args", func(t *testing.T) {
		t.Parallel()

		cli, err := NewCLI(
			"test", "test", outputTestConfig{},
			WithOutputFormat(output.FormatTable),
		)
		testutil.AssertNoError(t, err)

		resolved := ""

		cmd, err := NewCommand(
			"show",
			NoFlags{},
			func(_ context.Context, _ *outputTestConfig, _ NoFlags) error {
				resolved = string(cli.OutputFormat())

				return nil
			},
			WithShort("show something"),
		)
		testutil.AssertNoError(t, err)

		err = AddCommand(cli, cmd)
		testutil.AssertNoError(t, err)

		err = cli.ExecuteWithArgs(context.Background(), []string{"show", "--output", "json"})
		testutil.AssertNoError(t, err)

		testutil.AssertEqual(t, "json", resolved)
	})
}
