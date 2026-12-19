package core

import (
	"bytes"
	"maps"
	"strings"
	"testing"

	"github.com/spf13/cobra"

	"github.com/larsartmann/cmdguard/core/testutil"
)

// reuseMarker is what the transforms below append to the live help text; a
// second styling pass would append it a second time.
const reuseMarker = " <<styled>>"

// reuseRuns is how often one CLI is executed to prove that styling does not
// stack: once, twice (the reuse case), and once more.
const reuseRuns = 3

// reuseRootLong is a root long description for the tests that show the
// root's help.
const reuseRootLong = "# App\n\nRoot description."

// helpFields selects which of a command's help texts a test transform touches.
type helpFields struct {
	long    bool
	example bool
}

// appendMarker does to the live fields what a terminal styling transform
// does: it appends marker to the selected non-empty help text of every
// command in the tree.
func appendMarker(cmd *cobra.Command, marker string, fields helpFields) {
	if fields.long && cmd.Long != "" {
		cmd.Long += marker
	}

	if fields.example && cmd.Example != "" {
		cmd.Example += marker
	}

	for _, sub := range cmd.Commands() {
		appendMarker(sub, marker, fields)
	}
}

// markerTransform wraps appendMarker as a registered help transform.
func markerTransform(marker string, fields helpFields) HelpTransformFunc {
	return func(cmd *cobra.Command) {
		appendMarker(cmd, marker, fields)
	}
}

// registerLateHelpTransform adds a transform to an already constructed CLI:
// an option that becomes effective between two Executes.
func registerLateHelpTransform[T any](cli *CLI[T], fn HelpTransformFunc) {
	WithHelpTransform(fn)(&cli.spec)
}

// subcommandNamed returns the direct child of cmd with the given name.
func subcommandNamed(cmd *cobra.Command, name string) *cobra.Command {
	for _, sub := range cmd.Commands() {
		if sub.Name() == name {
			return sub
		}
	}

	return nil
}

// annotatedCommands lists every command in the tree that carries a pristine
// help snapshot.
func annotatedCommands(cmd *cobra.Command) []*cobra.Command {
	var found []*cobra.Command

	if _, ok := cmd.Annotations[pristineHelpAnnotation]; ok {
		found = append(found, cmd)
	}

	for _, sub := range cmd.Commands() {
		found = append(found, annotatedCommands(sub)...)
	}

	return found
}

// helpAnnotations maps the path of every snapshotted command to its raw
// pristine-help annotation.
func helpAnnotations(cmd *cobra.Command) map[string]string {
	found := make(map[string]string)

	if encoded, ok := cmd.Annotations[pristineHelpAnnotation]; ok {
		found[cmd.CommandPath()] = encoded
	}

	for _, sub := range cmd.Commands() {
		maps.Copy(found, helpAnnotations(sub))
	}

	return found
}

// readDescribeHelp returns the help text the describe contract serves for
// the scan command.
func readDescribeHelp(t *testing.T, cli *CLI[pristineConfig]) string {
	t.Helper()

	scan := scanDescription(cli.Describe())
	if scan == nil {
		t.Fatal("expected scan command in description")
	}

	return scan.Long + "\n" + scan.Example
}

// readGeneratedDocs returns the generated markdown documentation.
func readGeneratedDocs(t *testing.T, cli *CLI[pristineConfig]) string {
	t.Helper()

	var docs bytes.Buffer

	testutil.AssertNoError(t, cli.GenerateDocs(&docs))

	return docs.String()
}

