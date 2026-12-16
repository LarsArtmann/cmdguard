package core

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"
)

// OutputFormat returns the resolved output format from the --output flag.
// If no format was configured, returns FormatTable.
func (cli *CLI[T]) OutputFormat() OutputFormat {
	if cli.spec.outputFormat == "" {
		return FormatTable
	}

	return cli.spec.outputFormat
}

// SetOutputFormat sets the output format at runtime.
func (cli *CLI[T]) SetOutputFormat(format OutputFormat) {
	cli.spec.outputFormat = format
}

// initOutputFlag sets up the --output flag with help derived from the core
// format enum. The names are sorted, so the help text and the describe
// contract stay byte-stable across processes; the root module's drift test
// pins the enum against go-output's live registry.
func (cli *CLI[T]) initOutputFlag() {
	if cli.spec.outputFormat == "" {
		return
	}

	help := fmt.Sprintf("Output format (%s)", strings.Join(OutputFormatNames(), ", "))
	cli.AddGlobalFlag("output", "o", string(cli.spec.outputFormat), help)
}

// parseOutputFlag resolves the --output flag value after cobra parses flags.
func (cli *CLI[T]) parseOutputFlag(c *cobra.Command) error {
	if cli.spec.outputFormat == "" {
		return nil
	}

	formatStr, _ := c.Flags().GetString("output")

	if formatStr == "" {
		return nil
	}

	format, err := ParseOutputFormat(formatStr)
	if err != nil {
		return fmt.Errorf("%w: %q is not a valid output format", ErrUnsupportedFormat, formatStr)
	}

	cli.spec.outputFormat = format

	return nil
}
