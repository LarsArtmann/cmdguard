package v5

import (
	"context"
	"io"
	"time"

	core "github.com/larsartmann/cmdguard/core"
	"github.com/samber/do/v2"
	"github.com/spf13/cobra"
)

// Types re-exported from the core module. The root package is the
// batteries-on wrapper; every type is an alias, so values flow between
// root and core APIs without conversion. OutputFormat is the one
// deliberate exception: the root module keeps the go-output Format alias.
type AddableCommand[T any] = core.AddableCommand[T]
type BranchingFlowContext = core.BranchingFlowContext
type Builder[T any] = core.Builder[T]
type CLI[T any] = core.CLI[T]
type CLIDescription = core.CLIDescription
type CLIOption = core.CLIOption
type Command[T any, F any] = core.Command[T, F]
type CommandDescription = core.CommandDescription
type CommandError = core.CommandError
type CommandMetadata = core.CommandMetadata
type CommandOption = core.CommandOption
type CompletionFunc = core.CompletionFunc
type Config = core.Config
type ConfigDiagnostic = core.ConfigDiagnostic
type ConfigError = core.ConfigError
type ConfigExplanation = core.ConfigExplanation
type ConfigFileLoader = core.ConfigFileLoader
type ContextMiddleware[T any] = core.ContextMiddleware[T]
type DoctorCheck = core.DoctorCheck
type DoctorOption[T any] = core.DoctorOption[T]
type Duration = core.Duration
type DurationError = core.DurationError
type Email = core.Email
type Enum = core.Enum
type EnumError = core.EnumError
type ExecOption = core.ExecOption
type Executor = core.Executor
type ExecutorPlan = core.ExecutorPlan
type ExitCodePolicy = core.ExitCodePolicy
type ExitCoder = core.ExitCoder
type ExitError = core.ExitError
type FilePath = core.FilePath
type FlagDescription = core.FlagDescription
type FlagError = core.FlagError
type FlagRegistry = core.FlagRegistry
type FlagTag = core.FlagTag
type FlagValidator = core.FlagValidator
type FlowContextOption = core.FlowContextOption
type HelpTransformFunc = core.HelpTransformFunc
type HostPort = core.HostPort
type LoadedPathReporter = core.LoadedPathReporter
type LogFormat = core.LogFormat
type LogLevel = core.LogLevel
type Middleware[T any] = core.Middleware[T]
type NoFlags = core.NoFlags
type PathConfigurableLoader = core.PathConfigurableLoader
type Phase = core.Phase
type Plugin = core.Plugin
type PluginRegistrar = core.PluginRegistrar
type Port = core.Port
type PromptRunner = core.PromptRunner
type ResolvedFlag = core.ResolvedFlag
type Scope = core.Scope
type ServiceError = core.ServiceError
type StrictConfigKeyLoader = core.StrictConfigKeyLoader
type TypeCodec = core.TypeCodec
type TypeCodecFunc = core.TypeCodecFunc
type URL = core.URL
type ValidationMode = core.ValidationMode
type ValueSource = core.ValueSource

