package core

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/spf13/cobra"

	"github.com/larsartmann/cmdguard/core/testutil"
)

// A `values` tag on a slice or array field constrains each element. It used
// to be checked against the flag's rendered form ("[a]"), which rejected every
// value. These tests pin the element-wise check at the three places values
// are checked — flag validation, the construction-time default check, and
// ValidateConfig — and that a list handed on by a config file keeps its
// elements instead of arriving as one rendered blob.

// listValuesConfig is the smallest config with a constrained list flag.
type listValuesConfig struct {
	Items []string `flag:"items" json:"items" help:"Items to include" values:"a,b"`
}

// listValuesRun records what the "run" command of a list-values CLI saw.
type listValuesRun struct {
	ran   bool
	items []string
}

// listValuesCLI builds a silenced CLI for defaults whose "run" command
// records whether it ran and the list items func reads off its config.
func listValuesCLI[T any](
	t *testing.T,
	defaults T,
	items func(*T) []string,
	opts ...CLIOption,
) (*CLI[T], *listValuesRun) {
	t.Helper()

	cli, err := NewCLI(
		"app",
		"App",
		defaults,
		append([]CLIOption{WithSilenceErrors(), WithSilenceUsage()}, opts...)...,
	)
	testutil.AssertNoError(t, err)

	run := &listValuesRun{}

	cmd, err := NewCommand(
		"run",
		NoFlags{},
		func(_ context.Context, cfg *T, _ NoFlags) error {
			run.ran = true
			run.items = slices.Clone(items(cfg))

			return nil
		},
		WithShort("Run it"),
	)
	testutil.AssertNoError(t, err)
	testutil.AssertNoError(t, AddCommand(cli, cmd))

	cli.RootCommand().SetErr(io.Discard)

	return cli, run
}

// elementInError is the error text that names element of the "items" flag as
// the offending one.
func elementInError(element string) string {
	return `"items" element "` + element + `"`
}

func TestValidateFlags_ListValuesValidateEachElement(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		// sets are applied to the flag in order, one Set call each, the way
		// repeated --items flags arrive.
		sets []string
		// wantBad is the element the error must name; empty when the values pass.
		wantBad string
		// wantAbsent must not appear in the error, e.g. the rendered list.
		wantAbsent string
	}{
		{
			name: "single allowed value passes",
			sets: []string{"a"},
		},
		{
			name: "allowed values in one argument pass",
			sets: []string{"a,b"},
		},
		{
			name: "repeated flags are checked each",
			sets: []string{"a", "b"},
		},
		{
			name: "empty explicit list passes",
			sets: []string{""},
		},
		{
			name:       "one disallowed element fails naming it",
			sets:       []string{"a,c"},
			wantBad:    "c",
			wantAbsent: "[a,c]",
		},
		{
			name:    "disallowed single value fails naming it",
			sets:    []string{"c"},
			wantBad: "c",
		},
		{
			name:    "disallowed value in a repeated flag fails naming it",
			sets:    []string{"a", "b,c"},
			wantBad: "c",
		},
		{
			name:    "a quoted disallowed value fails naming the element",
			sets:    []string{`"c"`},
			wantBad: "c",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			registry, cmd := setupFlagTest(t, listValuesConfig{})

			for _, value := range tt.sets {
				setFlag(t, cmd, "items", value)
			}

			err := registry.ValidateFlags(cmd)
			if tt.wantBad == "" {
				testutil.AssertNoError(t, err)

				return
			}

			testutil.AssertErrorIs(t, err, ErrInvalidEnum)
			assertErrorContains(t, err, elementInError(tt.wantBad), "a", "b")

			if tt.wantAbsent != "" && strings.Contains(err.Error(), tt.wantAbsent) {
				t.Errorf("error must not show the rendered list %q: %v", tt.wantAbsent, err)
			}
		})
	}
}

