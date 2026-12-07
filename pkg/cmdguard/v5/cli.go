package v5

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"reflect"
	"strings"
	"sync"

	"charm.land/fang/v2"
	output "github.com/larsartmann/go-output"
	auditlog "github.com/larsartmann/samber-do-auditlog"
	"github.com/samber/do/v2"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

// cliSpec holds all non-generic CLI configuration. Typed hooks (config
// validation, middleware, post-flag-parse, cleanup) are stored behind sealed
// interfaces, preserving type safety without genericizing the option type.
type cliSpec struct {
	name             string
	short            string
	long             string
	version          string
	scope            *Scope
	useFang          bool
	fangOpts         []fang.Option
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
	auditLog         *auditlog.Plugin
	onError          func(error)
	noDescribeCmd    bool
	configExplainCmd bool
	batteries        bool
	errorHints       bool
	customErrorView  bool
	pluginErr        error
	exitPolicy       ExitCodePolicy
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
	// configSetFields holds the struct field names the config file supplied.
	// It is the only surviving evidence of that origin: loading rewrites the
	// tag defaults so config values act as defaults, which erases the
	// distinction between a declared default and a file value.
	configSetFields map[string]struct{}
	// configFilePath is the file that was actually loaded, empty when none was.
	configFilePath string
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
		useFang:          true,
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

	if spec.errorHints && spec.useFang && !spec.customErrorView {
		spec.fangOpts = append(spec.fangOpts, fang.WithErrorHandler(writeErrorWithHint))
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
			return fmt.Errorf("parsing global flags: %w", err)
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

// buildInjectorOpts merges DI logging and audit log hooks into a single InjectorOpts.
func (cli *CLI[T]) buildInjectorOpts() *do.InjectorOpts {
	s := &cli.spec
	if s.diLogf == nil && s.auditLog == nil {
		return nil
	}

	opts := &do.InjectorOpts{}

	if s.diLogf != nil {
		opts.Logf = s.diLogf
	}

	if s.auditLog != nil {
		auditOpts := s.auditLog.Opts()

		opts.HookBeforeRegistration = append(opts.HookBeforeRegistration, auditOpts.HookBeforeRegistration...)
		opts.HookAfterRegistration = append(opts.HookAfterRegistration, auditOpts.HookAfterRegistration...)
		opts.HookBeforeInvocation = append(opts.HookBeforeInvocation, auditOpts.HookBeforeInvocation...)
		opts.HookAfterInvocation = append(opts.HookAfterInvocation, auditOpts.HookAfterInvocation...)
		opts.HookBeforeShutdown = append(opts.HookBeforeShutdown, auditOpts.HookBeforeShutdown...)
		opts.HookAfterShutdown = append(opts.HookAfterShutdown, auditOpts.HookAfterShutdown...)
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

func (cli *CLI[T]) applyHelpTransforms() {
	stashPristineHelpText(cli.rootCmd)

	for _, fn := range cli.spec.helpTransforms {
		fn(cli.rootCmd)
	}
}

func (cli *CLI[T]) initNoColorFlag() {
	cli.rootCmd.PersistentFlags().BoolVar(cli.noColorFlag, "no-color", false,
		"Disable colored output (also respected via NO_COLOR env var)")
}

func (cli *CLI[T]) applyNoColorIfSet() func() {
	if !cli.spec.useFang || cli.noColorFlag == nil || !*cli.noColorFlag {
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

		if cli.spec.useFang {
			cli.spec.fangOpts = append(
				cli.spec.fangOpts,
				fang.WithErrorHandler(func(_ io.Writer, _ fang.Styles, _ error) {}),
			)
		}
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

	return cli.executeWithCobra(flowCtx)
}

// executeWithCobra runs the cobra command, dispatching through fang when enabled.
func (cli *CLI[T]) executeWithCobra(flowCtx context.Context) error {
	var execErr error

	if cli.spec.useFang {
		execErr = fang.Execute(flowCtx, cli.rootCmd, cli.spec.fangOpts...)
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
	switch format {
	case output.FormatJSON, output.FormatJSONL, output.FormatYAML, output.FormatTOML:
		return true
	case output.FormatTable, output.FormatCSV, output.FormatTSV, output.FormatMarkdown,
		output.FormatXML, output.FormatD2, output.FormatHTML, output.FormatTree,
		output.FormatMermaid, output.FormatDOT, output.FormatAsciiDoc, output.FormatPlantUML:
		return false
	default:
		return false
	}
}

// writePlainErrorHint prints the actionable hint for err when cmdguard is not
// using fang's styled error view. Cobra prints the error itself in this mode;
// the hint is additive and never repeats the error message.
func (cli *CLI[T]) writePlainErrorHint(err error) {
	if !cli.spec.errorHints || cli.spec.customErrorView || cli.spec.silenceErrors || cli.spec.useFang {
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

// resetFlagStateForReuse clears pflag parse residue from every command in
// the tree so each Execute starts from the registered defaults. pflag marks
// a flag Changed forever after its first parse and never restores the value,
// so without this reset a second Execute on a reused CLI silently inherits
// the previous parse's flags, including write-action flags like --apply that
// the new args never mentioned. One-execute-per-process CLIs are unaffected.
func (cli *CLI[T]) resetFlagStateForReuse() {
	// Restore the config struct in place: fields without a tag default are
	// never rewritten by ParseFlags, so parse residue would otherwise survive
	// in cli.config even after the pflag reset below. In-place keeps the
	// pointer stable for the DI scope and contexts already holding it.
	if cli.pristineConfig != nil {
		deepCopyValue(reflect.ValueOf(cli.config).Elem(), reflect.ValueOf(cli.pristineConfig).Elem())
	}

	var reset func(cmd *cobra.Command)

	reset = func(cmd *cobra.Command) {
		resetFlagSet(cmd.Flags())
		resetFlagSet(cmd.PersistentFlags())

		for _, sub := range cmd.Commands() {
			reset(sub)
		}
	}

	reset(cli.rootCmd)
}

// resetFlagSet returns every flag in the set to its default value and marks
// it unchanged, undoing what a previous cobra parse did to it.
//
// stringSlice flags get a rebuilt Value instead of a Set call: pflag slice
// values append on every Set after their first write, and their bracketed
// default form ("[a,b]") is not re-readable by their own CSV parser, so
// Set(DefValue) would corrupt the value (a literal "[]" element).
// Other appending pflag kinds (intSlice and friends, reachable only through
// raw cobra escape-hatch flags) parse their bracketed default as an error and
// therefore keep their residue value; Changed=false alone still stops the
// registry from treating them as explicitly set.
func resetFlagSet(flags *pflag.FlagSet) {
	flags.VisitAll(func(f *pflag.Flag) {
		f.Changed = false

		if f.Value == nil {
			return
		}

		if f.Value.Type() == "stringSlice" {
			resetStringSliceFlagValue(f)

			return
		}

		// Best effort: a custom type that rejects its own default string
		// keeps its current value; Changed=false already stops ParseFlags
		// from treating it as explicitly set.
		_ = f.Value.Set(f.DefValue)
	})
}

// resetStringSliceFlagValue rebuilds a stringSlice flag's Value from its
// definition, resetting pflag's internal append cursor and the value in one
// step. The fresh Value is created in a scratch FlagSet and transplanted onto
// the existing flag: re-registering in place would panic (pflag flags cannot
// be redefined), and Set cannot work (append semantics plus a bracketed
// default form pflag's own CSV parser cannot re-read).
func resetStringSliceFlagValue(f *pflag.Flag) {
	scratch := pflag.NewFlagSet(f.Name, pflag.ContinueOnError)

	def := splitSliceValue(f.DefValue)

	if f.Shorthand != "" {
		scratch.StringSliceP(f.Name, f.Shorthand, def, f.Usage)
	} else {
		scratch.StringSlice(f.Name, def, f.Usage)
	}

	if fresh := scratch.Lookup(f.Name); fresh != nil {
		f.Value = fresh.Value
		f.DefValue = fresh.DefValue
	}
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
