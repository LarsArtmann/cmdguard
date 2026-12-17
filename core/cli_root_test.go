package core

import (
	"bytes"
	"context"
	"errors"
	"io"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/spf13/cobra"

	"github.com/larsartmann/cmdguard/core/testutil"
)

// rootHandlerConfig is the config shared by the root handler tests. Its flag
// proves the handler receives the resolved config.
type rootHandlerConfig struct {
	Name string `default:"world" flag:"name" help:"name to greet"`
}

var errRootHandlerFailed = errors.New("root handler failed")

// beforeAfterContextMiddleware is the ContextMiddleware counterpart of
// beforeAfterMiddleware: it records "<name>-before" and "<name>-after" around
// next, passing the incoming context through.
func beforeAfterContextMiddleware[T any](order *[]string, name string) ContextMiddleware[T] {
	return func(ctx context.Context, _ *T, _ CommandMetadata, next func(context.Context) error) error {
		*order = append(*order, name+"-before")

		err := next(ctx)

		*order = append(*order, name+"-after")

		return err
	}
}

// captureInfoContextMiddleware captures the CommandMetadata a context
// middleware receives into captured before delegating to next.
func captureInfoContextMiddleware[T any](captured *CommandMetadata) ContextMiddleware[T] {
	return func(ctx context.Context, _ *T, info CommandMetadata, next func(context.Context) error) error {
		*captured = info

		return next(ctx)
	}
}

// assertCallOrder fails the test when got differs from want at any index.
func assertCallOrder(t *testing.T, got, want []string) {
	t.Helper()

	if len(got) != len(want) {
		t.Fatalf("call order = %v, want %v", got, want)

		return
	}

	for i, name := range want {
		if got[i] != name {
			t.Errorf("call[%d] = %q, want %q (full order %v)", i, got[i], name, got)
		}
	}
}

// noOpSubCommand returns a registered-style subcommand that only records
// that it ran.
func noOpSubCommand(calls *int) Command[rootHandlerConfig, NoFlags] {
	return Command[rootHandlerConfig, NoFlags]{
		spec: commandSpec{use: "sub", short: "Sub command"},
		runE: func(_ context.Context, _ *rootHandlerConfig, _ NoFlags) error {
			*calls++

			return nil
		},
	}
}

// rootCompletion returns one candidate and the no-file-completion directive.
func rootCompletion() CompletionFunc {
	return func(_ *cobra.Command, _ []string, _ string) ([]string, cobra.ShellCompDirective) {
		return []string{"one"}, cobra.ShellCompDirectiveNoFileComp
	}
}

func TestWithRootHandler_MiddlewareOrder(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		opts      func(order *[]string) []CLIOption
		wantOrder []string
	}{
		{
			name: "plain middleware wraps the handler",
			opts: func(order *[]string) []CLIOption {
				return []CLIOption{
					WithMiddleware(beforeAfterMiddleware[rootHandlerConfig](order, "mw")),
				}
			},
			wantOrder: []string{"mw-before", "handler", "mw-after"},
		},
		{
			name: "context middleware wraps the handler",
			opts: func(order *[]string) []CLIOption {
				return []CLIOption{
					WithContextMiddleware(beforeAfterContextMiddleware[rootHandlerConfig](order, "ctx")),
				}
			},
			wantOrder: []string{"ctx-before", "handler", "ctx-after"},
		},
		{
			name: "context middleware runs outside plain middleware",
			opts: func(order *[]string) []CLIOption {
				return []CLIOption{
					WithMiddleware(beforeAfterMiddleware[rootHandlerConfig](order, "mw")),
					WithContextMiddleware(beforeAfterContextMiddleware[rootHandlerConfig](order, "ctx")),
				}
			},
			wantOrder: []string{"ctx-before", "mw-before", "handler", "mw-after", "ctx-after"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var order []string

			cli, err := NewCLI("myapp", "My app", rootHandlerConfig{}, append(tt.opts(&order),
				WithRootHandler(func(_ context.Context, _ *rootHandlerConfig) error {
					order = append(order, "handler")

					return nil
				}),
			)...)
			testutil.AssertNoError(t, err)

			testutil.AssertNoError(t, cli.ExecuteWithArgs(t.Context(), []string{}))

			assertCallOrder(t, order, tt.wantOrder)
		})
	}
}

