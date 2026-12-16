# Domain Language

A **Unified Language** for `cmdguard` — shared across contributors and AI assistants.

Inspired by Domain-Driven Design (DDD) Ubiquitous Language.

## Glossary

| Term                 | Definition                                                          | Context                                                                       |
| -------------------- | ------------------------------------------------------------------- | ----------------------------------------------------------------------------- |
| CLI                  | A `CLI[T]` instance — the root application container                | Entry point for all cmdguard apps                                             |
| Command              | A `Command[T,F]` — a typed subcommand with config T and flags F     | Building block for command trees                                              |
| Config               | The root type parameter `T` on `CLI[T]` — typed application config  | Drives flag registration                                                      |
| Flags                | The per-command type parameter `F` on `Command[T,F]`                | Typed flag struct with struct tags                                            |
| FlagRegistry         | Holds parsed flag tags and type/validator registries                | Copy-on-write, per-CLI instance                                               |
| FlagTag              | Parsed metadata from struct tags (`flag`, `default`, `help`, etc.)  | Drives flag registration and parsing                                          |
| Scope                | DI container wrapping `samber/do/v2` injector                       | Manages service lifecycle                                                     |
| Plugin               | Bundles custom type handlers + validators for one-step registration | Applied globally or per-instance                                              |
| TypeHandler          | Interface for registering, parsing, and defaulting a flag type      | Extensible via `RegisterTypeHandler`                                          |
| FlagValidator        | Named validation function applied to flag values                    | Registered via `RegisterValidator`                                            |
| BranchingFlowContext | Tracks command execution path and branch state                      | Used by middleware and hooks                                                  |
| CommandInfo          | Metadata struct passed to middleware (name, path, phase, hasRunE)   | Middleware context                                                            |
| SilenceUsage         | Suppresses cobra's usage-on-error footgun                           | True by default                                                               |
| CoverageStamp        | CI-generated SVG committed to the repo on every master push         | The live coverage number; hand-maintained copies only date-stamp it           |
| ValidateRule         | One of the ten built-in validator names resolvable at parse time    | Registry source: `registerBuiltins()` in flags_validate.go                    |
| Core module          | `github.com/larsartmann/cmdguard/core` — the typed-flag engine      | Requires only cobra + samber/do + pflag (ADR-002); slim profile               |
| Wrapper module       | `github.com/larsartmann/cmdguard/v5` — the batteries-on profile     | Re-exports core via `compat_generated.go`; owns fang/go-output/koanf/auditlog |
| Executor             | `func(ctx, cmd, ExecutorPlan) error` — the neutral execution seam   | Core dispatches through it; root plugs the fang executor in                   |
| ExecutorPlan         | Neutral per-run execution state (version, hints, silence, Bag)      | Wrapper-only state travels in `Bag map[any]any`                               |
| DIExtension          | Opaque per-CLI slot (`any`) for wrapper-only plugin state           | Carries the audit-log plugin; `WithDIExtension` sets it                       |

## Entities

Objects with identity and lifecycle.

| Term         | Definition                                                | Context                               |
| ------------ | --------------------------------------------------------- | ------------------------------------- |
| CLI[T]       | Root application — owns scope, root command, registry     | Created once per process              |
| Command[T,F] | Typed subcommand with RunE handler                        | Registered via `AddCommand`           |
| Scope        | DI container — manages service registration and lifecycle | Created by CLI or provided externally |

## Value Objects

Immutable objects defined by attributes.

| Term         | Definition                                         | Context                                 |
| ------------ | -------------------------------------------------- | --------------------------------------- |
| FlagTag      | Parsed struct tag metadata for a single flag field | Built by `ParseFlagTags`                |
| OutputFormat | Type-safe enum for output formats (table, json, …) | Aliased from go-output                  |
| Duration     | Validated duration string (e.g. "5s", "1h30m")     | Custom type with Parse/Default handlers |
| Port         | Validated network port (1-65535)                   | Custom type with Parse/Default handlers |
| Email        | RFC 5322 validated email address                   | Custom type with Parse/Default handlers |
| URL          | Validated URL string                               | Custom type with Parse/Default handlers |
| Enum         | Enumerated string value from a fixed set           | Custom type with Parse/Default handlers |
| LogLevel     | Validated log level (debug, info, warn, error, …)  | Custom type with Parse/Default handlers |
| LogFormat    | Validated log format (json, text)                  | Custom type with Parse/Default handlers |
| FilePath     | Validated filesystem path                          | Custom type with Parse/Default handlers |
| HostPort     | Validated host:port string                         | Custom type with Parse/Default handlers |

## Commands

Actions the system can perform.

