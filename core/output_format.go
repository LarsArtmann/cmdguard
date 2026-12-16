package core

import (
	"fmt"
	"slices"
)

// OutputFormat is a type-safe output format enum naming the formats a CLI can
// render structured data in. The core module carries the static name set; the
// batteries-on root module (github.com/larsartmann/cmdguard/v5) mirrors it onto
// go-output's live registry, and a drift test there keeps the two lists equal.
type OutputFormat string

// The 16 output format names. Values match go-output's Format constants so
// the root wrapper converts by plain string conversion.
const (
	FormatAsciiDoc OutputFormat = "asciidoc"
	FormatCSV      OutputFormat = "csv"
	FormatD2       OutputFormat = "d2"
	FormatDOT      OutputFormat = "dot"
	FormatHTML     OutputFormat = "html"
	FormatJSON     OutputFormat = "json"
	FormatJSONL    OutputFormat = "jsonl"
	FormatMarkdown OutputFormat = "markdown"
	FormatMermaid  OutputFormat = "mermaid"
	FormatPlantUML OutputFormat = "plantuml"
	FormatTable    OutputFormat = "table"
	FormatTOML     OutputFormat = "toml"
	FormatTree     OutputFormat = "tree"
	FormatTSV      OutputFormat = "tsv"
	FormatXML      OutputFormat = "xml"
	FormatYAML     OutputFormat = "yaml"
)

// machineReadableFormats are the formats whose output is consumed by machines:
// errors are emitted as structured JSON envelopes rather than prose, so the
// CLI silences usage and error printing before running.
//
//nolint:gochecknoglobals // fixed classification table, guarded by TestIsMachineReadableFormat
var machineReadableFormats = []OutputFormat{
	FormatJSON,
	FormatJSONL,
	FormatTOML,
	FormatYAML,
}

// IsMachineReadableFormat reports whether errors are emitted as structured
// envelopes rather than prose in the given format.
func IsMachineReadableFormat(format OutputFormat) bool {
	return slices.Contains(machineReadableFormats, format)
}

// ParseOutputFormat validates a format name against the static enum.
func ParseOutputFormat(name string) (OutputFormat, error) {
	format := OutputFormat(name)
	if !slices.Contains(AllOutputFormats(), format) {
		return "", fmt.Errorf("%w: %q is not a valid output format", ErrUnsupportedFormat, name)
	}

	return format, nil
}

// AllOutputFormats returns every format name the core enum knows, sorted.
// The root module's drift test pins this list against go-output's live
// registry; the --output flag help and the describe contract are derived
// from it in sorted order so they stay byte-stable across processes.
func AllOutputFormats() []OutputFormat {
	return []OutputFormat{
		FormatAsciiDoc,
		FormatCSV,
		FormatD2,
		FormatDOT,
		FormatHTML,
		FormatJSON,
		FormatJSONL,
		FormatMarkdown,
		FormatMermaid,
		FormatPlantUML,
		FormatTable,
		FormatTOML,
		FormatTree,
		FormatTSV,
		FormatXML,
		FormatYAML,
	}
}

// OutputFormatNames returns the sorted format names, ready for help text.
func OutputFormatNames() []string {
	formats := AllOutputFormats()

	names := make([]string, 0, len(formats))
	for _, f := range formats {
		names = append(names, string(f))
	}

	slices.Sort(names)

	return names
}

// String implements fmt.Stringer.
func (f OutputFormat) String() string {
	return string(f)
}