// TestValidateFlags_ListValuesFromEnvValidateEachElement reads the list from
// an environment variable, which flag parsing splits the way it splits a
// default. Every case calls t.Setenv, so none of them can run in parallel.
func TestValidateFlags_ListValuesFromEnvValidateEachElement(t *testing.T) {
	type envListConfig struct {
		Items []string `flag:"items" env:"LIST_VALUES_ITEMS" values:"a,b"`
	}

	tests := []struct {
		name    string
		env     string
		wantBad string
	}{
		{
			name: "allowed elements pass",
			env:  "a,b",
		},
		{
			name: "one element passes",
			env:  "a",
		},
		{
			name:    "disallowed element fails naming it",
			env:     "a,c",
			wantBad: "c",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("LIST_VALUES_ITEMS", tt.env)

			registry, cmd := setupFlagTest(t, envListConfig{})

			err := registry.ValidateFlags(cmd)
			if tt.wantBad == "" {
				testutil.AssertNoError(t, err)

				return
			}

			testutil.AssertErrorIs(t, err, ErrInvalidEnum)
			assertErrorContains(t, err, elementInError(tt.wantBad), "a", "b")
		})
	}
}

func TestExecute_ListValuesReachTheHandlerAndAreValidated(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		args []string
		// want is what the handler must receive; nil when it must not run.
		want []string
		// wantBad is the element the error must name; empty when the run passes.
		wantBad string
	}{
		{
			name: "allowed value reaches the handler",
			args: []string{"run", "--items", "a"},
			want: []string{"a"},
		},
		{
			name: "allowed values split on commas reach the handler",
			args: []string{"run", "--items", "a,b"},
			want: []string{"a", "b"},
		},
		{
			name: "repeated flags are collected",
			args: []string{"run", "--items", "a", "--items", "b"},
			want: []string{"a", "b"},
		},
		{
			name:    "disallowed value stops before the handler",
			args:    []string{"run", "--items", "c"},
			wantBad: "c",
		},
		{
			name:    "one disallowed element stops before the handler",
			args:    []string{"run", "--items", "a,c"},
			wantBad: "c",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			cli, run := listValuesCLI(t, listValuesConfig{}, func(cfg *listValuesConfig) []string {
				return cfg.Items
			})

			err := cli.ExecuteWithArgs(t.Context(), tt.args)
			if tt.wantBad == "" {
				testutil.AssertNoError(t, err)
				testutil.AssertBoolTrue(t, run.ran, "handler ran")
				testutil.AssertStringSlicesEqual(t, run.items, tt.want, "items")

				return
			}

			testutil.AssertErrorIs(t, err, ErrInvalidEnum)
			assertErrorContains(t, err, elementInError(tt.wantBad))
			testutil.AssertBoolFalse(t, run.ran, "handler ran")
		})
	}
}

// TestExecute_ListDefaultPassesValidationAndReachesTheHandler: a multi-element
// default used to fail construction, and an unchanged flag used to fail
// validation with its rendered form.
func TestExecute_ListDefaultPassesValidationAndReachesTheHandler(t *testing.T) {
	t.Parallel()

	type defaultConfig struct {
		Items []string `flag:"items" default:"a,b" values:"a,b"`
	}

	cli, run := listValuesCLI(t, defaultConfig{}, func(cfg *defaultConfig) []string {
		return cfg.Items
	})

	testutil.AssertNoError(t, cli.ExecuteWithArgs(t.Context(), []string{"run"}))

	testutil.AssertBoolTrue(t, run.ran, "handler ran")
	testutil.AssertStringSlicesEqual(t, run.items, []string{"a", "b"}, "items")
}

