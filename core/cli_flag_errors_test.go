package core

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/spf13/cobra"

	"github.com/larsartmann/cmdguard/core/testutil"
)

// flagErrConfig is the root config of the flag-parse error tests. verbose is
// the suggestion target; timeout is converted by FlagRegistry.ParseFlags, the
// parse step after cobra's own, so a bad value fails there instead of in
// cobra.
type flagErrConfig struct {
	Verbose bool     `default:"false" flag:"verbose" help:"Enable verbose output" short:"v"`
	Name    string   `                flag:"name"    help:"Name to greet"`
	Timeout Duration `default:"30s"   flag:"timeout" help:"How long to wait"`
}

// newFlagErrCLI builds a silenced CLI whose single "run" command records
// whether its handler ran: a parse failure must stop before the handler.
func newFlagErrCLI[T any](t *testing.T, defaults T, opts ...CLIOption) (*CLI[T], *bool) {
	t.Helper()

	cli, err := NewCLI("app", "App", defaults, append([]CLIOption{WithSilenceErrors()}, opts...)...)
	testutil.AssertNoError(t, err)

	ran := new(bool)

	cmd, err := NewCommand(
		"run",
		NoFlags{},
		func(_ context.Context, _ *T, _ NoFlags) error {
			*ran = true

			return nil
		},
		WithShort("run the flag error probe"),
	)
	testutil.AssertNoError(t, err)
	testutil.AssertNoError(t, AddCommand(cli, cmd))

	return cli, ran
}

// factFor returns sentinel's row in the canonical fact table, the one source
// of a sentinel's class, machine code, and hint.
func factFor(t *testing.T, sentinel error) sentinelFact {
	t.Helper()

	for _, fact := range sentinelFacts() {
		if errors.Is(sentinel, fact.match) {
			return fact
		}
	}

	t.Fatalf("no fact-table row for %v", sentinel)

	return sentinelFact{}
}

// assertFlagParseFailure checks the contracts every flag-parse failure keeps:
// the sentinel, its fact-table classification, and a message that names the
// sentinel exactly once.
func assertFlagParseFailure(t *testing.T, err error, wantCode string) {
	t.Helper()

	testutil.AssertExpectedError(t, err)
	testutil.AssertErrorIs(t, err, ErrFlagParseFailed)
	testutil.AssertEqual(t, ErrorCode(err), wantCode)
	testutil.AssertEqual(t, classifyError(err), "flag")
	testutil.AssertBoolTrue(t, ErrorHint(err) != "", "ErrorHint")
	testutil.AssertEqual(t, strings.Count(err.Error(), ErrFlagParseFailed.Error()), 1)
}

// TestFlagParseErrorCarriesSentinel covers cobra's own parse errors: they
// used to surface with no sentinel, no hint, and no class.
func TestFlagParseErrorCarriesSentinel(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name           string
		args           []string
		wantMessage    string // pflag's own text, kept verbatim under the sentinel prefix
		wantSuggestion string // the "(did you mean ...)" suffix, empty when none is expected
	}{
		{
			name:        "unknown flag",
			args:        []string{"run", "--zzzzzzzzzz"},
			wantMessage: "unknown flag: --zzzzzzzzzz",
		},
		{
			name:        "flag without a value",
			args:        []string{"run", "--name"},
			wantMessage: "flag needs an argument: --name",
		},
		{
			name:        "unknown shorthand flag",
			args:        []string{"run", "-z"},
			wantMessage: "unknown shorthand flag: 'z' in -z",
		},
		{
			name:           "misspelled flag suggests the accepted one",
			args:           []string{"run", "--verbos"},
			wantMessage:    "unknown flag: --verbos",
			wantSuggestion: "did you mean --verbose?",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			cli, ran := newFlagErrCLI(t, flagErrConfig{})

			err := cli.ExecuteWithArgs(t.Context(), tt.args)

			assertFlagParseFailure(t, err, "flag_parse_failed")
			testutil.AssertEqual(t, ErrorHint(err), factFor(t, ErrFlagParseFailed).hint)
			testutil.AssertEqual(t, *ran, false)
			assertStringContains(t, err.Error(), tt.wantMessage)

			if tt.wantSuggestion == "" {
				testutil.AssertEqual(t, strings.Contains(err.Error(), "did you mean"), false)

				return
			}

			assertStringContains(t, err.Error(), tt.wantSuggestion)

			flagErr, ok := errors.AsType[*FlagError](err)
			if !ok {
				t.Fatalf("a misspelled flag must be reported as a *FlagError, got %T: %v", err, err)
			}

			testutil.AssertEqual(t, flagErr.FlagName, "verbos")
			testutil.AssertEqual(t, flagErr.Suggestion, "verbose")
		})
	}
}

