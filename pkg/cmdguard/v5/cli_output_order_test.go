package v5

import (
	"slices"
	"strings"
	"testing"

	output "github.com/larsartmann/go-output"

	"github.com/larsartmann/cmdguard/v5/pkg/testutil"
)

func TestOutputFlagUsageListsFormatsSorted(t *testing.T) {
	t.Parallel()

	t.Run("usage_matches_sorted_registered_formats", func(t *testing.T) {
		t.Parallel()

		cli, err := NewCLI(
			"test", "test", outputTestConfig{},
			WithOutputFormat(output.FormatJSON),
		)
		testutil.AssertNoError(t, err)

		flag := cli.RootCommand().PersistentFlags().Lookup("output")
		testutil.AssertNotNil(t, flag)

		if flag == nil {
			t.Fatalf("output flag not registered on root command")
		}

		usage := flag.Usage

		if got := strings.Count(usage, "(") + strings.Count(usage, ")"); got != 2 {
			t.Fatalf("usage %q contains %d parenthesis characters, want exactly one parenthesised list", usage, got)
		}

		list := usage[strings.Index(usage, "(")+1 : strings.LastIndex(usage, ")")]
		names := strings.Split(list, ", ")

		if !slices.IsSorted(names) {
			t.Fatalf("output formats in usage %q are not sorted: %v", usage, names)
		}

		formats := output.RegisteredTableMarshalFormats()
		expected := make([]string, 0, len(formats))
		for _, f := range formats {
			expected = append(expected, string(f))
		}
		slices.Sort(expected)

		testutil.AssertStringSlicesEqual(t, names, expected, "output formats in --output usage")
	})

	t.Run("usage_identical_across_independent_clis", func(t *testing.T) {
		t.Parallel()

		var first string

		for i := range 25 {
			cli, err := NewCLI(
				"test", "test", outputTestConfig{},
				WithOutputFormat(output.FormatJSON),
			)
			testutil.AssertNoError(t, err)

			flag := cli.RootCommand().PersistentFlags().Lookup("output")
			testutil.AssertNotNil(t, flag)

			if flag == nil {
				t.Fatalf("output flag not registered on root command")
			}

			if i == 0 {
				first = flag.Usage

				continue
			}

			testutil.AssertEqual(t, first, flag.Usage)
		}
	})
}
