package core

import (
	"bytes"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	"github.com/larsartmann/cmdguard/core/testutil"
)

// The `values` tag is enforced by FlagRegistry.ValidateFlags, so a flag's
// help text must name the accepted values (issue #43). helpWithValues is the
// one place that formats the "(one of: ...)" suffix; dispatchRegister applies
// it to every kind a flag is registered through, and GenerateHelp renders
// through the same helper, so --help, the describe contract's usage, and the
// generated help cannot drift.

type valuesHelpToolchain string

type valuesHelpStringConfig struct {
	Toolchain string `flag:"toolchain" help:"Toolchain to build with" values:"go,rust"`
}

type valuesHelpPlainStringConfig struct {
	Name string `flag:"name" help:"The name"`
}

type valuesHelpNamedStringConfig struct {
	Toolchain valuesHelpToolchain `flag:"toolchain" help:"Toolchain" values:"go,rust"`
}

type valuesHelpSelfListingConfig struct {
	Toolchain string `flag:"toolchain" help:"Toolchain (one of: go, rust)" values:"go,rust"`
}

type valuesHelpEnumConfig struct {
	Mode Enum `flag:"mode" help:"Deploy mode" values:"dev,prod"`
}

type valuesHelpLogLevelConfig struct {
	Level LogLevel `flag:"level" help:"Log level"`
}

type valuesHelpSelfListingLogLevelConfig struct {
	Level LogLevel `flag:"level" help:"Log level (one of: debug, info, warn, error)"`
}

type valuesHelpLogLevelTaggedConfig struct {
	Level LogLevel `flag:"level" help:"Log level" values:"debug,error"`
}

type valuesHelpLogFormatConfig struct {
	Format LogFormat `flag:"format" help:"Log format"`
}

type valuesHelpSelfListingLogFormatConfig struct {
	Format LogFormat `flag:"format" help:"Log format (one of: text, json)"`
}

func TestHelpWithValues(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		help   string
		values []string
		want   string
	}{
		{
			name:   "no values keeps the help",
			help:   "Toolchain to build with",
			values: nil,
			want:   "Toolchain to build with",
		},
		{
			name:   "values are appended",
			help:   "Toolchain to build with",
			values: []string{"go", "rust"},
			want:   "Toolchain to build with (one of: go, rust)",
		},
		{
			name:   "single value",
			help:   "Toolchain",
			values: []string{"go"},
			want:   "Toolchain (one of: go)",
		},
		{
			name:   "exact suffix already present is not repeated",
			help:   "Toolchain (one of: go, rust)",
			values: []string{"go", "rust"},
			want:   "Toolchain (one of: go, rust)",
		},
		{
			name:   "a list in another format does not count as the suffix",
			help:   "Toolchain (go, rust)",
			values: []string{"go", "rust"},
			want:   "Toolchain (go, rust) (one of: go, rust)",
		},
		{
			name:   "a suffix naming other values does not count",
			help:   "Toolchain (one of: c, cpp)",
			values: []string{"go", "rust"},
			want:   "Toolchain (one of: c, cpp) (one of: go, rust)",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			testutil.AssertFieldEqString(t, helpWithValues(tt.help, tt.values), tt.want, "helpWithValues")
		})
	}
}

