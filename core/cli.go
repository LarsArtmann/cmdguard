package core

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"

	"github.com/samber/do/v2"
	"github.com/spf13/cobra"
)

// cliSpec holds all non-generic CLI configuration. Typed hooks (config
// validation, middleware, post-flag-parse, cleanup) are stored behind sealed
// interfaces, preserving type safety without genericizing the option type.
type cliSpec struct {
	name             string
	short            string
	long             string
	version          string
	commit           string
	scope            *Scope
	executor         Executor
	execOpts         []ExecOption
	envPrefix        string
	signalHandling   bool
	silenceErrors    bool
	silenceUsage     bool
	outputFormat     OutputFormat
	validationMode   ValidationMode
	configValidate   configValidator
	middleware       middlewareList
	ctxMiddleware    middlewareList
	postFlagParse    postFlagParseList
	cleanupHooks     cleanupHookList
	configFilePaths  []string
	configLoader     ConfigFileLoader
	strictConfigKeys bool
	helpTransforms   []HelpTransformFunc
	groups           []cobraGroup
	gracefulShutdown bool
	diLogf           func(string, ...any)
	injectorHooks    []func(*do.InjectorOpts)
	diExtension      any
	onError          func(error)
	noDescribeCmd    bool
	configExplainCmd bool
	batteries        bool
	errorHints       bool
	customErrorView  bool
	pluginErr        error
	exitPolicy       ExitCodePolicy
	// rootHandler holds the typed root handler set by WithRootHandler; nil
	// leaves the root command without a RunE (it prints help).
	rootHandler rootHandler
	// rootCompletionFn is the root command's ValidArgsFunction, set by
	// WithRootCompletion. Nil leaves the root without one.
	rootCompletionFn CompletionFunc
}

type cobraGroup struct {
	id    string //brandid-lint:ignore(BD003) cobra.Group.ID interop: help-section label, not an entity ID
	title string
}

// Sealed interfaces for typed CLI hooks — the unexported methods prevent
// external implementations, ensuring type safety through the non-generic
// CLIOption.

type configValidator interface {
	isConfigValidator()
}

type typedConfigValidator[T any] struct {
	fn func(*T) error
}

func (*typedConfigValidator[T]) isConfigValidator() {}

type middlewareList interface {
	isMiddlewareList()
}

type typedMiddlewareList[T any] struct {
	mws []Middleware[T]
}

func (*typedMiddlewareList[T]) isMiddlewareList() {}

type typedContextMiddlewareList[T any] struct {
	mws []ContextMiddleware[T]
}

func (*typedContextMiddlewareList[T]) isMiddlewareList() {}

type postFlagParseList interface {
	isPostFlagParseList()
}

type typedPostFlagParseList[T any] struct {
	fns []func(*cobra.Command, *T) error
}

func (*typedPostFlagParseList[T]) isPostFlagParseList() {}

type cleanupHookList interface {
	isCleanupHookList()
}

type typedCleanupHookList[T any] struct {
	fns []func(*cobra.Command, *T, error) error
}

func (*typedCleanupHookList[T]) isCleanupHookList() {}

// CLIOption configures a CLI. Non-generic — no type parameters needed on
// most options. Generic-returning options (WithConfigValidation, WithMiddleware,
// WithPostFlagParse, WithCleanup) use sealed interfaces internally.
type CLIOption func(*cliSpec)

// Executor replaces plain cobra execution for a CLI run. The core module
// never imports a styling library; the batteries-on root module registers a
// styled executor (fang) through [WithExecutor]. A nil executor falls back
// to cobra's ExecuteContext.
type Executor func(ctx context.Context, cmd *cobra.Command, plan ExecutorPlan) error

// ExecutorPlan carries the execution state an executor may need. Core fills
// it from the live spec at Execute time — never at construction — so options
// applied after the executor option are still visible. Bag holds opaque
// extension state owned by the wrapper module (e.g. accumulated fang
// options); core never reads it.
type ExecutorPlan struct {
	Version         string
	Commit          string
	SilentErrors    bool
	ErrorHints      bool
	CustomErrorView bool
	Bag             map[any]any
}

