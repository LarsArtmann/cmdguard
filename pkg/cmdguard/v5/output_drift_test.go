package v5

import (
	"slices"
	"testing"

	output "github.com/larsartmann/go-output"

	core "github.com/larsartmann/cmdguard/core"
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

	coreFormats := core.AllOutputFormats()
	coreNames := make([]string, 0, len(coreFormats))
	for _, f := range coreFormats {
		coreNames = append(coreNames, string(f))
	}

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