// TestFlagUsageListsValues pins which usage texts carry the value list:
// every flag kind that has a `values` tag (it is validated against it), plus
// the log types with their built-in list. A kind without a values tag keeps
// its help text byte-identical.
func TestFlagUsageListsValues(t *testing.T) {
	t.Parallel()

	type boolConfig struct {
		Verbose bool `flag:"verbose" help:"Verbose output" values:"true,false"`
	}
	type intConfig struct {
		Workers int `flag:"workers" help:"Worker count" values:"1,2"`
	}
	type countConfig struct {
		Verbosity int `flag:"verbosity" help:"Verbosity" count:"true" values:"0,1,2"`
	}
	type sliceConfig struct {
		Tags []string `flag:"tags" help:"Tags" values:"a,b"`
	}
	type arrayConfig struct {
		Tags [2]string `flag:"tags" help:"Tags" values:"a,b"`
	}
	type urlConfig struct {
		Endpoint URL `flag:"endpoint" help:"Endpoint" values:"http://a,http://b"`
	}
	type portConfig struct {
		Port Port `flag:"port" help:"Port to listen on" values:"80,443"`
	}
	type durationConfig struct {
		Timeout Duration `flag:"timeout" help:"How long to wait" values:"30s,1m"`
	}
	type enumNoValuesConfig struct {
		Mode Enum `flag:"mode" help:"Deploy mode"`
	}
	type sliceNoValuesConfig struct {
		Tags []string `flag:"tags" help:"Tags"`
	}
	type portNoValuesConfig struct {
		Port Port `flag:"port" help:"Port to listen on"`
	}

	tests := []struct {
		name string
		cfg  any
		flag string
		want string
	}{
		{
			name: "string with values lists them",
			cfg:  valuesHelpStringConfig{},
			flag: "toolchain",
			want: "Toolchain to build with (one of: go, rust)",
		},
		{
			name: "string without values is unchanged",
			cfg:  valuesHelpPlainStringConfig{},
			flag: "name",
			want: "The name",
		},
		{
			name: "named string type with values lists them",
			cfg:  valuesHelpNamedStringConfig{},
			flag: "toolchain",
			want: "Toolchain (one of: go, rust)",
		},
		{
			name: "string help that already lists the values is unchanged",
			cfg:  valuesHelpSelfListingConfig{},
			flag: "toolchain",
			want: "Toolchain (one of: go, rust)",
		},
		{
			name: "enum with values lists them",
			cfg:  valuesHelpEnumConfig{},
			flag: "mode",
			want: "Deploy mode (one of: dev, prod)",
		},
		{
			name: "enum without a values tag is unchanged",
			cfg:  enumNoValuesConfig{},
			flag: "mode",
			want: "Deploy mode",
		},
		{
			name: "log level keeps its builtin list",
			cfg:  valuesHelpLogLevelConfig{},
			flag: "level",
			want: "Log level (one of: debug, info, warn, error)",
		},
		{
			name: "log level with a values tag lists the tag's values",
			cfg:  valuesHelpLogLevelTaggedConfig{},
			flag: "level",
			want: "Log level (one of: debug, error)",
		},
		{
			name: "log level help that already lists the values is unchanged",
			cfg:  valuesHelpSelfListingLogLevelConfig{},
			flag: "level",
			want: "Log level (one of: debug, info, warn, error)",
		},
		{
			name: "log format keeps its builtin list",
			cfg:  valuesHelpLogFormatConfig{},
			flag: "format",
			want: "Log format (one of: text, json)",
		},
		{
			name: "slice with a values tag lists them",
			cfg:  sliceConfig{},
			flag: "tags",
			want: "Tags (one of: a, b)",
		},
		{
			name: "array with a values tag lists them",
			cfg:  arrayConfig{},
			flag: "tags",
			want: "Tags (one of: a, b)",
		},
		{
			name: "value type with a values tag lists them",
			cfg:  urlConfig{},
			flag: "endpoint",
			want: "Endpoint (one of: http://a, http://b)",
		},
		{
			name: "port with a values tag lists them",
			cfg:  portConfig{},
			flag: "port",
			want: "Port to listen on (one of: 80, 443)",
		},
		{
			name: "duration with a values tag lists them",
			cfg:  durationConfig{},
			flag: "timeout",
			want: "How long to wait (one of: 30s, 1m)",
		},
		{
			name: "bool with a values tag lists them",
			cfg:  boolConfig{},
			flag: "verbose",
			want: "Verbose output (one of: true, false)",
		},
		{
			name: "int with a values tag lists them",
			cfg:  intConfig{},
			flag: "workers",
			want: "Worker count (one of: 1, 2)",
		},
		{
			name: "count flag with a values tag lists them",
			cfg:  countConfig{},
			flag: "verbosity",
			want: "Verbosity (one of: 0, 1, 2)",
		},
		{
			name: "slice without values is unchanged",
			cfg:  sliceNoValuesConfig{},
			flag: "tags",
			want: "Tags",
		},
		{
			name: "value type without values is unchanged",
			cfg:  portNoValuesConfig{},
			flag: "port",
			want: "Port to listen on",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			registry, err := NewFlagRegistry(tt.cfg)
			if err != nil {
				t.Fatalf("NewFlagRegistry: %v", err)
			}

			cmd := &cobra.Command{Use: "test"}

			err = registry.RegisterFlags(cmd)
			if err != nil {
				t.Fatalf("RegisterFlags: %v", err)
			}

			flag := cmd.Flags().Lookup(tt.flag)
			if flag == nil {
				t.Fatalf("expected flag %q to be registered", tt.flag)
			}

			testutil.AssertFieldEqString(t, flag.Usage, tt.want, tt.flag+" usage")

			if !strings.Contains(cmd.Flags().FlagUsages(), tt.want) {
				t.Errorf("flag usages should contain %q, got:\n%s", tt.want, cmd.Flags().FlagUsages())
			}
		})
	}
}