// ExecOption mutates the ExecutorPlan just before execution. Wrapper-module
// options (WithFangOptions, WithFangErrorHandler, ...) express themselves as
// ExecOptions so they can accumulate state without the core module knowing
// their types.
type ExecOption func(*ExecutorPlan)

// CLI provides type-safe CLI construction with a single type parameter.
// T is the application config type. Commands can have any flags type.
type CLI[T any] struct {
	spec           cliSpec
	defaults       T
	config         *T
	pristineConfig *T
	rootCmd        *cobra.Command
	registry       *FlagRegistry
	registeredCmds map[string]struct{}
	flowCtx        *BranchingFlowContext
	noColorFlag    *bool
	cleanupWired   bool
	describeWired  bool
	// execCtx holds the context of the CURRENT Execute call. Cobra subcommand
	// contexts persist across executions (PersistentPreRunE's SetContext
	// shadows the root ctx), so every run must derive from this, not from
	// a stale per-command ctx.
	execCtx context.Context //nolint:containedctx // lives exactly one Execute call; fixes stale-subcommand-ctx across repeated ExecuteWithArgs
	// execSignal is the signal (SIGINT/SIGTERM) that cancelled the CURRENT
	// Execute call, or nil. It is per-run state, reset at the start of every
	// Execute, and guarded because the signal watcher goroutine writes it.
	sigMu      sync.Mutex
	execSignal os.Signal
	// configExplainWired guards idempotent registration of the config command.
	configExplainWired bool
	// rootHandlerWired guards against wrapping the root handler chain a
	// second time (see wireRootHandler).
	rootHandlerWired bool
	// execPlan is the plan handed to the executor of the CURRENT Execute call.
	// It is rebuilt from the live spec on every run, mirroring flowCtx.
	execPlan ExecutorPlan
	// configSetFields holds the struct field names the config file supplied.
	// It is the only surviving evidence of that origin: loading rewrites the
	// tag defaults so config values act as defaults, which erases the
	// distinction between a declared default and a file value.
	configSetFields map[string]struct{}
	// configFilePath is the file that was actually loaded, empty when none was.
	configFilePath string
	// flagErrorHook is the root FlagErrorFunc cmdguard installed at
	// construction. The pre-Execute reconciliation recognizes it by code
	// pointer, so it never wraps cmdguard's own hook a second time.
	flagErrorHook func(*cobra.Command, error) error
}

// NewCLI creates a new CLI application with typed config.
// Returns an error if initialization fails (never panics).
// T is the application config type.
//
// Type parameter T must be specified explicitly; CLIOptions do not need
// type parameters:
//
//	cli, err := cmdguard.NewCLI[AppConfig]("myapp", "My app", AppConfig{},
//	    cmdguard.WithCLIVersion("1.0.0"),
//	    cmdguard.WithEnvPrefix("MYAPP_"),
//	    cmdguard.WithStrictValidation(),
//	)
func NewCLI[T any](name, short string, defaults T, opts ...CLIOption) (*CLI[T], error) {
	err := validateName(name)
	if err != nil {
		return nil, fmt.Errorf("short=%q: creating CLI %q: %w", short, name, err)
	}

	spec := cliSpec{
		name:             name,
		short:            short,
		silenceUsage:     true,
		errorHints:       true,
		batteries:        true,
		validationMode:   Strict,
		signalHandling:   true,
		gracefulShutdown: true,
		strictConfigKeys: true,
	}

	for _, opt := range opts {
		opt(&spec)
	}

	if spec.pluginErr != nil {
		return nil, fmt.Errorf("short=%q, creating CLI %q: %w", short, name, spec.pluginErr)
	}

	cli := &CLI[T]{
		spec:           spec,
		defaults:       defaults,
		rootCmd:        &cobra.Command{Use: name, Short: short},
		registeredCmds: make(map[string]struct{}),
		noColorFlag:    new(bool),
	}

	// Apply command groups
	for _, g := range spec.groups {
		cli.rootCmd.AddGroup(&cobra.Group{ID: g.id, Title: g.title})
	}

	// Apply version and long description
	if spec.version != "" {
		cli.rootCmd.Version = spec.version
	}

	if spec.long != "" {
		cli.rootCmd.Long = spec.long
	}

	// Apply silence settings
	if spec.silenceErrors {
		cli.rootCmd.SilenceErrors = true
	}

	cli.rootCmd.SilenceUsage = spec.silenceUsage

	err = cli.initialize(defaults)
	if err != nil {
		return nil, fmt.Errorf("short=%q, initializing CLI %q: %w", short, name, err)
	}

	// Install the root handler chain now, before any Execute, so cleanup
	// hooks (wrapped at Execute time) run outside it.
	cli.wireRootCommand()

	return cli, nil
}