// TestHelpTransform_RepeatedExecuteStylesEachTextOnce pins the reuse
// contract of WithHelpTransform: a CLI may be executed again, and every
// command's live Long and Example must carry the transform's output exactly
// once, never stacked on top of an earlier pass.
func TestHelpTransform_RepeatedExecuteStylesEachTextOnce(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		fields helpFields
		runs   int
	}{
		{
			name:   "long and example after one execute",
			fields: helpFields{long: true, example: true},
			runs:   1,
		},
		{
			name:   "long and example after two executes",
			fields: helpFields{long: true, example: true},
			runs:   2,
		},
		{
			name:   "long and example after three executes",
			fields: helpFields{long: true, example: true},
			runs:   reuseRuns,
		},
		{
			name:   "long only after two executes",
			fields: helpFields{long: true},
			runs:   2,
		},
		{
			name:   "example only after two executes",
			fields: helpFields{example: true},
			runs:   2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			cli, _, _ := newPristineCLI(t, WithHelpTransform(markerTransform(reuseMarker, tt.fields)))

			for range tt.runs {
				testutil.AssertNoError(t, cli.ExecuteWithArgs(t.Context(), []string{"describe"}))
			}

			scan := subcommandNamed(cli.RootCommand(), "scan")
			if scan == nil {
				t.Fatal("expected scan command")
			}

			if got := strings.Count(scan.Long, reuseMarker); tt.fields.long && got != 1 {
				t.Errorf("Long must carry the transform output exactly once: got %d markers in %q", got, scan.Long)
			}

			if got := strings.Count(scan.Example, reuseMarker); tt.fields.example && got != 1 {
				t.Errorf(
					"Example must carry the transform output exactly once: got %d markers in %q",
					got, scan.Example,
				)
			}

			assertTreeStyledOnce(t, cli.RootCommand(), reuseMarker, tt.fields)
		})
	}
}

// assertTreeStyledOnce checks every snapshotted command in the tree: its
// live help text is the pristine text plus one marker per touched field.
func assertTreeStyledOnce(t *testing.T, root *cobra.Command, marker string, fields helpFields) {
	t.Helper()

	for _, cmd := range annotatedCommands(root) {
		long, example := pristineHelpFor(cmd)

		wantLong, wantExample := long, example

		if fields.long && long != "" {
			wantLong += marker
		}

		if fields.example && example != "" {
			wantExample += marker
		}

		if cmd.Long != wantLong || cmd.Example != wantExample {
			t.Errorf(
				"%s: live help must be the pristine text styled exactly once: got long=%q example=%q, want long=%q example=%q",
				cmd.CommandPath(),
				cmd.Long,
				cmd.Example,
				wantLong,
				wantExample,
			)
		}
	}
}

// TestHelpTransform_TerminalHelpIsStableAcrossExecutes shows a command's
// help twice on the same CLI: what the terminal prints after the second
// Execute must be byte-identical to the first.
func TestHelpTransform_TerminalHelpIsStableAcrossExecutes(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		// long is the root's long description; empty leaves the root
		// without one.
		long string
		args []string
	}{
		{name: "long help flag", args: []string{"scan", "--help"}},
		{name: "short help flag", args: []string{"scan", "-h"}},
		{name: "help command", args: []string{"help", "scan"}},
		{name: "root help", long: reuseRootLong, args: []string{"--help"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			opts := []CLIOption{
				WithHelpTransform(markerTransform(reuseMarker, helpFields{long: true, example: true})),
			}

			if tt.long != "" {
				opts = append(opts, WithCLILong(tt.long))
			}

			cli, _, _ := newPristineCLI(t, opts...)

			outputs := make([]string, 0, 2)

			for range 2 {
				var out bytes.Buffer

				cli.RootCommand().SetOut(&out)
				testutil.AssertNoError(t, cli.ExecuteWithArgs(t.Context(), tt.args))

				outputs = append(outputs, out.String())
			}

			first, second := outputs[0], outputs[1]

			if !strings.Contains(first, reuseMarker) {
				t.Fatalf("first Execute: the transform must reach the terminal help, got:\n%s", first)
			}

			if first != second {
				t.Errorf(
					"terminal help must be byte-identical across repeated Execute.\nfirst:\n%s\nsecond:\n%s",
					first,
					second,
				)
			}
		})
	}
}

// TestHelpTransform_ContractReadersKeepPristineTextAcrossExecutes: the
// describe contract and the generated docs keep serving the author's text
// after every Execute, however often the CLI ran.
func TestHelpTransform_ContractReadersKeepPristineTextAcrossExecutes(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		read func(t *testing.T, cli *CLI[pristineConfig]) string
	}{
		{name: "describe contract", read: readDescribeHelp},
		{name: "generated docs", read: readGeneratedDocs},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			cli, wantLong, wantExample := newPristineCLI(t,
				WithHelpTransform(markerTransform(reuseMarker, helpFields{long: true, example: true})))

			for run := 1; run <= reuseRuns; run++ {
				testutil.AssertNoError(t, cli.ExecuteWithArgs(t.Context(), []string{"describe"}))

				got := tt.read(t, cli)

				if strings.Contains(got, reuseMarker) {
					t.Errorf("execute %d: the reader must not carry transformed bytes, got:\n%s", run, got)
				}

				if !strings.Contains(got, wantLong) || !strings.Contains(got, wantExample) {
					t.Errorf("execute %d: the reader must serve the pristine help text, got:\n%s", run, got)
				}
			}
		})
	}
}