// TestEnumLikeUsagePinnedByteForByte pins the exact usage text of the enum
// handlers: the suffix moved from the handlers into dispatchRegister, and
// their output had to stay byte-identical.
func TestEnumLikeUsagePinnedByteForByte(t *testing.T) {
	t.Parallel()

	type enumNoValuesConfig struct {
		Mode Enum `flag:"mode" help:"Deploy mode"`
	}

	tests := []struct {
		name string
		cfg  any
		flag string
		want string
	}{
		{
			name: "enum with a values tag",
			cfg:  valuesHelpEnumConfig{},
			flag: "mode",
			want: "Deploy mode (one of: dev, prod)",
		},
		{
			name: "enum without a values tag",
			cfg:  enumNoValuesConfig{},
			flag: "mode",
			want: "Deploy mode",
		},
		{
			name: "log level",
			cfg:  valuesHelpLogLevelConfig{},
			flag: "level",
			want: "Log level (one of: debug, info, warn, error)",
		},
		{
			name: "log level with a values tag",
			cfg:  valuesHelpLogLevelTaggedConfig{},
			flag: "level",
			want: "Log level (one of: debug, error)",
		},
		{
			name: "log level help that already lists the values",
			cfg:  valuesHelpSelfListingLogLevelConfig{},
			flag: "level",
			want: "Log level (one of: debug, info, warn, error)",
		},
		{
			name: "log format",
			cfg:  valuesHelpLogFormatConfig{},
			flag: "format",
			want: "Log format (one of: text, json)",
		},
		{
			name: "log format help that already lists the values",
			cfg:  valuesHelpSelfListingLogFormatConfig{},
			flag: "format",
			want: "Log format (one of: text, json)",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			_, cmd := setupFlagTest(t, tt.cfg)

			flag := cmd.Flags().Lookup(tt.flag)
			if flag == nil {
				t.Fatalf("expected flag %q to be registered", tt.flag)
			}

			testutil.AssertFieldEqString(t, flag.Usage, tt.want, tt.flag+" usage")

			// The rendered usage line carries that text and lists the values
			// exactly as often as the usage does: never twice.
			line := usageLine(t, cmd.Flags().FlagUsages(), tt.flag)
			if !strings.Contains(line, tt.want) {
				t.Errorf("usage line should contain %q, got:\n%s", tt.want, line)
			}

			testutil.AssertEqual(
				t,
				strings.Count(line, "(one of:"),
				strings.Count(tt.want, "(one of:"),
			)
		})
	}
}