func (cli *CLI[T]) initialize(defaults T) error {
	cli.ensureScope()

	cfg := defaults

	//samber-linter:allow hw-5 resolved config value is inert data; doctor checks DI services, not the config struct
	err := ProvideValue(cli.spec.scope, &cfg)
	if err != nil {
		return fmt.Errorf("%w: registering config type=%T: %w", ErrServiceRegistration, cfg, err)
	}

	cli.config = &cfg

	registry, err := NewFlagRegistry(cli.config)
	if err != nil {
		return fmt.Errorf(
			"%w: creating flag registry for config=%T: %w",
			ErrServiceRegistration,
			cli.config,
			err,
		)
	}

	//samber-linter:allow hw-5 flag registry is a parser artifact with no runtime resources; nothing to health-check
	err = ProvideValue(cli.spec.scope, registry)
	if err != nil {
		return fmt.Errorf(
			"%w: registering flag registry for %T: %w",
			ErrServiceRegistration,
			defaults,
			err,
		)
	}

	cli.registry = registry

	setFields, configPath, err := cli.loadConfigFileOrSkip()
	if err != nil {
		return fmt.Errorf("%w: loading config file: %w", ErrConfigFileLoad, err)
	}

	cli.configFilePath = configPath
	cli.configSetFields = make(map[string]struct{}, len(setFields))

	for _, field := range setFields {
		cli.configSetFields[field] = struct{}{}
	}

	if len(setFields) > 0 {
		registry.updateTagDefaultsFromConfig(cli.config, setFields)
	}

	if cli.spec.envPrefix != "" {
		registry.SetEnvPrefix(cli.spec.envPrefix)
	}

	cli.initOutputFlag()
	cli.initNoColorFlag()

	cli.rootCmd.SilenceUsage = cli.spec.silenceUsage

	err = registry.RegisterScopedFlags(cli.rootCmd)
	if err != nil {
		return fmt.Errorf(
			"%w: registering global flags for %T: %w",
			ErrFlagParseFailed,
			defaults,
			err,
		)
	}

	err = attachFlagMetadata(cli.rootCmd, registry)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrFlagParseFailed, err)
	}

	cli.setupPersistentPreRun()
	cli.setupFlagErrorHook()

	// Snapshot the constructor state (defaults plus config-file overlay) so
	// every Execute can start from it; parses mutate cli.config in place.
	cli.pristineConfig = deepCopy(cli.config)

	return nil
}

func (cli *CLI[T]) ensureScope() {
	if cli.spec.scope != nil {
		return
	}

	opts := cli.buildInjectorOpts()

	if opts != nil {
		cli.spec.scope = NewScopeWithOpts(cli.spec.name, opts)
	} else {
		cli.spec.scope = NewScope(cli.spec.name)
	}
}