func TestWithRootHandler_ContextMiddlewareTimeoutReachesHandler(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		timeout time.Duration
		handler func(ctx context.Context) error
		wantErr error
	}{
		{
			name:    "expired deadline reaches the handler",
			timeout: time.Millisecond,
			handler: func(ctx context.Context) error {
				<-ctx.Done()

				return ctx.Err()
			},
			wantErr: ErrCommandTimeout,
		},
		{
			name:    "open deadline lets the handler finish",
			timeout: time.Hour,
			handler: func(ctx context.Context) error {
				select {
				case <-ctx.Done():
					return ctx.Err()
				default:
					return nil
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var (
				handlerCalled bool
				hasDeadline   bool
			)

			cli, err := NewCLI("myapp", "My app", rootHandlerConfig{},
				WithContextMiddleware(TimeoutMiddleware[rootHandlerConfig](tt.timeout)),
				WithRootHandler(func(ctx context.Context, _ *rootHandlerConfig) error {
					handlerCalled = true
					_, hasDeadline = ctx.Deadline()

					return tt.handler(ctx)
				}),
			)
			testutil.AssertNoError(t, err)

			cli.RootCommand().SetErr(io.Discard)

			err = cli.ExecuteWithArgs(t.Context(), []string{})

			if !handlerCalled {
				t.Fatal("root handler was not called")
			}

			if !hasDeadline {
				t.Error("root handler context carries no deadline: the context middleware did not reach it")
			}

			if tt.wantErr == nil {
				testutil.AssertNoError(t, err)

				return
			}

			testutil.AssertErrorIs(t, err, tt.wantErr)
		})
	}
}

func TestWithRootHandler_CleanupHooksWrapRootHandler(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		handlerErr error
	}{
		{name: "successful handler", handlerErr: nil},
		{name: "failing handler", handlerErr: errRootHandlerFailed},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var (
				order       []string
				seenCmdName string
				seenRunErr  error
				seenCfg     *rootHandlerConfig
			)

			cli, err := NewCLI("myapp", "My app", rootHandlerConfig{},
				WithMiddleware(beforeAfterMiddleware[rootHandlerConfig](&order, "mw")),
				WithCleanup(func(cmd *cobra.Command, cfg *rootHandlerConfig, runErr error) error {
					order = append(order, "cleanup")
					seenCmdName = cmd.Name()
					seenRunErr = runErr
					seenCfg = cfg

					return nil
				}),
				WithRootHandler(func(_ context.Context, _ *rootHandlerConfig) error {
					order = append(order, "handler")

					return tt.handlerErr
				}),
			)
			testutil.AssertNoError(t, err)

			cli.RootCommand().SetErr(io.Discard)

			err = cli.ExecuteWithArgs(t.Context(), []string{})

			// Hooks are the outermost layer: the whole chain, including the
			// middleware post-phase, completes before a hook runs.
			assertCallOrder(t, order, []string{"mw-before", "handler", "mw-after", "cleanup"})

			testutil.AssertFieldEqString(t, seenCmdName, "myapp", "cleanup hook command")

			if !errors.Is(seenRunErr, tt.handlerErr) {
				t.Errorf("cleanup hook received runErr = %v, want %v", seenRunErr, tt.handlerErr)
			}

			if seenCfg == nil || seenCfg != cli.Config() {
				t.Errorf("cleanup hook received cfg %p, want the resolved config %p", seenCfg, cli.Config())
			}

			if tt.handlerErr == nil {
				testutil.AssertNoError(t, err)

				return
			}

			testutil.AssertErrorIs(t, err, tt.handlerErr)
		})
	}
}