func TestNewFlagRegistry_ListDefaultIsValidatedElementWise(t *testing.T) {
	t.Parallel()

	type sliceDefault struct {
		Items []string `flag:"items" default:"a,b" values:"a,b"`
	}
	type sliceSingleDefault struct {
		Items []string `flag:"items" default:"a" values:"a,b"`
	}
	type sliceBadDefault struct {
		Items []string `flag:"items" default:"a,c" values:"a,b"`
	}
	type arrayDefault struct {
		Items [2]string `flag:"items" default:"a,b" values:"a,b"`
	}
	type arrayBadDefault struct {
		Items [2]string `flag:"items" default:"a,c" values:"a,b"`
	}
	type scalarBadDefault struct {
		Mode string `flag:"mode" default:"bogus" values:"dev,prod"`
	}

	const listMessage = `invalid flag default: flag "items" default "a,c": ` +
		`invalid enum value: "items" element "c", allowed: [a b]`

	tests := []struct {
		name string
		cfg  any
		// wantMessage is the pinned error text; empty when construction passes.
		wantMessage string
	}{
		{
			name: "slice default with several allowed elements passes",
			cfg:  sliceDefault{},
		},
		{
			name: "slice default with one allowed element passes",
			cfg:  sliceSingleDefault{},
		},
		{
			name:        "slice default with one disallowed element fails naming it",
			cfg:         sliceBadDefault{},
			wantMessage: listMessage,
		},
		{
			name: "array default with allowed elements passes",
			cfg:  arrayDefault{},
		},
		{
			name:        "array default with one disallowed element fails naming it",
			cfg:         arrayBadDefault{},
			wantMessage: listMessage,
		},
		{
			name: "scalar default keeps its message",
			cfg:  scalarBadDefault{},
			wantMessage: `invalid flag default: flag "mode" default "bogus", ` +
				`allowed: [dev prod]: invalid enum value`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			registry, err := NewFlagRegistry(tt.cfg)
			if tt.wantMessage == "" {
				testutil.AssertNoError(t, err)

				// The default is also what an unchanged flag resolves to.
				cmd := &cobra.Command{Use: "test"}
				registerFlags(t, registry, cmd)
				testutil.AssertNoError(t, registry.ValidateFlags(cmd))

				return
			}

			testutil.AssertErrorIs(t, err, ErrInvalidFlagDefault)
			testutil.AssertErrorIs(t, err, ErrInvalidEnum)
			assertErrorContains(t, err, tt.wantMessage)
		})
	}
}

func TestValidateConfig_ListValuesValidateEachElement(t *testing.T) {
	t.Parallel()

	type names []string

	type namedConfig struct {
		Items names `flag:"items" values:"a,b"`
	}
	type arrayConfig struct {
		Items [2]string `flag:"items" values:"a,b"`
	}
	type pointerConfig struct {
		Items *[]string `flag:"items" values:"a,b"`
	}
	type scalarConfig struct {
		Level string `flag:"level" values:"debug,info,warn"`
	}

	const listMessage = `config field "Items": invalid enum value: "items" element "c", allowed: [a b]`

	tests := []struct {
		name string
		cfg  any
		// wantMessage is the pinned error text; empty when the config passes.
		wantMessage string
	}{
		{
			name: "allowed elements pass",
			cfg:  listValuesConfig{Items: []string{"a", "b"}},
		},
		{
			name: "empty list passes",
			cfg:  listValuesConfig{},
		},
		{
			name: "explicit empty list passes",
			cfg:  listValuesConfig{Items: []string{}},
		},
		{
			name:        "one disallowed element fails naming it",
			cfg:         listValuesConfig{Items: []string{"a", "c"}},
			wantMessage: listMessage,
		},
		{
			name:        "a disallowed single element fails naming it",
			cfg:         listValuesConfig{Items: []string{"c"}},
			wantMessage: listMessage,
		},
		{
			name: "named slice type is checked element-wise",
			cfg:  namedConfig{Items: names{"a", "b"}},
		},
		{
			name:        "named slice type fails naming the element",
			cfg:         namedConfig{Items: names{"b", "c"}},
			wantMessage: listMessage,
		},
		{
			name: "array is checked element-wise",
			cfg:  arrayConfig{Items: [2]string{"a", "b"}},
		},
		{
			name:        "array fails naming the element",
			cfg:         arrayConfig{Items: [2]string{"b", "c"}},
			wantMessage: listMessage,
		},
		{
			name: "nil pointer to a list passes",
			cfg:  pointerConfig{},
		},
		{
			name:        "pointer to a list fails naming the element",
			cfg:         pointerConfig{Items: &[]string{"a", "c"}},
			wantMessage: listMessage,
		},
		{
			name: "scalar value keeps its message",
			cfg:  scalarConfig{Level: "invalid"},
			wantMessage: `config field "Level": invalid value "invalid", ` +
				`must be one of: [debug info warn]`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := ValidateConfig(tt.cfg)
			if tt.wantMessage == "" {
				testutil.AssertNoError(t, err)

				return
			}

			testutil.AssertErrorIs(t, err, ErrInvalidEnum)
			assertErrorContains(t, err, tt.wantMessage)
		})
	}
}