func (cli *CLI[T]) setupPersistentPreRun() {
	registry := cli.registry
	s := &cli.spec

	cli.rootCmd.PersistentPreRunE = func(c *cobra.Command, _ []string) error {
		err := registry.ParseFlags(c, cli.config)
		if err != nil {
			return flagParseErrorf(err, "parsing global flags")
		}

		if !skipsFlagValidation(c.Name()) {
			err = registry.ValidateFlags(c)
			if err != nil {
				return err
			}
		}

		base := c.Context()
		if cli.execCtx != nil {
			base = cli.execCtx
		}

		c.SetContext(context.WithValue(base, configKey, cli.config))

		if cv, ok := s.configValidate.(*typedConfigValidator[T]); ok && cv != nil {
			err := cv.fn(cli.config)
			if err != nil {
				return fmt.Errorf("%w: %w", ErrConfigValidation, err)
			}
		}

		if pfpl, ok := s.postFlagParse.(*typedPostFlagParseList[T]); ok && pfpl != nil {
			for _, fn := range pfpl.fns {
				err := fn(c, cli.config)
				if err != nil {
					return fmt.Errorf("post-flag-parse hook: %w", err)
				}
			}
		}

		return cli.parseOutputFlag(c)
	}
}

// buildInjectorOpts merges DI logging and injector hooks (e.g. audit log)
// into a single InjectorOpts.
func (cli *CLI[T]) buildInjectorOpts() *do.InjectorOpts {
	s := &cli.spec
	if s.diLogf == nil && len(s.injectorHooks) == 0 {
		return nil
	}

	opts := &do.InjectorOpts{}

	if s.diLogf != nil {
		opts.Logf = s.diLogf
	}

	for _, hook := range s.injectorHooks {
		hook(opts)
	}

	return opts
}

// AddCommand adds a subcommand to the CLI with any flags type.
func AddCommand[T, F any](cli *CLI[T], cmd Command[T, F]) error {
	cobraCmd, err := prepareCommand(cli, cmd)
	if err != nil {
		return err
	}

	cli.attachCommand(cobraCmd)

	return nil
}

// AddableCommand is a command that can be registered on a CLI[T]. Command[T, F]
// implements it for every flags type F; the unexported method seals the
// interface so only cmdguard commands can be added while T stays type-checked.
type AddableCommand[T any] interface {
	prepareFor(cli *CLI[T]) (*cobra.Command, error)
}

// prepareFor lets a Command[T, F] satisfy AddableCommand[T] for any F.
func (c Command[T, F]) prepareFor(cli *CLI[T]) (*cobra.Command, error) {
	return prepareCommand(cli, c)
}

// AddCommands registers every command in one call and returns the first error.
// It collapses the per-command `if err != nil { return err }` ladder into a
// single check, which is where most of a cmdguard app's boilerplate lives.
//
// Registration is atomic: every command is validated and converted before any
// is attached, so a failed batch leaves the CLI exactly as it was.
//
//	cli, err := cmdguard.NewCLI[AppConfig]("app", "App", AppConfig{})
//	...
//	err = cmdguard.AddCommands(cli, listCmd, addCmd, doneCmd)
func AddCommands[T any](cli *CLI[T], cmds ...AddableCommand[T]) error {
	prepared := make([]*cobra.Command, 0, len(cmds))
	seen := make(map[string]struct{}, len(cmds))

	for _, cmd := range cmds {
		if cmd == nil {
			return fmt.Errorf("%w: nil command in AddCommands", ErrInvalidCommand)
		}

		cobraCmd, err := cmd.prepareFor(cli)
		if err != nil {
			return err
		}

		name := cobraCmd.Name()
		if _, duplicate := seen[name]; duplicate {
			return fmt.Errorf(
				"%w: command %q appears twice in this AddCommands call",
				ErrDuplicateCommand,
				name,
			)
		}

		seen[name] = struct{}{}

		prepared = append(prepared, cobraCmd)
	}

	for _, cobraCmd := range prepared {
		cli.attachCommand(cobraCmd)
	}

	return nil
}