func TestWithRootHandler_ReceivesResolvedConfig(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		args     []string
		wantName string
	}{
		{name: "tag default", args: []string{}, wantName: "world"},
		{name: "flag value", args: []string{"--name", "alice"}, wantName: "alice"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var (
				seenName string
				seenCfg  *rootHandlerConfig
			)

			cli, err := NewCLI("myapp", "My app", rootHandlerConfig{},
				WithRootHandler(func(_ context.Context, cfg *rootHandlerConfig) error {
					seenName = cfg.Name
					seenCfg = cfg

					return nil
				}),
			)
			testutil.AssertNoError(t, err)

			testutil.AssertNoError(t, cli.ExecuteWithArgs(t.Context(), tt.args))

			// cfg is the resolved config object itself, not a copy: the same
			// pointer CLI.Config hands out.
			testutil.AssertFieldEqString(t, seenName, tt.wantName, "cfg.Name seen by the root handler")

			testutil.AssertPointerEq(t, seenCfg, cli.Config())
		})
	}
}

func TestWithRootHandler_ArgsFromContext(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		args     []string
		wantArgs []string
	}{
		{name: "no positionals", args: []string{}, wantArgs: nil},
		{
			name:     "positionals beside a flag",
			args:     []string{"./a", "--name", "x", "./b"},
			wantArgs: []string{"./a", "./b"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var seenArgs []string

			cli, err := NewCLI("myapp", "My app", rootHandlerConfig{},
				WithRootHandler(func(ctx context.Context, _ *rootHandlerConfig) error {
					seenArgs = ArgsFromContext(ctx)

					return nil
				}),
			)
			testutil.AssertNoError(t, err)

			// A registered subcommand proves positionals reach the root even
			// though the root has subcommands.
			var subCalls int

			testutil.AssertNoError(t, AddCommand(cli, noOpSubCommand(&subCalls)))

			testutil.AssertNoError(t, cli.ExecuteWithArgs(t.Context(), tt.args))

			testutil.AssertStringSlicesEqual(t, seenArgs, tt.wantArgs, "ArgsFromContext")
		})
	}
}

func TestWithRootHandler_CommandMetadata(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		opts func(captured *CommandMetadata) []CLIOption
	}{
		{
			name: "seen by plain middleware",
			opts: func(captured *CommandMetadata) []CLIOption {
				return []CLIOption{WithMiddleware(captureInfoMiddleware[rootHandlerConfig](captured))}
			},
		},
		{
			name: "seen by context middleware",
			opts: func(captured *CommandMetadata) []CLIOption {
				return []CLIOption{
					WithContextMiddleware(captureInfoContextMiddleware[rootHandlerConfig](captured)),
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var captured CommandMetadata

			cli, err := NewCLI("myapp", "My app", rootHandlerConfig{}, append(tt.opts(&captured),
				WithRootHandler(func(context.Context, *rootHandlerConfig) error { return nil }),
			)...)
			testutil.AssertNoError(t, err)

			testutil.AssertNoError(t, cli.ExecuteWithArgs(t.Context(), []string{}))

			want := CommandMetadata{Name: "myapp", FullPath: "myapp", Phase: PhaseRun, HasRunE: true}
			testutil.AssertEqual(t, captured, want)
		})
	}
}

func TestWithRootHandler_ErrorPropagatesThroughChain(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		opts func(seenErr *error) []CLIOption
	}{
		{
			name: "plain middleware observes the handler error",
			opts: func(seenErr *error) []CLIOption {
				return []CLIOption{
					WithMiddleware(
						func(_ context.Context, _ *rootHandlerConfig, _ CommandMetadata, next func() error) error {
							err := next()
							*seenErr = err

							return err
						},
					),
				}
			},
		},
		{
			name: "context middleware observes the handler error",
			opts: func(seenErr *error) []CLIOption {
				return []CLIOption{
					WithContextMiddleware(
						func(ctx context.Context, _ *rootHandlerConfig, _ CommandMetadata, next func(context.Context) error) error {
							err := next(ctx)
							*seenErr = err

							return err
						},
					),
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var seenErr error

			cli, err := NewCLI("myapp", "My app", rootHandlerConfig{}, append(tt.opts(&seenErr),
				WithRootHandler(func(context.Context, *rootHandlerConfig) error {
					return errRootHandlerFailed
				}),
			)...)
			testutil.AssertNoError(t, err)

			cli.RootCommand().SetErr(io.Discard)

			err = cli.ExecuteWithArgs(t.Context(), []string{})

			testutil.AssertErrorIs(t, err, errRootHandlerFailed)
			testutil.AssertErrorIs(t, seenErr, errRootHandlerFailed)
		})
	}
}