// usageLine returns the FlagUsages line that declares flag name.
func usageLine(t *testing.T, usages, name string) string {
	t.Helper()

	for line := range strings.SplitSeq(usages, "\n") {
		for field := range strings.FieldsSeq(line) {
			if field == "--"+name {
				return line
			}
		}
	}

	t.Fatalf("no usage line for flag %q in:\n%s", name, usages)

	return ""
}

// TestDispatchRegisterCompletesHelpForEveryKind pins the single place: the
// registration dispatcher completes the usage text of every kind, so no
// handler has to know about the list.
func TestDispatchRegisterCompletesHelpForEveryKind(t *testing.T) {
	t.Parallel()

	registry := newTypeRegistry()
	registry.registerGoDurationHandler()

	tests := []struct {
		name string
		tag  FlagTag
	}{
		{name: "string kind", tag: FlagTag{Type: reflect.TypeFor[string]()}},
		{name: "named string type", tag: FlagTag{Type: reflect.TypeFor[valuesHelpToolchain]()}},
		{name: "slice kind", tag: FlagTag{Type: reflect.TypeFor[[]string]()}},
		{name: "array kind takes the string fallback", tag: FlagTag{Type: reflect.TypeFor[[2]string]()}},
		{name: "url type", tag: FlagTag{Type: reflect.TypeFor[URL]()}},
		{name: "port type", tag: FlagTag{Type: reflect.TypeFor[Port]()}},
		{name: "duration type", tag: FlagTag{Type: reflect.TypeFor[Duration]()}},
		{name: "go duration type", tag: FlagTag{Type: reflect.TypeFor[time.Duration]()}},
		{name: "bool kind", tag: FlagTag{Type: reflect.TypeFor[bool]()}},
		{name: "int kind", tag: FlagTag{Type: reflect.TypeFor[int]()}},
		{name: "float kind", tag: FlagTag{Type: reflect.TypeFor[float64]()}},
		{name: "enum type", tag: FlagTag{Type: reflect.TypeFor[Enum]()}},
		{name: "log level type", tag: FlagTag{Type: reflect.TypeFor[LogLevel]()}},
		{name: "log format type", tag: FlagTag{Type: reflect.TypeFor[LogFormat]()}},
		{name: "count flag", tag: FlagTag{Type: reflect.TypeFor[int](), Count: true}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			fs := pflag.NewFlagSet("test", pflag.ContinueOnError)

			tag := tt.tag
			tag.Name = "probe"
			tag.Help = "Probe help"
			tag.Values = []string{"x", "y"}

			testutil.AssertNoError(t, dispatchRegister(registry, fs, tag))

			flag := fs.Lookup("probe")
			if flag == nil {
				t.Fatal("expected the probe flag to be registered")
			}

			testutil.AssertFieldEqString(t, flag.Usage, "Probe help (one of: x, y)", "probe usage")
		})
	}
}