// Sentinel errors re-exported from core (same values, errors.Is-compatible).
var ErrCommandPanic = core.ErrCommandPanic
var ErrCommandTimeout = core.ErrCommandTimeout
var ErrConfigFileLoad = core.ErrConfigFileLoad
var ErrConfigFileNotFound = core.ErrConfigFileNotFound
var ErrConfigFileParse = core.ErrConfigFileParse
var ErrConfigFileRead = core.ErrConfigFileRead
var ErrConfigNil = core.ErrConfigNil
var ErrConfigNotPointer = core.ErrConfigNotPointer
var ErrConfigUnknownKey = core.ErrConfigUnknownKey
var ErrConfigValidation = core.ErrConfigValidation
var ErrDoctorFailed = core.ErrDoctorFailed
var ErrDuplicateCommand = core.ErrDuplicateCommand
var ErrFieldNotFound = core.ErrFieldNotFound
var ErrFieldNotSettable = core.ErrFieldNotSettable
var ErrFlagInstance = core.ErrFlagInstance
var ErrFlagNotFound = core.ErrFlagNotFound
var ErrFlagParseFailed = core.ErrFlagParseFailed
var ErrFormatRequiresTypedData = core.ErrFormatRequiresTypedData
var ErrInvalidArgRange = core.ErrInvalidArgRange
var ErrInvalidCommand = core.ErrInvalidCommand
var ErrInvalidDuration = core.ErrInvalidDuration
var ErrInvalidEmail = core.ErrInvalidEmail
var ErrInvalidEnum = core.ErrInvalidEnum
var ErrInvalidExitCode = core.ErrInvalidExitCode
var ErrInvalidFilePath = core.ErrInvalidFilePath
var ErrInvalidFlagDefault = core.ErrInvalidFlagDefault
var ErrInvalidFlagType = core.ErrInvalidFlagType
var ErrInvalidHostPort = core.ErrInvalidHostPort
var ErrInvalidPort = core.ErrInvalidPort
var ErrInvalidScope = core.ErrInvalidScope
var ErrInvalidURL = core.ErrInvalidURL
var ErrInvalidValidatorParam = core.ErrInvalidValidatorParam
var ErrLogFormat = core.ErrLogFormat
var ErrLogLevel = core.ErrLogLevel
var ErrMissingExample = core.ErrMissingExample
var ErrMissingHandler = core.ErrMissingHandler
var ErrMissingLong = core.ErrMissingLong
var ErrMissingName = core.ErrMissingName
var ErrMissingShort = core.ErrMissingShort
var ErrMissingVersion = core.ErrMissingVersion
var ErrNegativeArgCount = core.ErrNegativeArgCount
var ErrRequiredFlag = core.ErrRequiredFlag
var ErrServiceConstruction = core.ErrServiceConstruction
var ErrServiceNotFound = core.ErrServiceNotFound
var ErrServiceRegistration = core.ErrServiceRegistration
var ErrTypeConversion = core.ErrTypeConversion
var ErrUnknownValidator = core.ErrUnknownValidator
var ErrUnsupportedAuditLogFormat = core.ErrUnsupportedAuditLogFormat
var ErrUnsupportedConversion = core.ErrUnsupportedConversion
var ErrUnsupportedFormat = core.ErrUnsupportedFormat
var ErrValueEmpty = core.ErrValueEmpty
var ErrValueOutOfRange = core.ErrValueOutOfRange
var ErrValuePatternMismatch = core.ErrValuePatternMismatch
var ErrValueTooLarge = core.ErrValueTooLarge
var ErrValueTooLong = core.ErrValueTooLong
var ErrValueTooShort = core.ErrValueTooShort
var ErrValueTooSmall = core.ErrValueTooSmall

// Constants re-exported from core.
const DiagnosticConfigKeys = core.DiagnosticConfigKeys
const DiagnosticConfigParse = core.DiagnosticConfigParse
const DiagnosticConfigPath = core.DiagnosticConfigPath
const DiagnosticConfigSchema = core.DiagnosticConfigSchema
const Lenient = core.Lenient
const PhasePostRun = core.PhasePostRun
const PhasePreRun = core.PhasePreRun
const PhaseRun = core.PhaseRun
const RedactedValue = core.RedactedValue
const SourceConfigFile = core.SourceConfigFile
const SourceDefault = core.SourceDefault
const SourceEnvironment = core.SourceEnvironment
const SourceFlag = core.SourceFlag
const SourceUnset = core.SourceUnset