// TestHelpTransform_RegisteredBetweenExecutesAppliesOnce: a transform that
// becomes effective after the CLI already ran must style the original text
// exactly once, and must not make the earlier transforms stack either. Each
// row lists one marker per Execute: the first is registered at construction
// (empty for a CLI that starts without a transform), every later one between
// two Executes.
func TestHelpTransform_RegisteredBetweenExecutesAppliesOnce(t *testing.T) {
	t.Parallel()

	const (
		firstMarker  = " <<first>>"
		secondMarker = " <<second>>"
		thirdMarker  = " <<third>>"
	)

	tests := []struct {
		name       string
		perExecute []string
	}{
		{name: "added to a styling CLI", perExecute: []string{firstMarker, secondMarker}},
		{name: "added to a CLI without any transform", perExecute: []string{"", secondMarker}},
		{name: "one per execute", perExecute: []string{firstMarker, secondMarker, thirdMarker}},
	}

	fields := helpFields{long: true, example: true}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var opts []CLIOption

			if initial := tt.perExecute[0]; initial != "" {
				opts = append(opts, WithHelpTransform(markerTransform(initial, fields)))
			}

			cli, wantLong, wantExample := newPristineCLI(t, opts...)

			var styled string

			for i, marker := range tt.perExecute {
				if i > 0 {
					registerLateHelpTransform(cli, markerTransform(marker, fields))
				}

				if marker != "" {
					styled += marker
				}

				testutil.AssertNoError(t, cli.ExecuteWithArgs(t.Context(), []string{"describe"}))

				scan := subcommandNamed(cli.RootCommand(), "scan")
				if scan == nil {
					t.Fatal("expected scan command")
				}

				if scan.Long != wantLong+styled || scan.Example != wantExample+styled {
					t.Errorf(
						"execute %d: live help must carry every registered transform exactly once: "+
							"got long=%q example=%q, want long=%q example=%q",
						i+1, scan.Long, scan.Example, wantLong+styled, wantExample+styled,
					)
				}

				if got := readDescribeHelp(t, cli); got != wantLong+"\n"+wantExample {
					t.Errorf("execute %d: describe must keep serving the pristine text, got:\n%s", i+1, got)
				}
			}
		})
	}
}

// TestHelpTransform_NoneLeavesHelpUntouchedAcrossExecutes: without a
// transform nothing changes between Executes — neither the live help text
// nor the pristine snapshot.
func TestHelpTransform_NoneLeavesHelpUntouchedAcrossExecutes(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		runs int
	}{
		{name: "after one execute", runs: 1},
		{name: "after two executes", runs: 2},
		{name: "after three executes", runs: reuseRuns},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			cli, wantLong, wantExample := newPristineCLI(t)

			var first map[string]string

			for run := 1; run <= tt.runs; run++ {
				testutil.AssertNoError(t, cli.ExecuteWithArgs(t.Context(), []string{"describe"}))

				snapshot := helpAnnotations(cli.RootCommand())

				if run == 1 {
					first = snapshot

					continue
				}

				for path, want := range first {
					if got, ok := snapshot[path]; ok && got != want {
						t.Errorf("execute %d: pristine snapshot of %s drifted: got %q, want %q", run, path, got, want)
					}
				}
			}

			for _, cmd := range annotatedCommands(cli.RootCommand()) {
				long, example := pristineHelpFor(cmd)

				if cmd.Long != long || cmd.Example != example {
					t.Errorf(
						"%s: live help must stay untouched without a transform: got long=%q example=%q, want long=%q example=%q",
						cmd.CommandPath(),
						cmd.Long,
						cmd.Example,
						long,
						example,
					)
				}
			}

			scan := subcommandNamed(cli.RootCommand(), "scan")
			if scan == nil {
				t.Fatal("expected scan command")
			}

			if scan.Long != wantLong || scan.Example != wantExample {
				t.Errorf("help must round-trip unchanged: got long=%q example=%q", scan.Long, scan.Example)
			}

			if got := readDescribeHelp(t, cli); got != wantLong+"\n"+wantExample {
				t.Errorf("describe must keep serving the pristine text, got:\n%s", got)
			}
		})
	}
}