// TestUpdateTagDefaultsFromConfig_ListFieldKeepsItsElements pins the declared
// form of a list the config-file overlay hands on as a flag default.
func TestUpdateTagDefaultsFromConfig_ListFieldKeepsItsElements(t *testing.T) {
	t.Parallel()

	type Config struct {
		Items []string `flag:"items" default:"a" values:"a,b"`
	}

	registry := MustNewFlagRegistryForTest(t, &Config{})

	cfg := Config{Items: []string{"a", "b"}}
	registry.updateTagDefaultsFromConfig(&cfg, []string{"Items"})

	for tag := range registry.TagsSeq() {
		if tag.Name == "items" {
			testutil.AssertFieldEqString(t, tag.Default, "a,b", "items default")

			return
		}
	}

	t.Fatal("expected an items tag")
}

// TestExecute_ListFromConfigFileKeepsItsElements runs a list set by a config
// file on a flag without a values tag: the handler must receive the file's
// elements, not one rendered blob.
func TestExecute_ListFromConfigFileKeepsItsElements(t *testing.T) {
	t.Parallel()

	type plainListConfig struct {
		Items []string `flag:"items" json:"items" help:"Items to include"`
	}

	configPath := filepath.Join(t.TempDir(), "config.json")
	err := os.WriteFile(configPath, []byte(`{"items": ["a", "b"]}`), 0o600)
	testutil.AssertNoError(t, err)

	cli, run := listValuesCLI(
		t,
		plainListConfig{},
		func(cfg *plainListConfig) []string { return cfg.Items },
		WithConfigFileLoader(&jsonFileLoader{path: configPath}, configPath),
	)

	testutil.AssertNoError(t, cli.ExecuteWithArgs(t.Context(), []string{"run"}))

	testutil.AssertBoolTrue(t, run.ran, "handler ran")
	testutil.AssertStringSlicesEqual(t, run.items, []string{"a", "b"}, "items")
}

// TestExecute_ListValuesFromConfigFile runs a list set by a config file: the
// CLI hands it on as the flag default, where it must keep its elements.
func TestExecute_ListValuesFromConfigFile(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		config string // the JSON config file body
		args   []string
		// want is what the handler must receive; nil when it must not run.
		want []string
		// wantBad is the element the error must name; empty when the run passes.
		wantBad string
	}{
		{
			name:   "allowed elements from the config file reach the handler",
			config: `{"items": ["a", "b"]}`,
			args:   []string{"run"},
			want:   []string{"a", "b"},
		},
		{
			name:    "one disallowed element from the config file fails naming it",
			config:  `{"items": ["a", "c"]}`,
			args:    []string{"run"},
			wantBad: "c",
		},
		{
			name:   "an explicit flag overrides the config file",
			config: `{"items": ["a", "c"]}`,
			args:   []string{"run", "--items", "b"},
			want:   []string{"b"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			configPath := filepath.Join(t.TempDir(), "config.json")
			err := os.WriteFile(configPath, []byte(tt.config), 0o600)
			testutil.AssertNoError(t, err)

			cli, run := listValuesCLI(
				t,
				listValuesConfig{},
				func(cfg *listValuesConfig) []string { return cfg.Items },
				WithConfigFileLoader(&jsonFileLoader{path: configPath}, configPath),
			)

			err = cli.ExecuteWithArgs(t.Context(), tt.args)
			if tt.wantBad == "" {
				testutil.AssertNoError(t, err)
				testutil.AssertBoolTrue(t, run.ran, "handler ran")
				testutil.AssertStringSlicesEqual(t, run.items, tt.want, "items")

				return
			}

			testutil.AssertErrorIs(t, err, ErrInvalidEnum)
			assertErrorContains(t, err, elementInError(tt.wantBad))
			testutil.AssertBoolFalse(t, run.ran, "handler ran")
		})
	}
}