// Non-generic package functions re-exported by variable.
var AllOutputFormats = core.AllOutputFormats
var ArgsFromContext = core.ArgsFromContext
var CloneScope = core.CloneScope
var ErrorCode = core.ErrorCode
var ErrorHint = core.ErrorHint
var ExitCode = core.ExitCode
var FilterSetFields = core.FilterSetFields
var FromDuration = core.FromDuration
var GenerateErrorReference = core.GenerateErrorReference
var GetBranchingFlowContext = core.GetBranchingFlowContext
var IsMachineReadableFormat = core.IsMachineReadableFormat
var NewBranchingFlowContext = core.NewBranchingFlowContext
var NewCommandError = core.NewCommandError
var NewConfigError = core.NewConfigError
var NewDurationError = core.NewDurationError
var NewEnumError = core.NewEnumError
var NewExitError = core.NewExitError
var NewFlagError = core.NewFlagError
var NewFlagErrorWithSuggestion = core.NewFlagErrorWithSuggestion
var NewFlagRegistry = core.NewFlagRegistry
var NewHostPort = core.NewHostPort
var NewScope = core.NewScope
var NewScopeFromInjector = core.NewScopeFromInjector
var NewScopeWithOpts = core.NewScopeWithOpts
var NewServiceError = core.NewServiceError
var OutputFormatNames = core.OutputFormatNames
var ParseDuration = core.ParseDuration
var ParseEmail = core.ParseEmail
var ParseEnum = core.ParseEnum
var ParseFilePath = core.ParseFilePath
var ParseFlagTags = core.ParseFlagTags
var ParseHostPort = core.ParseHostPort
var ParseLogFormat = core.ParseLogFormat
var ParseLogLevel = core.ParseLogLevel
var ParseOutputFormat = core.ParseOutputFormat
var ParsePort = core.ParsePort
var ParseURL = core.ParseURL
var PortFromInt = core.PortFromInt
var PromptConfirm = core.PromptConfirm
var PromptSelect = core.PromptSelect
var PromptString = core.PromptString
var RegisterGoDurationHandler = core.RegisterGoDurationHandler
var RegisterPlugin = core.RegisterPlugin
var RegisterTypeCodec = core.RegisterTypeCodec
var RegisterValidator = core.RegisterValidator
var SetField = core.SetField
var SetPromptRunner = core.SetPromptRunner
var SuggestCommand = core.SuggestCommand
var SuggestFlag = core.SuggestFlag
var ValidateConfig = core.ValidateConfig
var WithAliases = core.WithAliases
var WithArgs = core.WithArgs
var WithArgsPassthrough = core.WithArgsPassthrough
var WithBatteries = core.WithBatteries
var WithBranchingFlowContext = core.WithBranchingFlowContext
var WithCLICommit = core.WithCLICommit
var WithCLILong = core.WithCLILong
var WithCLIScope = core.WithCLIScope
var WithCLIVersion = core.WithCLIVersion
var WithCompletion = core.WithCompletion
var WithConfigExplainCommand = core.WithConfigExplainCommand
var WithConfigFileLoader = core.WithConfigFileLoader
var WithDIExtension = core.WithDIExtension
var WithDILogging = core.WithDILogging
var WithDeprecated = core.WithDeprecated
var WithDraconianValidation = core.WithDraconianValidation
var WithEnvPrefix = core.WithEnvPrefix
var WithErrorHints = core.WithErrorHints
var WithExactArgs = core.WithExactArgs
var WithExample = core.WithExample
var WithExecOption = core.WithExecOption
var WithExecutor = core.WithExecutor
var WithExitCodePolicy = core.WithExitCodePolicy
var WithFlowContextValue = core.WithFlowContextValue
var WithFlowContextValues = core.WithFlowContextValues
var WithGracefulShutdown = core.WithGracefulShutdown
var WithGroup = core.WithGroup
var WithGroupID = core.WithGroupID
var WithHelpTransform = core.WithHelpTransform
var WithHidden = core.WithHidden
var WithInjectorHooks = core.WithInjectorHooks
var WithLong = core.WithLong
var WithMaximumArgs = core.WithMaximumArgs
var WithMinimumArgs = core.WithMinimumArgs
var WithNoArgs = core.WithNoArgs
var WithOnError = core.WithOnError
var WithOutputFormatName = core.WithOutputFormatName
var WithPlugin = core.WithPlugin
var WithPromptOnMissing = core.WithPromptOnMissing
var WithRangeArgs = core.WithRangeArgs
var WithShort = core.WithShort
var WithSignalHandling = core.WithSignalHandling
var WithSilenceErrors = core.WithSilenceErrors
var WithSilenceUsage = core.WithSilenceUsage
var WithStrictConfigKeys = core.WithStrictConfigKeys
var WithStrictPositionalArgs = core.WithStrictPositionalArgs
var WithStrictValidation = core.WithStrictValidation
var WithValidArgs = core.WithValidArgs
var WithoutBatteries = core.WithoutBatteries
var WithoutDescribeCommand = core.WithoutDescribeCommand
var WithoutErrorHints = core.WithoutErrorHints
var WithoutGracefulShutdown = core.WithoutGracefulShutdown
var WithoutSignalHandling = core.WithoutSignalHandling
var WithoutSilenceUsage = core.WithoutSilenceUsage
var WithoutStrictConfigKeys = core.WithoutStrictConfigKeys
var WithoutStrictValidation = core.WithoutStrictValidation