| Term              | Definition                                       | Context                             |
| ----------------- | ------------------------------------------------ | ----------------------------------- |
| NewCLI            | Creates a CLI application with typed config      | Entry point                         |
| NewCommand        | Creates a typed leaf command                     | Positional flags, type-inferred     |
| NewParentCommand  | Creates a typed parent command                   | Supports subcommands                |
| AddCommand        | Registers a typed subcommand on the CLI          | Supports per-command flag types     |
| Execute           | Runs the CLI with os.Args                        | Returns error for exit-code mapping |
| ExecuteWithArgs   | Runs the CLI with explicit args (testing)        | Used in tests                       |
| ExecuteAndExit    | Runs CLI and calls os.Exit with mapped exit code | Blessed entry point                 |
| ConfigFromContext | Retrieves resolved config from cobra context     | Escape hatch for raw cobra code     |
| ExitCode          | Maps an error to an OS exit code                 | For post-execution work before exit |

---

## Bounded Contexts

cmdguard has distinct areas of responsibility. Each context has its own vocabulary and rules.

### 1. Command Construction

Building typed command trees from Go structs.

| Term          | Definition                                                              |
| ------------- | ----------------------------------------------------------------------- |
| Use           | The command name as typed by the user (e.g. `"deploy"`)                 |
| Short         | One-line description shown in help and command listings                 |
| Long          | Multi-line description shown in detailed help                           |
| Example       | Usage example string shown in help                                      |
| RunE          | The handler function executed when the command runs                     |
| ParentCommand | A command with subcommands but no own RunE                              |
| NoFlags       | Sentinel type for commands that take no flags (`type NoFlags struct{}`) |

### 2. Flag System

Parsing, validating, and defaulting typed flags from struct tags.

| Term          | Definition                                                                                                                                 |
| ------------- | ------------------------------------------------------------------------------------------------------------------------------------------ |
| FlagTag       | Parsed metadata from struct tags (`flag`, `default`, `help`, `short`, `env`, `validate`, `count`, `required`, `prompt`, `local`, `hidden`) |
| FlagRegistry  | Per-CLI collection of flag tags + type/validator registries (copy-on-write)                                                                |
| TypeHandler   | Interface for registering, parsing, and defaulting a specific flag type                                                                    |
| FlagValidator | Named validation function applied to flag values at parse time                                                                             |
| DefaultValue  | The initial value for a flag before env/flag overrides                                                                                     |
| Precedence    | Resolution order: explicit flag > env var > config file > tag default                                                                      |
| Counting Flag | A flag using `count:"true"` that increments on each occurrence (e.g. `-vvv`)                                                               |
| Scoped Flag   | A flag with `local:"true"` that is NOT inherited by subcommands                                                                            |
| Hidden Flag   | A flag with `hidden:"true"` that is excluded from help but fully functional                                                                |

### 3. Dependency Injection

Service lifecycle and injection via samber/do/v2.

| Term             | Definition                                                        |
| ---------------- | ----------------------------------------------------------------- |
| Scope            | DI container wrapping `do.Injector`                               |
| Injector         | The underlying samber/do/v2 service container                     |
| Override         | Replace a service for testing (clone scope, override, invoke)     |
| CloneScope       | Copy registrations without invoked state                          |
| Shutdown         | DI service shutdown in reverse invocation order                   |
| GracefulShutdown | SIGINT/SIGTERM-triggered DI shutdown via `WithGracefulShutdown()` |
| Package          | CLI constructor taking a pre-existing scope (external scope DI)   |
| NewScopeWithOpts | Create a scope with custom `do.InjectorOpts` (logging, hooks)     |

### 4. Output and Formatting

Rendering command output in multiple formats.

| Term              | Definition                                                               |
| ----------------- | ------------------------------------------------------------------------ |
| OutputFormat      | Type-safe enum for output formats (table, json, yaml, markdown, etc.)    |
| OutputTable       | Render tabular data in the selected output format                        |
| OutputResult      | Render structured data in the selected output format                     |
| AuditLog          | DI service invocation audit trail (11 export formats)                    |
| Format drift test | Root test pinning core's static format enum to go-output's live registry |

### 5. Extension Points

Interfaces and hooks for customization without modifying core.

| Term | Definition |
| ----------------- | ---------------------------------------------------------------------------- | ----------------------------------- |
| Plugin | Bundles custom type handlers + validators for one-step registration |
| PromptRunner | Interface for interactive flag prompting (huh/v2 impl in prompts sub-module) |
| HelpTransformFunc | Function hook for transforming command help text before display | Glamour sub-module provides an impl |
| Middleware | Generic chain type for wrapping command execution |
| Phase | Execution phase enum (pre-run, run, post-run) passed to middleware via CommandInfo |

---

> **How to use this file:**
>
> - Keep terms concise — one clear sentence per definition
> - Update when new domain concepts emerge
> - Use these terms consistently in code, docs, and conversations
> - When in doubt about a word's meaning, check here first
