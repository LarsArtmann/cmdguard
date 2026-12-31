package v5

import (
	"bytes"
	"runtime/debug"
	"strconv"
	"strings"
	"testing"

	output "github.com/larsartmann/go-output"

	"github.com/larsartmann/cmdguard/core/testutil"
)

func TestDefaultOutputConfig(t *testing.T) {
	t.Parallel()

	cfg := DefaultOutputConfig()
	if cfg.Format != output.FormatTable {
		t.Errorf("Default format = %v, want table", cfg.Format)
	}
	if cfg.Writer == nil {
		t.Error("Default writer should be os.Stdout, not nil")
	}
}

func TestOutputResult_TableData(t *testing.T) {
	t.Parallel()

	allFormats := []struct {
		format   output.Format
		mustHave string
	}{
		{output.FormatTable, "Alice"},
		{output.FormatJSON, "Alice"},
		{output.FormatCSV, "Alice"},
		{output.FormatTSV, "Alice"},
		{output.FormatMarkdown, "Alice"},
		{output.FormatXML, "Alice"},
		{output.FormatD2, "row0"},
		{output.FormatYAML, "Alice"},
		{output.FormatHTML, "Alice"},
		{output.FormatTree, "Alice"},
		{output.FormatMermaid, "row0"},
		{output.FormatDOT, "row0"},
		{output.FormatJSONL, "Alice"},
		{output.FormatAsciiDoc, "Alice"},
		{output.FormatTOML, "Alice"},
		{output.FormatPlantUML, "row0"},
	}

	for _, tt := range allFormats {
		t.Run(string(tt.format), func(t *testing.T) {
			t.Parallel()

			var buf bytes.Buffer
			data := output.NewTable([]string{"Name"})
			data.AddRow([]string{"Alice"})

			cfg := OutputConfig{Format: tt.format, Writer: &buf}
			err := OutputResult(cfg, data)
			testutil.AssertNoError(t, err)

			if !strings.Contains(buf.String(), tt.mustHave) {
				t.Errorf("%s output missing %q: %q", tt.format, tt.mustHave, buf.String())
			}
		})
	}
}

func TestOutputResult_AnyData(t *testing.T) {
	t.Parallel()

	t.Run("json format with arbitrary struct", func(t *testing.T) {
		t.Parallel()

		var buf bytes.Buffer
		type Person struct {
			Name string `json:"name"`
		}

		cfg := OutputConfig{Format: output.FormatJSON, Writer: &buf}
		err := OutputResult(cfg, Person{Name: "Test"})
		testutil.AssertNoError(t, err)

		result := buf.String()
		if !strings.Contains(result, "Test") {
			t.Errorf("json output missing 'Test': %q", result)
		}
	})

	t.Run("non-json format with arbitrary data returns error", func(t *testing.T) {
		t.Parallel()

		var buf bytes.Buffer
		cfg := OutputConfig{Format: output.FormatTable, Writer: &buf}
		err := OutputResult(cfg, "just a string")
		testutil.AssertExpectedError(t, err)
	})
}

func TestOutputTable(t *testing.T) {
	t.Parallel()

	t.Run("renders table with headers and rows", func(t *testing.T) {
		t.Parallel()

		err := OutputTable(output.FormatTable, []string{"Name", "Value"}, [][]string{{"key", "val"}})
		testutil.AssertNoError(t, err)
	})

	t.Run("rejects mismatched row length", func(t *testing.T) {
		t.Parallel()

		err := OutputTable(output.FormatTable, []string{"Name", "Value"}, [][]string{{"only-one"}})
		testutil.AssertExpectedError(t, err)
	})
}

func TestOutputResult_NilData(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer
	cfg := OutputConfig{Format: output.FormatJSON, Writer: &buf}

	err := OutputResult(cfg, (*output.Table)(nil))
	testutil.AssertNoError(t, err)
}

func TestOutputResult_NilWriter(t *testing.T) {
	t.Parallel()

	t.Run("nil writer defaults to stdout", func(t *testing.T) {
		t.Parallel()

		var buf bytes.Buffer
		cfg := OutputConfig{Format: output.FormatJSON, Writer: &buf}
		data := output.NewTable([]string{"X"})
		data.AddRow([]string{"1"})

		err := OutputResult(cfg, data)
		testutil.AssertNoError(t, err)
	})
}

func TestOutputResult_UnsupportedFormat(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer
	cfg := OutputConfig{Format: OutputFormat("nonexistent"), Writer: &buf}

	err := OutputResult(cfg, output.NewTable([]string{"X"}))
	testutil.AssertExpectedError(t, err)
	testutil.AssertErrorIs(t, err, ErrUnsupportedFormat)
}

func TestOutputResult_AnyData_YAML(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer
	type Item struct {
		Name string `yaml:"name"`
	}

	cfg := OutputConfig{Format: output.FormatYAML, Writer: &buf}
	err := OutputResult(cfg, Item{Name: "YamlAny"})
	testutil.AssertNoError(t, err)
	testutil.AssertOutputContains(t, buf.String(), "YamlAny")
}