// prepareCommand validates cmd and converts it to a cobra command without
// mutating the CLI. Separating preparation from attachment is what makes
// AddCommands atomic.
func prepareCommand[T, F any](cli *CLI[T], cmd Command[T, F]) (*cobra.Command, error) {
	name := commandName(cmd.spec.use)

	if _, exists := cli.registeredCmds[name]; exists {
		return nil, fmt.Errorf("%w: command %q already exists", ErrDuplicateCommand, name)
	}

	err := cmd.validate(cli.spec.validationMode)
	if err != nil {
		return nil, fmt.Errorf("validating command %q on CLI %q: %w", cmd.spec.use, cli.spec.name, err)
	}

	cobraCmd, err := cliToCobraCommand(
		cli.config, cmd,
		cli.extractMiddleware(), cli.extractContextMiddleware(), cli.spec.envPrefix,
	)
	if err != nil {
		return nil, fmt.Errorf("converting command %q for CLI %q: %w", cmd.spec.use, cli.spec.name, err)
	}

	// Propagate CLI-level silence-usage to subcommands.
	cobraCmd.SilenceUsage = cli.spec.silenceUsage

	return cobraCmd, nil
}

// attachCommand records and adds a prepared cobra command. Registration keys on
// the cobra command name (not the raw Use string), so "list [path]" and "list"
// are correctly detected as duplicates.
func (cli *CLI[T]) attachCommand(cobraCmd *cobra.Command) {
	cli.registeredCmds[cobraCmd.Name()] = struct{}{}
	cli.rootCmd.AddCommand(cobraCmd)
}

// commandName extracts the command name from a cobra Use line, mirroring
// cobra.Command.Name (everything before the first space).
func commandName(use string) string {
	name, _, _ := strings.Cut(use, " ")

	return name
}

// extractMiddleware safely extracts the typed middleware from the sealed interface.
func (cli *CLI[T]) extractMiddleware() []Middleware[T] {
	if ml, ok := cli.spec.middleware.(*typedMiddlewareList[T]); ok {
		return ml.mws
	}

	return nil
}

// extractContextMiddleware safely extracts the typed context middleware from
// the sealed interface.
func (cli *CLI[T]) extractContextMiddleware() []ContextMiddleware[T] {
	if ml, ok := cli.spec.ctxMiddleware.(*typedContextMiddlewareList[T]); ok {
		return ml.mws
	}

	return nil
}

// extractCleanupHooks safely extracts typed cleanup hooks from the sealed interface.
func (cli *CLI[T]) extractCleanupHooks() []func(*cobra.Command, *T, error) error {
	if cl, ok := cli.spec.cleanupHooks.(*typedCleanupHookList[T]); ok {
		return cl.fns
	}

	return nil
}

// applyHelpTransforms runs the registered help transforms over the live
// command tree, styling it for the terminal. The pristine snapshot is taken
// first and the live fields are then reset to it, so a repeated Execute
// re-styles the original text instead of stacking a second layer of styling
// on top of the first: terminal help is byte-identical on every Execute of
// the same CLI. A CLI without transforms keeps its live fields untouched.
func (cli *CLI[T]) applyHelpTransforms() {
	stashPristineHelpText(cli.rootCmd)

	if len(cli.spec.helpTransforms) == 0 {
		return
	}

	restorePristineHelpText(cli.rootCmd)

	for _, fn := range cli.spec.helpTransforms {
		fn(cli.rootCmd)
	}
}

func (cli *CLI[T]) initNoColorFlag() {
	cli.rootCmd.PersistentFlags().BoolVar(cli.noColorFlag, "no-color", false,
		"Disable colored output (also respected via NO_COLOR env var)")
}

func (cli *CLI[T]) applyNoColorIfSet() func() {
	if cli.spec.executor == nil || cli.noColorFlag == nil || !*cli.noColorFlag {
		return func() {}
	}

	previousValue, previousSet := os.LookupEnv("NO_COLOR")
	_ = os.Setenv("NO_COLOR", "1")

	return func() {
		if previousSet {
			_ = os.Setenv("NO_COLOR", previousValue)
		} else {
			_ = os.Unsetenv("NO_COLOR")
		}
	}
}