// TestWithRootHandler_RepeatedExecuteRunsHandlerOncePerRun guards the
// construction-time wiring: a chain installed per Execute would wrap the
// already-wrapped root RunE again, and every marker below would repeat.
func TestWithRootHandler_RepeatedExecuteRunsHandlerOncePerRun(t *testing.T) {
	t.Parallel()

	const runs = 3

	var order []string

	cli, err := NewCLI("myapp", "My app", rootHandlerConfig{},
		WithMiddleware(beforeAfterMiddleware[rootHandlerConfig](&order, "mw")),
		WithCleanup(func(*cobra.Command, *rootHandlerConfig, error) error {
			order = append(order, "cleanup")

			return nil
		}),
		WithRootHandler(func(_ context.Context, _ *rootHandlerConfig) error {
			order = append(order, "handler")

			return nil
		}),
	)
	testutil.AssertNoError(t, err)

	for range runs {
		testutil.AssertNoError(t, cli.ExecuteWithArgs(t.Context(), []string{}))
	}

	oneRun := []string{"mw-before", "handler", "mw-after", "cleanup"}

	want := make([]string, 0, len(oneRun)*runs)

	for range runs {
		want = append(want, oneRun...)
	}

	assertCallOrder(t, order, want)
}

func TestWithRootCompletion_SetsRootValidArgsFunction(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		opts    []CLIOption
		wantNil bool
	}{
		{name: "set", opts: []CLIOption{WithRootCompletion(rootCompletion())}},
		{name: "not requested", opts: nil, wantNil: true},
		{name: "nil function leaves the root unchanged", opts: []CLIOption{WithRootCompletion(nil)}, wantNil: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			cli, err := NewCLI("myapp", "My app", rootHandlerConfig{}, tt.opts...)
			testutil.AssertNoError(t, err)

			complete := cli.RootCommand().ValidArgsFunction

			if tt.wantNil {
				if complete != nil {
					t.Fatal("root ValidArgsFunction is set, want nil")
				}

				return
			}

			if complete == nil {
				t.Fatal("root ValidArgsFunction is nil, want the WithRootCompletion function")
			}

			got, directive := complete(cli.RootCommand(), nil, "")

			testutil.AssertStringSlicesEqual(t, got, []string{"one"}, "completion candidates")
			testutil.AssertEqual(t, directive, cobra.ShellCompDirectiveNoFileComp)
		})
	}
}

// TestWithRootCompletion_ReachesShellCompletion runs cobra's __complete
// command end to end: the root's candidates and directive are what the shell
// completion script consumes.
func TestWithRootCompletion_ReachesShellCompletion(t *testing.T) {
	t.Parallel()

	fn := rootCompletion()

	var out bytes.Buffer

	cli, err := NewCLI("myapp", "My app", rootHandlerConfig{}, WithRootCompletion(fn))
	testutil.AssertNoError(t, err)

	cli.RootCommand().SetOut(&out)
	cli.RootCommand().SetErr(io.Discard)

	testutil.AssertNoError(t, cli.ExecuteWithArgs(t.Context(), []string{"__complete", ""}))

	// A repeated Execute must not replace or re-wrap the function.
	before := reflect.ValueOf(cli.RootCommand().ValidArgsFunction).Pointer()

	testutil.AssertNoError(t, cli.ExecuteWithArgs(t.Context(), []string{"__complete", ""}))

	if after := reflect.ValueOf(cli.RootCommand().ValidArgsFunction).Pointer(); after != before {
		t.Errorf("root ValidArgsFunction changed across Execute: %d -> %d", before, after)
	}

	lines := strings.Split(strings.TrimSuffix(out.String(), "\n"), "\n")

	found := false

	for _, line := range lines {
		if line == "one" {
			found = true
		}
	}

	if !found {
		t.Errorf("__complete output lacks the root candidate %q: %q", "one", out.String())
	}

	wantDirective := ":" + strconv.Itoa(int(cobra.ShellCompDirectiveNoFileComp))
	testutil.AssertFieldEqString(t, lines[len(lines)-1], wantDirective, "last __complete line (directive)")
}