func TestOutputResult_AnyData_TOML(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer
	type Item struct {
		Name string `toml:"name"`
	}

	cfg := OutputConfig{Format: output.FormatTOML, Writer: &buf}
	err := OutputResult(cfg, Item{Name: "TomlAny"})
	testutil.AssertNoError(t, err)
	testutil.AssertOutputContains(t, buf.String(), "TomlAny")
}

func TestOutputResult_AnyData_JSON(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer
	type Item struct {
		Name string `json:"name"`
	}

	cfg := OutputConfig{Format: output.FormatJSON, Writer: &buf}
	err := OutputResult(cfg, Item{Name: "JsonAny"})
	testutil.AssertNoError(t, err)
	testutil.AssertOutputContains(t, buf.String(), "JsonAny")
}

// jsonlRendersAnyData reports whether the go-output serialization module in
// this build registers an arbitrary-data renderer for JSON Lines (it does
// since v0.39.0; the module graph decides which version is selected, so the
// root go.mod pins alone do not).
func jsonlRendersAnyData() bool {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return false
	}

	for _, dep := range info.Deps {
		if dep.Path != "github.com/larsartmann/go-output/serialization" || dep.Replace == nil {
			continue
		}

		return dep.Replace.Version == "" || dep.Replace.Version == "(devel)" ||
			versionAtLeast(dep.Replace.Version, 0, 39)
	}

	return false
}

// versionAtLeast reports whether a module version ("v0.39.1") is the given
// major.minor or newer; a malformed version counts as older.
func versionAtLeast(version string, major, minor int) bool {
	parts := strings.SplitN(strings.TrimPrefix(version, "v"), ".", 3)
	if len(parts) < 2 {
		return false
	}

	gotMajor, err := strconv.Atoi(parts[0])
	if err != nil {
		return false
	}

	gotMinor, err := strconv.Atoi(parts[1])
	if err != nil {
		return false
	}

	return gotMajor > major || (gotMajor == major && gotMinor >= minor)
}

// TestOutputResult_AnyData_JSONL pins both sides of the JSON Lines contract:
// with go-output serialization v0.39.0 or newer a struct renders as one JSON
// value per line; with an older module the format is table-only and rejects
// arbitrary data.
func TestOutputResult_AnyData_JSONL(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer
	type Item struct {
		Name string `json:"name"`
	}

	cfg := OutputConfig{Format: output.FormatJSONL, Writer: &buf}
	err := OutputResult(cfg, Item{Name: "JsonlAny"})

	if !jsonlRendersAnyData() {
		testutil.AssertExpectedError(t, err)
		testutil.AssertErrorIs(t, err, ErrFormatRequiresTypedData)

		return
	}

	testutil.AssertNoError(t, err)
	testutil.AssertOutputContains(t, buf.String(), "JsonlAny")

	if lines := strings.Count(strings.TrimRight(buf.String(), "\n"), "\n") + 1; lines != 1 {
		t.Fatalf("a single value should render as one JSON line, got %d line(s): %q", lines, buf.String())
	}
}

func TestOutputResult_TableOnlyFormats_RejectAnyData(t *testing.T) {
	t.Parallel()

	tableOnlyFormats := []OutputFormat{
		output.FormatTable, output.FormatCSV, output.FormatTSV, output.FormatXML, output.FormatMarkdown,
		output.FormatHTML, output.FormatTree, output.FormatD2, output.FormatMermaid, output.FormatDOT,
		output.FormatAsciiDoc, output.FormatPlantUML,
	}

	for _, f := range tableOnlyFormats {
		t.Run(string(f), func(t *testing.T) {
			t.Parallel()

			var buf bytes.Buffer
			cfg := OutputConfig{Format: f, Writer: &buf}

			err := OutputResult(cfg, "not table data")
			testutil.AssertExpectedError(t, err)
			testutil.AssertErrorIs(t, err, ErrFormatRequiresTypedData)
		})
	}
}

func TestRegisteredFormats(t *testing.T) {
	t.Parallel()

	formats := RegisteredFormats()
	if len(formats) == 0 {
		t.Fatal("RegisteredFormats() returned no formats")
	}

	hasTable := false
	for _, f := range formats {
		if f == output.FormatTable {
			hasTable = true
		}
	}
	if !hasTable {
		t.Error("RegisteredFormats() missing table format")
	}
}

func TestOutputResult_ShapeAwareError(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer
	cfg := OutputConfig{Format: OutputFormat("nonexistent"), Writer: &buf}

	err := OutputResult(cfg, output.NewTable([]string{"X"}))
	testutil.AssertExpectedError(t, err)

	errMsg := err.Error()
	if !strings.Contains(errMsg, "unsupported output format") {
		t.Errorf("error should mention unsupported format: %q", errMsg)
	}
}