func (cli *CLI[T]) applyCleanupHooks() {
	hooks := cli.extractCleanupHooks()
	if len(hooks) == 0 || cli.cleanupWired {
		return
	}

	cli.cleanupWired = true

	var wrap func(cmd *cobra.Command)

	wrap = func(cmd *cobra.Command) {
		if cmd.RunE != nil {
			original := cmd.RunE
			cmd.RunE = func(c *cobra.Command, args []string) error {
				runErr := original(c, args)

				cfg, _ := ConfigFromContext[T](c.Context())

				var cleanupErrs []error

				for _, fn := range hooks {
					cerr := fn(c, cfg, runErr)
					if cerr != nil {
						cleanupErrs = append(cleanupErrs, fmt.Errorf("cleanup hook: %w", cerr))
					}
				}

				if runErr != nil {
					if len(cleanupErrs) == 0 {
						return runErr
					}

					return errors.Join(append([]error{runErr}, cleanupErrs...)...)
				}

				return errors.Join(cleanupErrs...)
			}
		}

		for _, sub := range cmd.Commands() {
			wrap(sub)
		}
	}

	wrap(cli.rootCmd)
}

// Execute runs the CLI application.
func (cli *CLI[T]) Execute(ctx context.Context) error {
	cli.resetFlagStateForReuse()
	cli.rememberSignal(nil)

	// Rebuild the flow context per execution: the previous execution's
	// context is dead (its NotifyContext cancel ran), so a cached flowCtx
	// would propagate a cancelled context into every later run.
	cli.flowCtx = nil

	err := cli.ensureDescribeCommand() //nolint:contextcheck // c.Context() is set only during cobra execution
	if err != nil {
		return err
	}

	err = cli.ensureBatteryCommands() //nolint:contextcheck // handlers read c.Context(), set only during cobra execution
	if err != nil {
		return err
	}

	err = cli.ensureConfigExplainCommand() //nolint:contextcheck // handler reads the CLI config, not a request context
	if err != nil {
		return err
	}

	cli.applyHelpTransforms()

	restoreNoColor := cli.applyNoColorIfSet()
	defer restoreNoColor()

	if isMachineReadableFormat(cli.spec.outputFormat) {
		cli.rootCmd.SilenceErrors = true
		cli.rootCmd.SilenceUsage = true
	}

	cli.execPlan = cli.buildExecutionPlan()

	if isMachineReadableFormat(cli.spec.outputFormat) {
		cli.execPlan.SilentErrors = true
	}

	if cli.spec.signalHandling {
		var cancel context.CancelFunc

		ctx, cancel = cli.watchSignals(ctx)
		defer cancel()

		if cli.spec.gracefulShutdown {
			// Graceful DI shutdown fires on the SIGNAL path only: when the
			// execution context was cancelled (SIGINT/SIGTERM). A normally
			// completing Execute must NOT tear down the scope, so repeated
			// ExecuteWithArgs stays viable under the v5 defaults; callers
			// that want an explicit teardown use CLI.Shutdown.
			defer func() {
				if ctx.Err() != nil {
					shutdownCtx := context.WithoutCancel(ctx)

					_ = cli.spec.scope.Shutdown(shutdownCtx)
				}
			}()
		}
	}

	if cli.flowCtx == nil {
		cli.flowCtx = NewBranchingFlowContext(ctx)
	}

	// Make flow context available to commands via context
	flowCtx := WithBranchingFlowContext(ctx, cli.flowCtx)
	cli.execCtx = flowCtx

	if cli.rootCmd.Long == "" && cli.spec.long != "" {
		cli.rootCmd.Long = cli.spec.long
	}

	cli.applyCleanupHooks() //nolint:contextcheck // hooks read c.Context() inside RunE, set only during execution

	cli.reconcileFlagErrorHooks()

	return cli.executeWithCobra(flowCtx)
}

// buildExecutionPlan derives the executor plan from the live spec, then
// applies the registered ExecOptions in order. Called once per Execute.
func (cli *CLI[T]) buildExecutionPlan() ExecutorPlan {
	s := &cli.spec
	plan := ExecutorPlan{
		Version:         s.version,
		Commit:          s.commit,
		ErrorHints:      s.errorHints,
		CustomErrorView: s.customErrorView,
		Bag:             make(map[any]any, len(s.execOpts)),
	}

	for _, opt := range s.execOpts {
		opt(&plan)
	}

	return plan
}

