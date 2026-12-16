package core

import (
	"github.com/samber/do/v2"
	"github.com/spf13/cobra"
)

// HelpTransformFunc transforms a cobra command's help text before execution.
// Optional modules (e.g. cmdguard/glamour) use this hook to render markdown,
// without the core module importing the rendering library.
type HelpTransformFunc func(cmd *cobra.Command)

// --- Non-generic CLI options (operate on cliSpec) ---

// WithHelpTransform registers a function that transforms command help text
// before the CLI executes. Multiple transforms run in registration order.
func WithHelpTransform(fn HelpTransformFunc) CLIOption {
	return func(s *cliSpec) {
		s.helpTransforms = append(s.helpTransforms, fn)
	}
}

// WithCLIVersion sets the version string. The batteries-on root module pipes
// it to the styled executor; core renders it via the version command and the
// describe contract.
func WithCLIVersion(version string) CLIOption {
	return func(s *cliSpec) {
		s.version = version
	}
}

// WithCLICommit sets the git commit hash.
func WithCLICommit(commit string) CLIOption {
	return func(s *cliSpec) {
		s.commit = commit
	}
}

// WithCLILong sets the long description.
func WithCLILong(long string) CLIOption {
	return func(s *cliSpec) {
		s.long = long
	}
}

// WithCLIScope sets a custom DI scope.
func WithCLIScope(scope *Scope) CLIOption {
	return func(s *cliSpec) {
		s.scope = scope
	}
}

// WithSilenceErrors suppresses automatic error printing from cobra.
func WithSilenceErrors() CLIOption {
	return func(s *cliSpec) {
		s.silenceErrors = true
	}
}

// WithSilenceUsage suppresses automatic usage printing on error for the root
// command and all subcommands. This is enabled by default to avoid cobra's
// notorious footgun of dumping full usage text on every error. This option
// exists to make the intent explicit.
func WithSilenceUsage() CLIOption {
	return func(s *cliSpec) {
		s.silenceUsage = true
	}
}

// WithoutSilenceUsage re-enables cobra's default behavior of printing usage
// text on error. Use this when you want usage-on-error for debugging or when
// your users expect to see usage hints when commands fail.
func WithoutSilenceUsage() CLIOption {
	return func(s *cliSpec) {
		s.silenceUsage = false
	}
}

// The fang options live in the batteries-on root module (WithFang,
// WithFangOptions, WithFangErrorHandler, WithFangColorScheme); the core
// module's execution dispatch is [WithExecutor].

// WithExecutor registers the executor that replaces plain cobra execution
// (e.g. the root module's styled fang executor). A nil executor restores
// plain cobra execution.
func WithExecutor(e Executor) CLIOption {
	return func(s *cliSpec) {
		s.executor = e
	}
}

// WithExecOption registers a mutation applied to the [ExecutorPlan] just
// before execution. Options accumulate in registration order and re-run on
// every Execute, so they always observe the live spec-derived plan.
func WithExecOption(o ExecOption) CLIOption {
	return func(s *cliSpec) {
		s.execOpts = append(s.execOpts, o)
	}
}

// WithoutErrorHints disables the actionable hint line printed under errors
// (both the styled error view and the plain cobra path). Machine-readable
// output formats keep the hint in the JSON error envelope either way.
func WithoutErrorHints() CLIOption {
	return func(s *cliSpec) {
		s.errorHints = false
	}
}

// WithErrorHints re-enables the actionable hint line (core default on).
func WithErrorHints() CLIOption {
	return func(s *cliSpec) {
		s.errorHints = true
	}
}

// WithBatteries turns on the production defaults every serious CLI needs:
// strict command validation (every command must carry WithShort), strict
// config-file keys (a typo fails instead of silently doing nothing), signal
// handling with graceful DI shutdown, actionable error hints, the JSON
// describe contract, and auto-registered version (when WithCLIVersion is set)
// and doctor commands. Consumer-defined commands with those names win.
//
// v5 makes this bundle the default; WithBatteries stays as an explicit
// reinforcement and re-enables the bundle after any Without* opt-out.
// Passing WithDraconianValidation after WithBatteries raises validation
// further.
func WithBatteries() CLIOption {
	return func(s *cliSpec) {
		s.batteries = true
		s.validationMode = Strict
		s.signalHandling = true
		s.gracefulShutdown = true
		s.errorHints = true
		s.strictConfigKeys = true
	}
}

// WithoutBatteries reverts to the v4-era defaults: lenient validation, no
// signal handling or DI shutdown, lenient config-file keys. Error hints stay
// on (their own opt-out is WithoutErrorHints). Individual opt-outs
// (WithoutStrictValidation, WithoutSignalHandling, WithoutStrictConfigKeys)
// keep the rest of the bundle.
func WithoutBatteries() CLIOption {
	return func(s *cliSpec) {
		s.batteries = false
		s.validationMode = Lenient
		s.signalHandling = false
		s.gracefulShutdown = false
		s.strictConfigKeys = false
	}
}