// TestGenerateHelpListsValues pins that the registry's own help text lists
// the values through the same helper as the cobra usage, and stays
// byte-identical for flags without a list.
func TestGenerateHelpListsValues(t *testing.T) {
	t.Parallel()

	type sliceConfig struct {
		Tags []string `flag:"tags" help:"Tags" default:"a,b" values:"a,b"`
	}
	type portConfig struct {
		Port Port `flag:"port" help:"Port to listen on" default:"80" values:"80,443"`
	}
	type noValuesConfig struct {
		Name    string   `flag:"name"    help:"The name"`
		Verbose bool     `flag:"verbose" help:"Verbose output"`
		Workers int      `flag:"workers" help:"Worker count"`
		Tags    []string `flag:"tags"    help:"Tags"`
		Home    URL      `flag:"home"    help:"Home URL"`
		Wait    Duration `flag:"wait"    help:"How long to wait"`
	}

	tests := []struct {
		name string
		cfg  any
		// want is the complete generated help.
		want string
	}{
		{
			name: "string with values",
			cfg:  valuesHelpStringConfig{},
			want: "  --toolchain\tToolchain to build with (one of: go, rust)",
		},
		{
			name: "string help that already lists the values is unchanged",
			cfg:  valuesHelpSelfListingConfig{},
			want: "  --toolchain\tToolchain (one of: go, rust)",
		},
		{
			name: "slice with values",
			cfg:  sliceConfig{},
			want: "  --tags\tTags (one of: a, b) (default: a,b)",
		},
		{
			name: "value type with values",
			cfg:  portConfig{},
			want: "  --port\tPort to listen on (one of: 80, 443) (default: 80)",
		},
		{
			name: "log level lists its builtin values",
			cfg:  valuesHelpLogLevelConfig{},
			want: "  --level\tLog level (one of: debug, info, warn, error)",
		},
		{
			name: "enum lists the tag values",
			cfg:  valuesHelpEnumConfig{},
			want: "  --mode\tDeploy mode (one of: dev, prod)",
		},
		{
			name: "string without values is unchanged",
			cfg:  valuesHelpPlainStringConfig{},
			want: "  --name\tThe name",
		},
		{
			name: "kinds without values are unchanged",
			cfg:  noValuesConfig{},
			want: strings.Join([]string{
				"  --name\tThe name",
				"  --verbose\tVerbose output",
				"  --workers\tWorker count",
				"  --tags\tTags",
				"  --home\tHome URL",
				"  --wait\tHow long to wait",
			}, "\n"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			registry, err := NewFlagRegistry(tt.cfg)
			if err != nil {
				t.Fatalf("NewFlagRegistry: %v", err)
			}

			testutil.AssertFieldEqString(t, registry.GenerateHelp(), tt.want, "generated help")
		})
	}
}

// rootHelpOutput runs --help on a CLI built for defaults and returns what it
// printed.
func rootHelpOutput[T any](t *testing.T, defaults T) string {
	t.Helper()

	cli, err := NewCLI("app", "App short", defaults, WithSilenceUsage(), WithSilenceErrors())
	if err != nil {
		t.Fatalf("NewCLI: %v", err)
	}

	var out bytes.Buffer

	cli.RootCommand().SetOut(&out)
	cli.RootCommand().SetArgs([]string{"--help"})

	_ = cli.Execute(t.Context())

	return out.String()
}

// TestHelpOutputListsStringValues runs --help end to end: the list the value
// is validated against must be readable where users look for it.
func TestHelpOutputListsStringValues(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		help func(*testing.T) string
		want string
		// wantCount is how often `want` must appear, so a suffix that is
		// printed twice fails the test.
		wantCount int
	}{
		{
			name: "string with values",
			help: func(t *testing.T) string {
				t.Helper()

				return rootHelpOutput(t, valuesHelpStringConfig{})
			},
			want:      "Toolchain to build with (one of: go, rust)",
			wantCount: 1,
		},
		{
			name: "string help that already lists the values",
			help: func(t *testing.T) string {
				t.Helper()

				return rootHelpOutput(t, valuesHelpSelfListingConfig{})
			},
			want:      "Toolchain (one of: go, rust)",
			wantCount: 1,
		},
		{
			name: "string without values",
			help: func(t *testing.T) string {
				t.Helper()

				return rootHelpOutput(t, valuesHelpPlainStringConfig{})
			},
			want:      "The name",
			wantCount: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			output := tt.help(t)

			if got := strings.Count(output, tt.want); got != tt.wantCount {
				t.Errorf(
					"--help output should contain %q %d time(s), got %d; output:\n%s",
					tt.want, tt.wantCount, got, output,
				)
			}
		})
	}
}

