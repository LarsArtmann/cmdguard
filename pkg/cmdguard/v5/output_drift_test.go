package v5

import (
	"slices"
	"testing"

	core "github.com/larsartmann/cmdguard/core"
	output "github.com/larsartmann/go-output"
)

// The root module keeps OutputFormat as the go-output Format alias, while
// core validates --output values against its own static 16-name enum and
// renders the --output help text from that enum. If go-output grows a format
// and the core enum does not follow (or vice versa), the help text would
// advertise a name the renderers reject or hide one they accept. This drift
// test pins the two lists together; extend BOTH sides in the same change
// (core/output_format.go + whatever go-output registries gain).
func TestOutputFormatEnumMatchesGoOutputRegistry(t *testing.T) {
	t.Parallel()

	coreNames := core.AllOutputFormats()
	goOutputFormats := output.RegisteredTableMarshalFormats()

	goOutputNames := make([]string, 0, len(goOutputFormats))
	for _, f := range goOutputFormats {
		goOutputNames = append(goOutputNames, string(f))
	}

	slices.Sort(coreNames)
	slices.Sort(goOutputNames)

	if !slices.Equal(coreNames, goOutputNames) {
		t.Errorf(
			"core output-format enum drifted from the go-output registry:\n core only: %v\n go-output only: %v",
			diffNames(coreNames, goOutputNames),
			diffNames(goOutputNames, coreNames),
		)
	}

	for _, name := range coreNames {
		if !core.IsMachineReadableFormat(name) && !slices.Contains([]string{
			"asciidoc", "csv", "d2", "dot", "html", "markdown", "mermaid",
			"plantuml", "table", "tree", "tsv",
		}, name) {
			t.Errorf("format %q is neither machine-readable nor a known table format", name)
		}
	}
}

// diffNames reports the names in a that are missing from b, preserving a's
// (sorted) order.
func diffNames(a, b []string) []string {
	missing := make([]string, 0, len(a))

	for _, name := range a {
		if !slices.Contains(b, name) {
			missing = append(missing, name)
		}
	}

	return missing
}