// The fang color-scheme option lives in the batteries-on root module
// (WithFangColorScheme); core has no styling dependency.

// WithGroup registers a command group on the root command.
// Groups organize commands in help output under titled sections.
func WithGroup(groupID, title string) CLIOption { //brandid-lint:ignore(BD003) help-section label, not an entity ID
	return func(s *cliSpec) {
		s.groups = append(s.groups, cobraGroup{id: groupID, title: title})
	}
}

// WithEnvPrefix sets a prefix for environment variable lookups.
func WithEnvPrefix(prefix string) CLIOption {
	return func(s *cliSpec) {
		s.envPrefix = prefix
	}
}

// WithSignalHandling adds automatic context cancellation on SIGINT/SIGTERM.
// On by default in v5; WithoutSignalHandling opts out.
func WithSignalHandling() CLIOption {
	return func(s *cliSpec) {
		s.signalHandling = true
	}
}

// WithoutSignalHandling disables the SIGINT/SIGTERM context cancellation and,
// with it, graceful DI shutdown.
func WithoutSignalHandling() CLIOption {
	return func(s *cliSpec) {
		s.signalHandling = false
		s.gracefulShutdown = false
	}
}

// WithStrictValidation enables strict command validation. On by default in
// v5; WithoutStrictValidation opts out.
func WithStrictValidation() CLIOption {
	return func(s *cliSpec) {
		s.validationMode = Strict
	}
}

// WithoutStrictValidation reverts to lenient command validation (name and
// handler only).
func WithoutStrictValidation() CLIOption {
	return func(s *cliSpec) {
		s.validationMode = Lenient
	}
}

// WithGracefulShutdown enables graceful DI shutdown on SIGINT/SIGTERM.
// On by default in v5 (implied by the default signal handling).
func WithGracefulShutdown() CLIOption {
	return func(s *cliSpec) {
		s.signalHandling = true
		s.gracefulShutdown = true
	}
}

// WithoutGracefulShutdown keeps SIGINT/SIGTERM context cancellation but skips
// DI service shutdown.
func WithoutGracefulShutdown() CLIOption {
	return func(s *cliSpec) {
		s.gracefulShutdown = false
	}
}

// WithDILogging enables internal logging for the DI container.
func WithDILogging(logf func(format string, args ...any)) CLIOption {
	return func(s *cliSpec) {
		s.diLogf = logf
	}
}

// WithInjectorHooks registers hooks merged into the DI injector options at
// scope construction. The batteries-on root module uses this to wire the
// samber-do-auditlog plugin without core importing it.
func WithInjectorHooks(hooks ...func(*do.InjectorOpts)) CLIOption {
	return func(s *cliSpec) {
		s.injectorHooks = append(s.injectorHooks, hooks...)
	}
}

// WithDIExtension stores an opaque extension object on the CLI. Core never
// reads it; wrapper modules use it to keep their plugin references reachable
// from the CLI accessors (e.g. the audit log plugin).
func WithDIExtension(extension any) CLIOption {
	return func(s *cliSpec) {
		s.diExtension = extension
	}
}

// WithOnError registers a callback invoked when Execute returns a non-nil error,
// before the error is returned to the caller. Use this for structured logging
// (e.g. slog for journald/Loki), metrics, or audit trails at the CLI boundary.
//
// The callback receives the raw execution error (before the "failed to execute
// CLI" wrapper). It is called at most once per Execute call.
//
//	cli, _ := v5.NewCLI[AppConfig]("myapp", "My app", AppConfig{},
//	    v5.WithOnError(func(err error) {
//	        slog.Error("command failed", "err", err)
//	    }),
//	)
func WithOnError(fn func(error)) CLIOption {
	return func(s *cliSpec) {
		s.onError = fn
	}
}

// WithDraconianValidation enables draconian command validation.
func WithDraconianValidation() CLIOption {
	return func(s *cliSpec) {
		s.validationMode = Draconian
	}
}

// WithoutDescribeCommand disables the hidden "describe" command that prints
// the CLI's machine-readable JSON contract. The contract stays available
// programmatically via Describe and WriteDescription.
//
// The describe command is registered by default because it is the cheapest way
// to make a CLI usable by AI agents and tooling without scraping help text. A
// consumer-defined command named "describe" always wins over the built-in one.
func WithoutDescribeCommand() CLIOption {
	return func(s *cliSpec) {
		s.noDescribeCmd = true
	}
}

// The audit-log option lives in the batteries-on root module
// (WithAuditLog over samber-do-auditlog); core has no audit dependency.

// WithOutputFormatName sets the default output format for structured output
// by name. Invalid names fail at CLI construction with [ErrUnsupportedFormat].
// The root module's WithOutputFormat wraps this with go-output's typed Format.
func WithOutputFormatName(name string) CLIOption {
	return func(s *cliSpec) {
		format, err := ParseOutputFormat(name)
		if err != nil {
			s.pluginErr = err

			return
		}

		s.outputFormat = format
	}
}