// TestStringValuesInvalidValueIsRejected pins that listing the values did not
// change validation: a value outside the list still fails with ErrInvalidEnum,
// and the error names the allowed values.
func TestStringValuesInvalidValueIsRejected(t *testing.T) {
	t.Parallel()

	const (
		flagName = "toolchain"
		invalid  = "zig"
	)

	t.Run("registry validation", func(t *testing.T) {
		t.Parallel()

		registry, err := NewFlagRegistry(valuesHelpStringConfig{})
		if err != nil {
			t.Fatalf("NewFlagRegistry: %v", err)
		}

		cmd := &cobra.Command{Use: "test"}

		err = registry.RegisterFlags(cmd)
		if err != nil {
			t.Fatalf("RegisterFlags: %v", err)
		}

		setFlag(t, cmd, flagName, invalid)

		err = registry.ValidateFlags(cmd)
		testutil.AssertErrorIs(t, err, ErrInvalidEnum)
		assertErrorContains(t, err, flagName, invalid, "go", "rust")
	})

	t.Run("cli execution", func(t *testing.T) {
		t.Parallel()

		cli, _ := newFlagErrCLI(t, valuesHelpStringConfig{})

		err := cli.ExecuteWithArgs(t.Context(), []string{"run", "--" + flagName, invalid})
		testutil.AssertExpectedError(t, err)
		testutil.AssertErrorIs(t, err, ErrInvalidEnum)
		assertErrorContains(t, err, flagName, invalid, "go", "rust")

		// The hint promises the list in --help; the rendered help keeps it.
		testutil.AssertEqual(
			t,
			ErrorHint(err),
			"use one of the allowed values listed in this flag's --help text",
		)

		if !strings.Contains(rootHelpOutput(t, valuesHelpStringConfig{}), "(one of: go, rust)") {
			t.Error("--help output should list the allowed values")
		}
	})
}

// describedRootFlag returns the describe-contract entry of the named root
// flag of a CLI built for defaults.
func describedRootFlag[T any](t *testing.T, defaults T, name string) FlagDescription {
	t.Helper()

	cli, err := NewCLI("app", "App short", defaults, WithSilenceErrors())
	if err != nil {
		t.Fatalf("NewCLI: %v", err)
	}

	flags := flagsByName(cli.Describe().Flags)

	flag, ok := flags[name]
	if !ok {
		t.Fatalf("expected root flag %q in the description", name)
	}

	return flag
}

// TestDescribeUsageListsStringValues pins the machine contract: a string
// flag's `usage` carries the same suffix as its --help line.
func TestDescribeUsageListsStringValues(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		entry func(*testing.T) FlagDescription
		flag  string
		// wantUsage is the contract `usage` of the flag.
		wantUsage string
		// wantValues is the contract `values` list of the flag.
		wantValues []string
	}{
		{
			name: "string with values",
			entry: func(t *testing.T) FlagDescription {
				t.Helper()

				return describedRootFlag(t, valuesHelpStringConfig{}, "toolchain")
			},
			flag:       "toolchain",
			wantUsage:  "Toolchain to build with (one of: go, rust)",
			wantValues: []string{"go", "rust"},
		},
		{
			name: "string help that already lists the values",
			entry: func(t *testing.T) FlagDescription {
				t.Helper()

				return describedRootFlag(t, valuesHelpSelfListingConfig{}, "toolchain")
			},
			flag:       "toolchain",
			wantUsage:  "Toolchain (one of: go, rust)",
			wantValues: []string{"go", "rust"},
		},
		{
			name: "string without values",
			entry: func(t *testing.T) FlagDescription {
				t.Helper()

				return describedRootFlag(t, valuesHelpPlainStringConfig{}, "name")
			},
			flag:      "name",
			wantUsage: "The name",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			flag := tt.entry(t)

			testutil.AssertFieldEqString(t, flag.Name, tt.flag, "flag name")
			testutil.AssertFieldEqString(t, flag.Usage, tt.wantUsage, tt.flag+" usage")
			testutil.AssertStringSlicesEqual(t, flag.Values, tt.wantValues, tt.flag+" values")
		})
	}
}