func TestRootCommand_WithoutRootOptionsKeepsCobraDefaults(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		args    []string
		wantErr string
		wantOut string
	}{
		{name: "no arguments prints help", args: []string{}, wantOut: "Usage:"},
		{name: "positional stays an unknown command", args: []string{"./path"}, wantErr: "unknown command"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var out bytes.Buffer

			cli, err := NewCLI("myapp", "My app", rootHandlerConfig{})
			testutil.AssertNoError(t, err)

			if cli.RootCommand().RunE != nil {
				t.Error("root RunE is set without WithRootHandler")
			}

			if cli.RootCommand().ValidArgsFunction != nil {
				t.Error("root ValidArgsFunction is set without WithRootCompletion")
			}

			if cli.RootCommand().Args != nil {
				t.Error("root Args validator is set without WithRootHandler")
			}

			cli.RootCommand().SetOut(&out)
			cli.RootCommand().SetErr(io.Discard)

			err = cli.ExecuteWithArgs(t.Context(), tt.args)

			if tt.wantErr != "" {
				testutil.AssertErrorContains(t, err, tt.wantErr)

				return
			}

			testutil.AssertNoError(t, err)

			if !strings.Contains(out.String(), tt.wantOut) {
				t.Errorf("output %q does not contain %q", out.String(), tt.wantOut)
			}
		})
	}
}

// TestWithRootOptions_DescribeContractUnchanged pins that neither option is
// visible in the machine contract: the contract has no "runnable" field, so
// a CLI with a root handler and root completion describes itself byte for
// byte like the same CLI without them.
func TestWithRootOptions_DescribeContractUnchanged(t *testing.T) {
	t.Parallel()

	type contractConfig struct {
		Region string `flag:"region" default:"eu" env:"CONTRACT_REGION" help:"Region to deploy to"`
	}

	tests := []struct {
		name string
		opts []CLIOption
	}{
		{
			name: "root handler",
			opts: []CLIOption{
				WithRootHandler(func(context.Context, *contractConfig) error { return nil }),
			},
		},
		{name: "root completion", opts: []CLIOption{WithRootCompletion(rootCompletion())}},
		{
			name: "both",
			opts: []CLIOption{
				WithRootHandler(func(context.Context, *contractConfig) error { return nil }),
				WithRootCompletion(rootCompletion()),
			},
		},
	}

	describe := func(t *testing.T, opts ...CLIOption) string {
		t.Helper()

		cli, err := NewCLI("fixture", "Fixture", contractConfig{}, opts...)
		testutil.AssertNoError(t, err)

		deploy, err := NewCommand(
			"deploy",
			NoFlags{},
			func(_ context.Context, _ *contractConfig, _ NoFlags) error { return nil },
			WithShort("Deploy the service"),
		)
		testutil.AssertNoError(t, err)
		testutil.AssertNoError(t, AddCommand(cli, deploy))

		var buf bytes.Buffer

		testutil.AssertNoError(t, cli.WriteDescription(&buf))

		return buf.String()
	}

	want := describe(t)

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			testutil.AssertEqual(t, describe(t, tt.opts...), want)
		})
	}
}

func TestWithRootHandler_RequiredRootFlagIsValidated(t *testing.T) {
	t.Parallel()

	type requiredConfig struct {
		Token string `flag:"token" required:"true" help:"API token"`
	}

	tests := []struct {
		name        string
		args        []string
		wantErr     error
		wantHandler bool
		wantToken   string
	}{
		{name: "missing flag fails before the handler", args: []string{}, wantErr: ErrRequiredFlag},
		{
			name:        "provided flag reaches the handler",
			args:        []string{"--token", "secret"},
			wantHandler: true,
			wantToken:   "secret",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var (
				handlerCalls int
				seenToken    string
			)

			cli, err := NewCLI("myapp", "My app", requiredConfig{},
				WithRootHandler(func(_ context.Context, cfg *requiredConfig) error {
					handlerCalls++
					seenToken = cfg.Token

					return nil
				}),
			)
			testutil.AssertNoError(t, err)

			cli.RootCommand().SetErr(io.Discard)

			err = cli.ExecuteWithArgs(t.Context(), tt.args)

			if tt.wantErr != nil {
				testutil.AssertErrorIs(t, err, tt.wantErr)
			} else {
				testutil.AssertNoError(t, err)
			}

			wantCalls := 0
			if tt.wantHandler {
				wantCalls = 1
			}

			if handlerCalls != wantCalls {
				t.Errorf("root handler ran %d times, want %d", handlerCalls, wantCalls)
			}

			if tt.wantHandler && seenToken != tt.wantToken {
				t.Errorf("root handler saw token %q, want %q", seenToken, tt.wantToken)
			}
		})
	}
}