// TestFlagParseErrorFromRegistryParse covers cmdguard's own parse step: a
// value cobra accepts but the typed registry cannot convert.
func TestFlagParseErrorFromRegistryParse(t *testing.T) {
	t.Parallel()

	cli, ran := newFlagErrCLI(t, flagErrConfig{})

	err := cli.ExecuteWithArgs(t.Context(), []string{"run", "--timeout", "bogus"})

	assertFlagParseFailure(t, err, "invalid_duration")
	testutil.AssertErrorIs(t, err, ErrInvalidDuration)
	testutil.AssertEqual(t, *ran, false)

	// Both wrap sites keep their prefix; the second adds no second sentinel.
	assertStringContains(
		t,
		err.Error(),
		"parsing global flags: "+ErrFlagParseFailed.Error()+": parsing flags for command \"run\":",
	)
}

func TestFlagParseErrorExitCode(t *testing.T) {
	t.Parallel()

	flagPolicy := ExitCodePolicy{ByClass: map[string]int{"flag": 2}}

	tests := []struct {
		name   string
		args   []string
		policy ExitCodePolicy
		want   int
	}{
		{
			name:   "unknown flag exits 2 under the flag class policy",
			args:   []string{"run", "--zzzzzzzzzz"},
			policy: flagPolicy,
			want:   2,
		},
		{
			name:   "flag without a value exits 2 under the flag class policy",
			args:   []string{"run", "--name"},
			policy: flagPolicy,
			want:   2,
		},
		{
			name:   "unknown flag stays at 1 under the default policy",
			args:   []string{"run", "--zzzzzzzzzz"},
			policy: ExitCodePolicy{},
			want:   1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			cli, _ := newFlagErrCLI(t, flagErrConfig{}, WithExitCodePolicy(tt.policy))
			exit, codes := recordExitCodes()

			err := cli.ExecuteWithArgsToExit(t.Context(), tt.args, exit)

			assertFlagParseFailure(t, err, "flag_parse_failed")
			testutil.AssertEqual(t, cli.exitCode(err), tt.want)

			if !slices.Equal(*codes, []int{tt.want}) {
				t.Errorf("exit codes = %v, want [%d]", *codes, tt.want)
			}
		})
	}
}

// TestFlagParseErrorJSONEnvelope pins the machine contract an agent switches
// on: a cobra-level parse failure reaches the JSON error envelope classified.
//
//nolint:paralleltest // os.Stderr manipulation
func TestFlagParseErrorJSONEnvelope(t *testing.T) {
	cli, _ := newFlagErrCLI(t, flagErrConfig{}, WithOutputFormatName("json"))

	oldStderr := os.Stderr

	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("pipe: %v", err)
	}

	os.Stderr = w

	execErr := cli.ExecuteWithArgs(t.Context(), []string{"run", "--zzzzzzzzzz"})

	w.Close()
	os.Stderr = oldStderr

	var buf bytes.Buffer

	_, _ = buf.ReadFrom(r)
	_ = r.Close()

	var envelope jsonErrorEnvelope

	testutil.AssertNoError(t, json.Unmarshal(buf.Bytes(), &envelope))
	testutil.AssertEqual(t, envelope.Error.Type, "flag")
	testutil.AssertEqual(t, envelope.Error.ErrorCode, "flag_parse_failed")
	testutil.AssertEqual(t, envelope.Error.Hint, factFor(t, ErrFlagParseFailed).hint)
	testutil.AssertEqual(t, envelope.Error.Code, 1)
	assertStringContains(t, envelope.Error.Message, "unknown flag: --zzzzzzzzzz")

	assertFlagParseFailure(t, execErr, "flag_parse_failed")
}