// WithConfigFileLoader sets a custom config file loader and paths. The
// batteries-on root module ships WithConfigFile, which supplies the
// multi-format KoanfLoader automatically; core has no config parser dep.
func WithConfigFileLoader(loader ConfigFileLoader, paths ...string) CLIOption {
	return func(s *cliSpec) {
		s.configLoader = loader
		s.configFilePaths = paths
	}
}

// WithStrictConfigKeys makes a config file that contains a key no field of the
// config struct accepts fail the load with [ErrConfigUnknownKey], naming the
// key and the file. Without it, a typo is silently ignored and the application
// runs on defaults, which is the hardest configuration failure to diagnose.
//
// A key is accepted when it matches a struct field name, a json tag, or a flag
// name, ignoring case and separators ("log-level", "log_level", and "LogLevel"
// all address the same field).
//
// The check is opt-in for v4 because a config file shared with other tools, or
// written for a newer version, may legitimately carry extra keys.
// [WithBatteries] turns it on, and v5 makes it the default. Custom loaders that
// do not implement [StrictConfigKeyLoader] are unaffected.
func WithStrictConfigKeys() CLIOption {
	return func(s *cliSpec) {
		s.strictConfigKeys = true
	}
}

// WithoutStrictConfigKeys reverts to lenient config-file loading: unknown keys
// are silently ignored.
func WithoutStrictConfigKeys() CLIOption {
	return func(s *cliSpec) {
		s.strictConfigKeys = false
	}
}

// WithConfigExplainCommand registers a hidden "config explain" command that
// prints how every flag's effective value was decided: the flag, the
// environment variable, the config file, or the declared default.
//
// It is opt-in rather than part of [WithBatteries] because it prints resolved
// values, which may be sensitive even when they are not tagged secret:"true".
// Tags marked secret:"true" are always redacted.
func WithConfigExplainCommand() CLIOption {
	return func(s *cliSpec) {
		s.configExplainCmd = true
	}
}

// --- Generic CLI options (return non-generic CLIOption via sealed interface) ---

// WithConfigValidation adds a validation function that runs after root flag
// parsing but before any command handler.
func WithConfigValidation[T any](validate func(*T) error) CLIOption {
	return func(s *cliSpec) {
		s.configValidate = &typedConfigValidator[T]{fn: validate}
	}
}

// WithMiddleware adds middleware that wraps every command handler.
func WithMiddleware[T any](mw ...Middleware[T]) CLIOption {
	return func(s *cliSpec) {
		if existing, ok := s.middleware.(*typedMiddlewareList[T]); ok {
			existing.mws = append(existing.mws, mw...)
		} else {
			s.middleware = &typedMiddlewareList[T]{mws: mw}
		}
	}
}

// WithContextMiddleware adds context-aware middleware that wraps every command
// handler. Context middleware run outside plain middleware (see
// [ContextMiddleware]); the context they pass to next reaches plain middleware
// and handlers, enabling timeout/cancellation middleware such as
// [TimeoutMiddleware]. Wire via NewCLI[T](..., WithContextMiddleware[T](...)).
func WithContextMiddleware[T any](mw ...ContextMiddleware[T]) CLIOption {
	return func(s *cliSpec) {
		if existing, ok := s.ctxMiddleware.(*typedContextMiddlewareList[T]); ok {
			existing.mws = append(existing.mws, mw...)
		} else {
			s.ctxMiddleware = &typedContextMiddlewareList[T]{mws: mw}
		}
	}
}

// WithPostFlagParse adds hooks that run after flag parsing and config
// validation but before any command handler.
func WithPostFlagParse[T any](fns ...func(cmd *cobra.Command, cfg *T) error) CLIOption {
	return func(s *cliSpec) {
		if existing, ok := s.postFlagParse.(*typedPostFlagParseList[T]); ok {
			existing.fns = append(existing.fns, fns...)
		} else {
			s.postFlagParse = &typedPostFlagParseList[T]{fns: fns}
		}
	}
}

// WithCleanup registers hooks that run after a command's RunE completes,
// including when RunE returns an error.
func WithCleanup[T any](fns ...func(cmd *cobra.Command, cfg *T, runErr error) error) CLIOption {
	return func(s *cliSpec) {
		if existing, ok := s.cleanupHooks.(*typedCleanupHookList[T]); ok {
			existing.fns = append(existing.fns, fns...)
		} else {
			s.cleanupHooks = &typedCleanupHookList[T]{fns: fns}
		}
	}
}

// WithOptions composes options into one, applying them in order. Wrapper
// modules use it to bundle a core-level option with their own ExecOption
// registrations in a single CLIOption.
func WithOptions(opts ...CLIOption) CLIOption {
	return func(s *cliSpec) {
		for _, opt := range opts {
			opt(s)
		}
	}
}
