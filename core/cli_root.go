package core

import (
	"context"
	"errors"
	"fmt"

	"github.com/spf13/cobra"
)

// rootHandler is a sealed interface for the typed root handler in the
// non-generic cliSpec. Only typedRootHandler[T] (constructed by
// WithRootHandler) can satisfy it; a handler whose T does not match the
// CLI's T yields nothing on extraction, never a runtime panic.
type rootHandler interface {
	isRootHandler()
}

// typedRootHandler wraps the root handler function for storage in cliSpec.
type typedRootHandler[T any] struct {
	fn func(ctx context.Context, cfg *T) error
}

func (*typedRootHandler[T]) isRootHandler() {}

// WithRootHandler sets the handler the root command runs when the CLI itself
// is invoked without a subcommand, for CLIs where the root is the tool
// (myapp ./path rather than myapp scan ./path).
//
// The root then runs exactly like a registered command's run phase: the
// [WithMiddleware] chain wraps the handler, [WithContextMiddleware] wraps
// that chain, [WithCleanup] hooks fire around it, required root flags are
// validated before it, and middleware see [CommandMetadata] carrying the CLI
// name, the root's command path and [PhaseRun]. cfg is the resolved config;
// positional arguments come from [ArgsFromContext].
//
// An argument that names a subcommand is dispatched to that subcommand; every
// other argument is a positional argument of the root. A nil handler fails
// CLI construction with [ErrMissingHandler].
func WithRootHandler[T any](fn func(ctx context.Context, cfg *T) error) CLIOption {
	return func(s *cliSpec) {
		if fn == nil {
			s.pluginErr = errors.Join(s.pluginErr, fmt.Errorf(
				"%w: WithRootHandler requires a handler for the root command",
				ErrMissingHandler,
			))

			return
		}

		s.rootHandler = &typedRootHandler[T]{fn: fn}
	}
}

// WithRootCompletion sets the shell completion function for the root
// command's positional arguments. [WithCompletion] is a command option that
// only reaches registered subcommands, so without this option the root has
// no completion function. A nil fn leaves the root unchanged.
func WithRootCompletion(fn CompletionFunc) CLIOption {
	return func(s *cliSpec) {
		s.rootCompletionFn = fn
	}
}

// wireRootCommand installs the root completion function and the root handler
// chain. NewCLI calls it once, after every option is applied, so the
// Execute-time cleanup wrap lands outside the chained root handler and a
// repeated Execute never wraps the handler a second time.
func (cli *CLI[T]) wireRootCommand() {
	if cli.spec.rootCompletionFn != nil {
		cli.rootCmd.ValidArgsFunction = cli.spec.rootCompletionFn
	}

	cli.wireRootHandler()
}

// wireRootHandler gives the root command a RunE that runs the root handler
// through the same middleware chain a registered command's run phase gets.
func (cli *CLI[T]) wireRootHandler() {
	if cli.rootHandlerWired || cli.rootCmd.RunE != nil {
		return
	}

	handler, ok := cli.spec.rootHandler.(*typedRootHandler[T])
	if !ok || handler == nil || handler.fn == nil {
		return
	}

	cli.rootHandlerWired = true

	// Cobra's default validator rejects every positional argument of a root
	// command that has subcommands ("unknown command"), and the root normally
	// gains some (describe, completion, help). A root that is itself the tool
	// takes positionals as its arguments instead; cobra still dispatches a
	// positional that names a subcommand to that subcommand.
	if cli.rootCmd.Args == nil {
		cli.rootCmd.Args = cobra.ArbitraryArgs
	}

	fn := handler.fn

	wireHandlerWithMiddleware(handlerConfig[T, NoFlags]{
		target: &cli.rootCmd.RunE,
		handler: func(ctx context.Context, cfg *T, _ NoFlags) error {
			return fn(ctx, cfg)
		},
		config:             cli.config,
		flags:              NoFlags{},
		phase:              "root command " + cli.spec.name,
		info:               CommandMetadata{Name: cli.spec.name, Phase: PhaseRun, HasRunE: true},
		middlewares:        cli.extractMiddleware(),
		contextMiddlewares: cli.extractContextMiddleware(),
	})
}