// TestFlagParseErrorKeepsConsumerHook proves consumer-wins: a FlagErrorFunc a
// consumer installed through raw cobra still runs, and its error is the one
// that gets tagged.
func TestFlagParseErrorKeepsConsumerHook(t *testing.T) {
	t.Parallel()

	rawRunE := func(_ *cobra.Command, _ []string) error { return nil }

	tests := []struct {
		name    string
		command string
		install func(cli *CLI[flagErrConfig], hook func(*cobra.Command, error) error)
	}{
		{
			name:    "root hook replaced after construction",
			command: "run",
			install: func(cli *CLI[flagErrConfig], hook func(*cobra.Command, error) error) {
				cli.RootCommand().SetFlagErrorFunc(hook)
			},
		},
		{
			name:    "subcommand hook set through raw cobra",
			command: "raw",
			install: func(cli *CLI[flagErrConfig], hook func(*cobra.Command, error) error) {
				raw := &cobra.Command{Use: "raw", Short: "a raw cobra command", RunE: rawRunE}
				cli.RootCommand().AddCommand(raw)
				raw.SetFlagErrorFunc(hook)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			cli, _ := newFlagErrCLI(t, flagErrConfig{})

			calls := 0

			tt.install(cli, func(_ *cobra.Command, err error) error {
				calls++

				return fmt.Errorf("consumer hook: %w", err)
			})

			err := cli.ExecuteWithArgs(t.Context(), []string{tt.command, "--zzzzzzzzzz"})

			assertFlagParseFailure(t, err, "flag_parse_failed")
			assertStringContains(t, err.Error(), "consumer hook: unknown flag: --zzzzzzzzzz")
			testutil.AssertEqual(t, calls, 1)
		})
	}
}

// TestFlagParseErrorConsumerHookMaySwallow keeps cobra's own contract for a
// FlagErrorFunc: one that returns nil cancels the run without an error, and
// cmdguard does not resurrect the failure.
func TestFlagParseErrorConsumerHookMaySwallow(t *testing.T) {
	t.Parallel()

	cli, ran := newFlagErrCLI(t, flagErrConfig{})

	cli.RootCommand().SetFlagErrorFunc(func(_ *cobra.Command, _ error) error { return nil })

	testutil.AssertNoError(t, cli.ExecuteWithArgs(t.Context(), []string{"run", "--zzzzzzzzzz"}))
	testutil.AssertEqual(t, *ran, false)
}

// TestFlagParseErrorRepeatedExecute proves a second run neither re-wraps nor
// nests the consumer hook: the messages are identical and the consumer hook
// is called exactly once per run.
func TestFlagParseErrorRepeatedExecute(t *testing.T) {
	t.Parallel()

	cli, _ := newFlagErrCLI(t, flagErrConfig{})

	calls := 0

	cli.RootCommand().SetFlagErrorFunc(func(_ *cobra.Command, err error) error {
		calls++

		return fmt.Errorf("consumer hook: %w", err)
	})

	var first string

	for run := range 2 {
		err := cli.ExecuteWithArgs(t.Context(), []string{"run", "--zzzzzzzzzz"})

		assertFlagParseFailure(t, err, "flag_parse_failed")

		if run == 0 {
			first = err.Error()

			continue
		}

		testutil.AssertEqual(t, err.Error(), first)
	}

	testutil.AssertEqual(t, calls, 2)
}

// TestFlagParseErrorLeavesPostParseValidation pins that the two post-parse
// validations are not parse failures: same sentinel, same class, as before.
func TestFlagParseErrorLeavesPostParseValidation(t *testing.T) {
	t.Parallel()

	type validationConfig struct {
		Name string `flag:"name" help:"Name to greet"   required:"true"`
		Mode string `flag:"mode" help:"Deployment mode"                 values:"dev,prod"`
	}

	tests := []struct {
		name     string
		args     []string
		sentinel error
	}{
		{
			name:     "missing required flag",
			args:     []string{"run"},
			sentinel: ErrRequiredFlag,
		},
		{
			name:     "invalid enum value",
			args:     []string{"run", "--name", "Ada", "--mode", "bogus"},
			sentinel: ErrInvalidEnum,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			cli, _ := newFlagErrCLI(t, validationConfig{})

			err := cli.ExecuteWithArgs(t.Context(), tt.args)

			testutil.AssertExpectedError(t, err)
			testutil.AssertErrorIs(t, err, tt.sentinel)

			fact := factFor(t, tt.sentinel)

			testutil.AssertEqual(t, classifyError(err), fact.class)
			testutil.AssertEqual(t, ErrorCode(err), fact.code)
			testutil.AssertEqual(t, ErrorHint(err), fact.hint)
			testutil.AssertEqual(t, errors.Is(err, ErrFlagParseFailed), false)
		})
	}
}