func TestWithRootHandler_SubcommandNameStillDispatchesToSubcommand(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		args     []string
		wantRoot int
		wantSub  int
		wantOut  string
	}{
		{name: "subcommand argument runs the subcommand", args: []string{"sub"}, wantSub: 1},
		{name: "other argument runs the root handler", args: []string{"./path"}, wantRoot: 1},
		{name: "no argument runs the root handler", args: []string{}, wantRoot: 1},
		{name: "help flag prints help instead of running the handler", args: []string{"--help"}, wantOut: "Usage:"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var (
				rootCalls int
				out       bytes.Buffer
			)

			cli, err := NewCLI("myapp", "My app", rootHandlerConfig{},
				WithRootHandler(func(_ context.Context, _ *rootHandlerConfig) error {
					rootCalls++

					return nil
				}),
			)
			testutil.AssertNoError(t, err)

			var subCalls int

			testutil.AssertNoError(t, AddCommand(cli, noOpSubCommand(&subCalls)))

			cli.RootCommand().SetOut(&out)
			cli.RootCommand().SetErr(io.Discard)

			testutil.AssertNoError(t, cli.ExecuteWithArgs(t.Context(), tt.args))

			if rootCalls != tt.wantRoot {
				t.Errorf("root handler ran %d times, want %d", rootCalls, tt.wantRoot)
			}

			if subCalls != tt.wantSub {
				t.Errorf("subcommand ran %d times, want %d", subCalls, tt.wantSub)
			}

			if !strings.Contains(out.String(), tt.wantOut) {
				t.Errorf("output %q does not contain %q", out.String(), tt.wantOut)
			}
		})
	}
}

func TestWithRootHandler_NilHandlerFailsConstruction(t *testing.T) {
	t.Parallel()

	cli, err := NewCLI("myapp", "My app", rootHandlerConfig{}, WithRootHandler[rootHandlerConfig](nil))

	testutil.AssertExpectedError(t, err)
	testutil.AssertErrorIs(t, err, ErrMissingHandler)

	if cli != nil {
		t.Errorf("NewCLI returned a CLI %v alongside the error, want nil", cli)
	}

	testutil.AssertErrorContains(t, err, "WithRootHandler")
}

// TestWithRootHandler_TypeMismatchLeavesRootWithoutHandler mirrors the
// sealed-interface contract of the other typed CLI options: a handler whose
// config type is not the CLI's is ignored, never a runtime panic.
func TestWithRootHandler_TypeMismatchLeavesRootWithoutHandler(t *testing.T) {
	t.Parallel()

	type otherConfig struct {
		Other string `default:"x" flag:"other" help:"other"`
	}

	handlerCalled := false

	cli, err := NewCLI("myapp", "My app", rootHandlerConfig{},
		WithRootHandler(func(_ context.Context, _ *otherConfig) error {
			handlerCalled = true

			return nil
		}),
	)
	testutil.AssertNoError(t, err)

	if cli.RootCommand().RunE != nil {
		t.Error("root RunE is set for a handler whose config type does not match the CLI")
	}

	var out bytes.Buffer

	cli.RootCommand().SetOut(&out)
	cli.RootCommand().SetErr(io.Discard)

	testutil.AssertNoError(t, cli.ExecuteWithArgs(t.Context(), []string{}))

	if handlerCalled {
		t.Error("type-mismatched root handler was called")
	}

	if !strings.Contains(out.String(), "Usage:") {
		t.Errorf("root without a matching handler printed %q, want help", out.String())
	}
}