// Generic package functions re-exported by thin wrapper.
func Add[T, F any](b *Builder[T], use string, flags F, runE func(context.Context, *T, F) error, opts ...CommandOption) {
	core.Add[T, F](b, use, flags, runE, opts...)
}

func AddCommand[T, F any](cli *CLI[T], cmd Command[T, F]) error {
	return core.AddCommand[T, F](cli, cmd)
}

func AddCommands[T any](cli *CLI[T], cmds ...AddableCommand[T]) error {
	return core.AddCommands[T](cli, cmds...)
}

func AddParent[T, F any](b *Builder[T], use, long string, flags F, opts ...CommandOption) {
	core.AddParent[T, F](b, use, long, flags, opts...)
}

func ConfigExplainCommand[T any](cli *CLI[T]) (Command[T, NoFlags], error) {
	return core.ConfigExplainCommand[T](cli)
}

func ConfigFromContext[T any](ctx context.Context) (*T, bool) {
	return core.ConfigFromContext[T](ctx)
}

func DoctorCommand[T any](cli *CLI[T], opts ...DoctorOption[T]) (Command[T, NoFlags], error) {
	return core.DoctorCommand[T](cli, opts...)
}

func EnsureValid[T any](v *T, name string) error {
	return core.EnsureValid[T](v, name)
}

func FlagTypeConstraint[F any]() error {
	return core.FlagTypeConstraint[F]()
}

func GenerateVersionCommand[T any](cli *CLI[T], w io.Writer) (*cobra.Command, error) {
	return core.GenerateVersionCommand[T](cli, w)
}

func Get[T any](ctx context.Context, key any) (T, bool) {
	return core.Get[T](ctx, key)
}

func Invoke[T any](scope *Scope) (T, error) {
	return core.Invoke[T](scope)
}

func InvokeNamed[T any](scope *Scope, name string) (T, error) {
	return core.InvokeNamed[T](scope, name)
}

func MergeConfigs[T any](configs ...*T) *T {
	return core.MergeConfigs[T](configs...)
}

func NewBuilder[T any](cli *CLI[T]) *Builder[T] {
	return core.NewBuilder[T](cli)
}

func NewCommand[T, F any](use string, flags F, runE func(ctx context.Context, cfg *T, flags F) error, opts ...CommandOption) (Command[T, F], error) {
	return core.NewCommand[T, F](use, flags, runE, opts...)
}

func NewParentCommand[T, F any](use string, long string, flags F, opts ...CommandOption) (Command[T, F], error) {
	return core.NewParentCommand[T, F](use, long, flags, opts...)
}

func Override[T any](scope *Scope, replacement func(do.Injector) (T, error)) error {
	return core.Override[T](scope, replacement)
}