// executeWithCobra runs the cobra command, dispatching through the registered
// executor when one is set (the styled path) and plain cobra otherwise.
func (cli *CLI[T]) executeWithCobra(flowCtx context.Context) error {
	var execErr error

	if cli.spec.executor != nil {
		execErr = cli.spec.executor(flowCtx, cli.rootCmd, cli.execPlan)
	} else {
		execErr = cli.rootCmd.ExecuteContext(flowCtx)
	}

	if execErr != nil {
		if cli.spec.onError != nil {
			cli.spec.onError(execErr)
		}

		cli.writeFormattedError(execErr)
		cli.writePlainErrorHint(execErr)

		return fmt.Errorf("failed to execute CLI: %w", execErr)
	}

	return nil
}

// isMachineReadableFormat reports whether errors are emitted as structured
// envelopes rather than prose, which changes where hints are delivered.
func isMachineReadableFormat(format OutputFormat) bool {
	return IsMachineReadableFormat(format)
}

// writePlainErrorHint prints the actionable hint for err when cmdguard is not
// using the styled executor's error view. Cobra prints the error itself in
// this mode; the hint is additive and never repeats the error message.
func (cli *CLI[T]) writePlainErrorHint(err error) {
	if !cli.spec.errorHints || cli.spec.customErrorView || cli.spec.silenceErrors || cli.spec.executor != nil {
		return
	}

	if isMachineReadableFormat(cli.spec.outputFormat) {
		return
	}

	hint := ErrorHint(err)
	if hint == "" {
		return
	}

	_, _ = fmt.Fprintf(cli.rootCmd.ErrOrStderr(), "\nHint: %s\n", hint)
}

// ExecuteWithArgs runs the CLI application with specific arguments.
// It is safe to call repeatedly on the same CLI: every Execute resets
// per-flag parse state first, so flags set in an earlier run never leak
// into a later one.
func (cli *CLI[T]) ExecuteWithArgs(ctx context.Context, args []string) error {
	cli.rootCmd.SetArgs(args)

	return cli.Execute(ctx)
}

// ExecuteAndExit runs the CLI and exits with the appropriate exit code.
//
// It is a thin wrapper over ExecuteToExit with os.Exit as the exit hook, so
// the exit-code decision itself is testable in-process.
func (cli *CLI[T]) ExecuteAndExit(ctx context.Context) {
	_ = cli.ExecuteToExit(ctx, os.Exit)
}

// ExecuteToExit runs the CLI and reports the process exit code through exit.
//
// The hook is called at most once, and only when Execute returns a non-nil
// error; a successful run never calls it, so a test recorder stays empty and
// the process would simply return from main. The returned error is Execute's
// error, unchanged, for callers that still want to inspect it.
//
// This is the testable seam under ExecuteAndExit: tests pass a recorder
// instead of os.Exit, which makes every exit-code assertion an in-process
// call instead of a re-executed test binary.
func (cli *CLI[T]) ExecuteToExit(ctx context.Context, exit func(int)) error {
	err := cli.Execute(ctx)
	if err != nil {
		exitIfFailed(exit, cli.exitCode(err))
	}

	return err
}

// ExecuteWithArgsToExit is ExecuteToExit with explicit arguments, mirroring
// ExecuteWithArgs. It is safe to call repeatedly on the same CLI.
func (cli *CLI[T]) ExecuteWithArgsToExit(ctx context.Context, args []string, exit func(int)) error {
	err := cli.ExecuteWithArgs(ctx, args)
	if err != nil {
		exitIfFailed(exit, cli.exitCode(err))
	}

	return err
}

// exitIfFailed invokes the exit hook for a failed run, tolerating a nil hook
// so library callers can ask for the mapped code path without exiting.
func exitIfFailed(exit func(int), code int) {
	if exit == nil {
		return
	}

	exit(code)
}

// validateName checks that the command name is not empty.
func validateName(name string) error {
	if name == "" {
		return fmt.Errorf("%w: name is required, name=%q", ErrMissingName, name)
	}

	return nil
}