func OverrideValue[T any](scope *Scope, value T) error {
	return core.OverrideValue[T](scope, value)
}

func Package[T any](scope *Scope, name, short string, defaults T, opts ...CLIOption) (*CLI[T], error) {
	return core.Package[T](scope, name, short, defaults, opts...)
}

func Provide[T any](scope *Scope, provider func(do.Injector) (T, error)) error {
	return core.Provide[T](scope, provider)
}

func ProvideNamed[T any](scope *Scope, name string, provider func(do.Injector) (T, error)) error {
	return core.ProvideNamed[T](scope, name, provider)
}

func ProvideValue[T any](scope *Scope, value T) error {
	return core.ProvideValue[T](scope, value)
}

func RecoveryMiddleware[T any]() Middleware[T] {
	return core.RecoveryMiddleware[T]()
}

func RegisterInScope[T any](parent *Scope, name string, provider func(do.Injector) (T, error)) (*Scope, error) {
	return core.RegisterInScope[T](parent, name, provider)
}

func ScopedProvider[T any](parent *Scope, scopeName string, provider func(do.Injector) (T, error)) func(do.Injector) (T, error) {
	return core.ScopedProvider[T](parent, scopeName, provider)
}

func TimeoutMiddleware[T any](d time.Duration) ContextMiddleware[T] {
	return core.TimeoutMiddleware[T](d)
}

func TimingMiddleware[T any](log func(commandName string, d time.Duration, err error)) Middleware[T] {
	return core.TimingMiddleware[T](log)
}

func Try[T, F any](b *Builder[T], cmd Command[T, F], err error) {
	core.Try[T, F](b, cmd, err)
}

func ValueOrDefault[T any](v *T, def T) T {
	return core.ValueOrDefault[T](v, def)
}

func VersionCommand[T any](cli *CLI[T]) (Command[T, NoFlags], error) {
	return core.VersionCommand[T](cli)
}

func WithCleanup[T any](fns ...func(cmd *cobra.Command, cfg *T, runErr error) error) CLIOption {
	return core.WithCleanup[T](fns...)
}

func WithConfigValidation[T any](validate func(*T) error) CLIOption {
	return core.WithConfigValidation[T](validate)
}

func WithContextMiddleware[T any](mw ...ContextMiddleware[T]) CLIOption {
	return core.WithContextMiddleware[T](mw...)
}

func WithDoctorCheck[T any](name string, run func(ctx context.Context) error) DoctorOption[T] {
	return core.WithDoctorCheck[T](name, run)
}

func WithDoctorGroupID[T any](groupID string) DoctorOption[T] {
	return core.WithDoctorGroupID[T](groupID)
}

func WithDoctorLong[T any](long string) DoctorOption[T] {
	return core.WithDoctorLong[T](long)
}

func WithDoctorSchemaValidator[T any](validate func(configPath string) error) DoctorOption[T] {
	return core.WithDoctorSchemaValidator[T](validate)
}

func WithDoctorShort[T any](short string) DoctorOption[T] {
	return core.WithDoctorShort[T](short)
}

func WithMiddleware[T any](mw ...Middleware[T]) CLIOption {
	return core.WithMiddleware[T](mw...)
}

func WithPostFlagParse[T any](fns ...func(cmd *cobra.Command, cfg *T) error) CLIOption {
	return core.WithPostFlagParse[T](fns...)
}

func WithPostRunE[T, F any](postRunE func(ctx context.Context, cfg *T, flags F) error) CommandOption {
	return core.WithPostRunE[T, F](postRunE)
}

func WithPreRunE[T, F any](preRunE func(ctx context.Context, cfg *T, flags F) error) CommandOption {
	return core.WithPreRunE[T, F](preRunE)
}

func WithSubcommands[T, F any](cmds ...Command[T, F]) CommandOption {
	return core.WithSubcommands[T, F](cmds...)
}
