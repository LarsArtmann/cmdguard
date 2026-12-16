# cmdguard

> **End goal:** Make it IMPOSSIBLE to NOT create SUPERB CLI apps with near ZERO-BUGs and fantastic User Experience while keeping Code requirements developers and AI Agents need to write to an absolute minimum!

[![CI](https://github.com/larsartmann/cmdguard/actions/workflows/ci.yml/badge.svg)](https://github.com/larsartmann/cmdguard/actions/workflows/ci.yml)
[![Website](https://github.com/larsartmann/cmdguard/actions/workflows/website.yml/badge.svg)](https://github.com/larsartmann/cmdguard/actions/workflows/website.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/larsartmann/cmdguard/v5.svg)](https://pkg.go.dev/github.com/larsartmann/cmdguard/v5/pkg/cmdguard/v5)
[![coverage (all modules)](https://raw.githubusercontent.com/larsartmann/cmdguard/master/.github/badges/coverage.svg)](https://github.com/larsartmann/cmdguard/actions/workflows/ci.yml)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

**[Website](https://cmdguard.lars.software)** · **[Docs](https://cmdguard.lars.software/getting-started/installation/)** · **[pkg.go.dev](https://pkg.go.dev/github.com/larsartmann/cmdguard/v5/pkg/cmdguard/v5)**

---

**The Go CLI framework that catches missing handlers, duplicate commands, and invalid flags at construction — not at 2am in production.**

cmdguard is the only Go CLI framework that unifies **type-safe flags**, **dependency injection with lifecycle management**, and a **zero-panic error contract** into a single system validated at construction. It wraps [Cobra](https://github.com/spf13/cobra) so you keep full compatibility while eliminating its footguns.

**Get started in 30 seconds:** `go get github.com/larsartmann/cmdguard/v5` · [Quick Start](#quick-start) · [Full Docs](https://cmdguard.lars.software)

> **API Stability:** v5.0.0 is the current release. The v4 line is retired — final release v4.3.1, frozen on the [`release/v4`](https://github.com/larsartmann/cmdguard/tree/release/v4) branch (bug-fix only); the legacy v2 line is in maintenance at v2.10.4. Migrating from v4? See the [v4→v5 Migration Guide](docs/MIGRATION_v4_v5.md) (mechanical codemod included). Earlier migrations: [v3→v4](docs/MIGRATION_v3_v4.md), [v2→v3](docs/MIGRATION_v2_v3.md). Full change history in [CHANGELOG.md](CHANGELOG.md).

---

## Why cmdguard?

Other Go CLI frameworks give you flags. cmdguard gives you flags **plus** everything production CLIs need: dependency injection, service lifecycle, health checks, graceful shutdown, styled output, and error handling that won't bite you.

### The trinity — what no other CLI framework offers together

| Capability                                        | Cobra | Kong                | urfave/cli | **cmdguard** |
| ------------------------------------------------- | ----- | ------------------- | ---------- | ------------ |
| Struct-tag flags (no string lookups)              | —     | Yes                 | —          | **Yes**      |
| Dependency injection (lazy services, lifecycle)   | —     | —                   | —          | **Yes**      |
| Graceful shutdown (reverse-order on SIGINT)       | —     | —                   | —          | **Yes**      |
| Health checks (`DoctorCommand`, `Healthchecker`)  | —     | —                   | —          | **Yes**      |
| Zero panics by construction (no `Run`, no `Must`) | —     | —                   | —          | **Yes**      |
| Validated at construction (not at runtime)        | —     | Some <sup>[1]</sup> | —          | **Yes**      |
| Error printed exactly once + correct exit codes   | —     | —                   | —          | **Yes**      |
| Styled output by default (fang + lipgloss)        | —     | —                   | —          | **Yes**      |
| Gradual migration (raw cobra + typed runtime)     | —     | —                   | —          | **Yes**      |

<sup>[1]</sup> Kong validates struct tags at parse time but does not validate command structure (missing handlers, duplicates) at registration.

**Every row above is replayable — verify before trusting:**

```bash
# Zero panics: no Must* constructors exist in library code
rg -n 'func Must' pkg/ --glob '!*_test.go'   # prints nothing

# Duplicate commands rejected at registration (constructor validation)
GOEXPERIMENT=jsonv2 go test ./pkg/cmdguard/v5 -run 'TestAddCommands_AtomicOnDuplicate' -count=1

# DI underneath: samber/do/v2 in the module graph
rg -n 'samber/do' go.mod

# The machine contract, live from the flagship example
(cd examples/taskctl && GOEXPERIMENT=jsonv2 go run . describe | head -8)
```

Everything above in one command: `nix run .#check-all` — build, race, lint, vet, format, tidy, and go mod verify in one shot.

### Replace your hand-rolled…

Even a 100/100 cmdguard adopter still hand-rolled its exit-code ladder and a
`version` command — both shipped features. If a CLI concern has you writing
plumbing, delete it:

| You are maintaining…                               | Delete it, use…                                                                  |
| -------------------------------------------------- | -------------------------------------------------------------------------------- |
| `fmt.Fprintln(os.Stderr, …)` + `os.Exit(1)` ladder | `cli.ExecuteAndExit(ctx)` — error printed exactly once, exit code mapped         |
| A hand-rolled `version` cobra command              | `WithCLIVersion("1.0.0")` — the command registers itself                         |
| An ad-hoc "is the DB up?" self-check               | auto-registered `doctor` + `do.HealthcheckerWithContext` services                |
| "did you mean?" typo handling (or a TODO about it) | automatic — flag and command suggestions ship by default (`lst` suggests `list`) |
| Manual SIGINT handling and service teardown        | `WithGracefulShutdown()` — ON by default in v5, reverse invocation order         |
| A config loader with precedence bugs               | `WithConfigFile(paths…)` — flag → env → file → default, strict keys on           |
| Usage dump on every error (cobra's default)        | `SilenceUsage` is true by default; `WithoutSilenceUsage()` opts back in          |

### Dependency injection — the real differentiator

Register services, invoke them in handlers, and manage their entire lifecycle:

```go
cli, _ := v5.NewCLI[AppConfig]("myapp", "My production CLI", AppConfig{})
// v5 default: SIGINT/SIGTERM cancels the run and shuts down DI services in reverse order

// Register a database service (lazy — created on first invoke)
v5.Provide(cli.Scope(), func(i do.Injector) (*Database, error) {
    return &Database{DSN: "postgres://..."}, nil
})

// Use it in any command handler
v5.NewCommand("query", v5.NoFlags{},
    func(ctx context.Context, cfg *AppConfig, _ v5.NoFlags) error {
        db, _ := v5.Invoke[*Database](cli.Scope())
        return db.Query(ctx)
    },
)
```

### Type-safe flags — validated at construction

**Raw Cobra — flags are strings, validated at runtime:**

```go
var name string
var count int
rootCmd.Flags().StringVarP(&name, "name", "n", "World", "Name to greet")
rootCmd.Flags().IntVarP(&count, "count", "c", 1, "Number of greetings")
// Forgot to add "count"? Missing handler? Duplicate command? Runtime surprise.
```

**cmdguard — flags are typed structs, validated at construction:**

```go
type GreetFlags struct {
    Name  string `flag:"name"  short:"n" default:"World" help:"Name to greet"`
    Count int    `flag:"count" short:"c" default:"1"    help:"Number of greetings"`
}
// Missing handler? Duplicate command? Invalid name? Caught at AddCommand time.
```

### Zero panics — by construction

Every function returns errors. No `Run` (panics), no `Must*` variants. The error is printed exactly once (styled by [fang](https://github.com/charmbracelet/fang)), usage is silenced on error by default, and exit codes are handled automatically:

```go
cli.ExecuteAndExit(context.Background()) // one line, correct exit code
```

### Machine-readable by default

Every cmdguard CLI can describe itself. A hidden `describe` command prints the
full command and flag tree as versioned JSON (`schema_version`, types, defaults,
env vars, enum values, required flags), and the JSON error envelope carries an
actionable `hint` next to the message:

```bash
myapp describe
# {"schema_version":"1","name":"myapp","commands":[{"name":"scan","path":"myapp scan",...}]}
```

AI agents and tooling can discover and drive your CLI without scraping
`--help`. The same contract is available programmatically:
`cli.Describe()` / `cli.WriteDescription(w)`.

AI assistants get a consumer skill covering the full API surface:
`.agents/skills/cmdguard/SKILL.md` (loaded via the Crush skill fan-out).

---

## Two import profiles: slim core, batteries-on wrapper (since v5.1)

The library is two modules ([ADR-002](docs/adr/002-core-module-split.md)):

| Import                                                           | Graph cost                                                                                                      | You get                                                                                                                                                                                                                                                       |
| ---------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `github.com/larsartmann/cmdguard/core`                           | **9 net-new modules** (cobra, samber/do, pflag + 6 stdlib-adjacent) — no `charm.land/*`, no koanf, no go-output | The typed-flag engine: `NewCLI`/`NewCommand`/`AddCommand`, struct-tag flags, config files (bring a loader), strict validation, describe contract, error facts/exit codes, DI scope, middleware. Execution is plain Cobra.                                     |
| `github.com/larsartmann/cmdguard/v5` (package `pkg/cmdguard/v5`) | the rich graph (+fang styling, go-output rendering, koanf multi-format config, audit log)                       | Everything above PLUS: fang-styled output by default, `WithFang(false)` that actually prunes nothing (you import core instead), `OutputTable`/`OutputResult` in 16 formats, YAML/TOML/JSON config via `WithConfigFile`, audit-log wiring, `WithOutputFormat`. |

`WithFang(false)`/`WithoutBatteries()` change runtime behavior but never the
import graph — that is what the two modules are for. Both APIs are
type-compatible through re-exports, so moving between them is an import-path
change plus option-level tweaks (core validates `--output` via
`WithOutputFormatName(string)` and takes config loaders through
`WithConfigFileLoader`).

```go
import core "github.com/larsartmann/cmdguard/core"

cli, err := core.NewCLI("compiler", "Compiler CLI", cfg{},
    core.WithBatteries()) // strict validation, signals, graceful shutdown, hints
```

---

## Error handling & exit codes

cmdguard owns the error-output contract so you can't get it wrong:

- **The error is printed exactly once** — styled by [fang](https://github.com/charmbracelet/fang) when enabled (the default), or plain by Cobra when disabled.
- **Usage is never printed on error** (`SilenceUsage: true` by default). Use `WithoutSilenceUsage()` to re-enable usage-on-error.
- **The error returned by `Execute` is for exit-code mapping only — do not re-print it**, or you'll duplicate the output.

**Recommended — one line, correct exit code:**

```go
cli.ExecuteAndExit(context.Background())
```

**When you need to run code before exiting** (flush logs, export an audit log, tear
down resources), use `ExitCode` instead of `ExecuteAndExit`:

```go
err := cli.Execute(ctx)
// ...flush / export audit log / teardown...
os.Exit(v5.ExitCode(err)) // 0 on success, ExitCoder code or 1 on failure
```

> Pitfall to avoid: `if err := cli.Execute(ctx); err != nil { fmt.Fprintln(os.Stderr, err) }`
> re-prints the error that cmdguard already printed.

---

## Installation

```bash
go get github.com/larsartmann/cmdguard/v5
```

Requires Go 1.27 (the version [go.mod](go.mod) declares). Optional sub-modules (glamour, prompts, spinner, telemetry, flightrecorder, lint, schema) are separate modules you install only when needed (see [Optional Sub-Modules](#optional-sub-modules)); for styled markdown help run:

```bash
go get github.com/larsartmann/cmdguard/glamour
```

Building or testing cmdguard itself? Prefix Go commands with `GOEXPERIMENT=jsonv2` as the README's verification commands do (AGENTS.md: "All `go build`/`go test` commands require this flag").

---

## Quick Start

```bash
go get github.com/larsartmann/cmdguard/v5
```

```go
package main

import (
    "context"
    "fmt"
    "os"
    "strings"

    "github.com/larsartmann/cmdguard/v5/pkg/cmdguard/v5"
)

type AppConfig struct {
    Verbose bool   `flag:"verbose" short:"v" default:"false" help:"Enable verbose output"`
    Output  string `flag:"output" short:"o" default:"text" help:"Output format"`
}

type GreetFlags struct {
    Name  string `flag:"name"  short:"n" default:"World" help:"Name to greet"`
    Shout bool   `flag:"shout" short:"s" default:"false" help:"Uppercase output"`
}

func main() {
    cli, err := v5.NewApp("myapp", "My CLI application", AppConfig{},
        func(cli *v5.CLI[AppConfig]) error {
            greet, err := v5.NewCommand("greet", GreetFlags{},
                func(ctx context.Context, cfg *AppConfig, flags GreetFlags) error {
                    msg := fmt.Sprintf("Hello, %s!", flags.Name)
                    if flags.Shout {
                        msg = strings.ToUpper(msg)
                    }
                    fmt.Println(msg)
                    return nil
                },
                v5.WithShort("Greet someone"),
            )
            if err != nil {
                return err
            }
            return v5.AddCommands(cli, greet)
        },
        v5.WithCLIVersion("1.0.0"),
        // v5 note: batteries (strict validation, signals + graceful shutdown,
        // strict config keys, version/doctor, hints) are ON by default —
        // WithBatteries() is the explicit no-op kept for v4-flavored call sites.
        v5.WithBatteries(),
    )
    if err != nil {
        fmt.Fprintf(os.Stderr, "Failed to create CLI: %v\n", err)
        os.Exit(1)
    }

    cli.ExecuteAndExit(context.Background())
}
```

```bash
$ go run main.go greet -n "cmdguard" --shout
HELLO, CMDGUARD!
```

---

## Features

| Category                   | Highlights                                                                                                                                                                                        |
| -------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| **Type-safe flags**        | Struct tags (`flag`, `short`, `default`, `help`, `env`, `required`, `count`) — no string lookups                                                                                                  |
| **Per-command flag types** | Each `Command[T, F]` has its own `F` — mix different flag structs freely                                                                                                                          |
| **Dependency injection**   | Built-in [samber/do/v2](https://github.com/samber/do) with `Provide`, `Invoke`, lifecycle hooks                                                                                                   |
| **Environment variables**  | `env:"DB_HOST"` tag with `WithEnvPrefix("MYAPP_")` prefix support                                                                                                                                 |
| **16 output formats**      | table, JSON, CSV, YAML, Markdown, XML, HTML, D2, Mermaid, JSONL, TOML, PlantUML, and more                                                                                                         |
| **Signal handling**        | ON by default (v5) — Ctrl+C cancels the run; `WithoutSignalHandling()` opts out                                                                                                                   |
| **Typo suggestions**       | "did you mean?" for flags and subcommands (Levenshtein distance)                                                                                                                                  |
| **Constructor validation** | Missing handlers, duplicate names, invalid flags — caught at `AddCommand` time                                                                                                                    |
| **Runtime validation**     | `required`, `values`, and `validate` tags enforced for flag, env, and default values; string `min`/`max` mean length                                                                              |
| **Batteries included**     | ON by default in v5: strict validation, signals + graceful shutdown, strict config keys, version/doctor commands, hints — `WithoutBatteries()` drops the set                                      |
| **Machine-readable**       | `myapp describe` prints a versioned JSON contract of every command and flag; `Describe()` for programmatic access                                                                                 |
| **Errors that teach**      | Every known failure gets an actionable `Hint:` line (and a `hint` field in JSON error output)                                                                                                     |
| **Flow context**           | `BranchingFlowContext` — track command path and share values across hierarchy                                                                                                                     |
| **Config files**           | `WithConfigFile(paths...)` — JSON/YAML/TOML auto-loading with flag override                                                                                                                       |
| **Counting flags**         | `count:"true"` for `-v`/`-vv`/`-vvv` verbosity patterns                                                                                                                                           |
| **Extensible types**       | `RegisterTypeCodec()` for custom flag types with full parse/validate support                                                                                                                      |
| **Middleware**             | `TimingMiddleware`, `RecoveryMiddleware`, or write your own; spinner/telemetry/flight-recorder available as [sub-modules](#optional-sub-modules)                                                  |
| **Interactive prompts**    | `WithPromptOnMissing()` with `prompt:"Question?"` tag via huh                                                                                                                                     |
| **Markdown help**          | `glamour.WithHelp()` renders Long/Example as styled markdown via glamour                                                                                                                          |
| **Color control**          | `--no-color` flag + `NO_COLOR` env var + `cli.NoColor()` accessor                                                                                                                                 |
| **Shell completion**       | Dynamic completion via `WithCompletion(fn)`                                                                                                                                                       |
| **Positional args**        | `WithExactArgs`, `WithMinimumArgs`, `WithRangeArgs`, `WithNoArgs`, `WithStrictPositionalArgs`/`WithArgsPassthrough` (since v5.1.0), or custom                                                     |
| **Zero panics**            | All functions return errors; no Must\* panic variants                                                                                                                                             |
| **Cobra escape hatch**     | `ConfigFromContext[T]`, `WithPostFlagParse`, `RegisterLocalCommandFlags` — raw cobra + cmdguard runtime                                                                                           |
| **Scoped flags**           | `local:"true"` — root-only flags not inherited by subcommands                                                                                                                                     |
| **Hidden flags**           | `hidden:"true"` — exclude from --help without losing functionality                                                                                                                                |
| **Verified**               | [CI-measured coverage badge](https://github.com/larsartmann/cmdguard/actions/workflows/ci.yml) — generated on every push, never hand-edited — plus race detection, fuzzing, and `check-all` gates |

---

## Dependency Injection

Register services on the CLI scope and invoke them in handlers:

```go
cli, _ := v5.NewCLI[AppConfig]("myapp", "...", AppConfig{})
scope := cli.Scope()

// Register (lazy initialization)
v5.Provide(scope, func(i do.Injector) (*Database, error) {
    return &Database{DSN: "postgres://..."}, nil
})

// Invoke in handlers
v5.NewCommand("query", v5.NoFlags{},
    func(ctx context.Context, cfg *AppConfig, flags v5.NoFlags) error {
        db, _ := v5.Invoke[*Database](cli.Scope())
        return db.Query(ctx)
    },
)
```

Services can implement `HealthCheck(ctx context.Context)` (the `do.HealthcheckerWithContext` interface, wired into `DoctorCommand`) and `Shutdown` (called on the SIGINT/SIGTERM path, reverse invocation order).

---

## Environment Variables

```go
type DBFlags struct {
    Host     string `flag:"host"     env:"DB_HOST"     default:"localhost" help:"Database host"`
    Port     int    `flag:"port"     env:"DB_PORT"     default:"5432"      help:"Database port"`
    Password string `flag:"password" env:"DB_PASSWORD"                     help:"Database password"`
}

cli, _ := v5.NewCLI[AppConfig]("myapp", "...", AppConfig{},
    v5.WithEnvPrefix("MYAPP_"), // reads MYAPP_DB_HOST, MYAPP_DB_PORT, etc.
)
```

Priority chain: **explicit flag → env var → config file → default value**.

---

## Rich Output

```go
import "github.com/larsartmann/go-output"

v5.OutputTable(output.FormatTable, headers, rows)  // Aligned terminal table
v5.OutputTable(output.FormatJSON, headers, rows)    // JSON array
v5.OutputTable(output.FormatYAML, headers, rows)    // YAML

format, _ := output.ParseFormat("csv")
v5.OutputTable(format, headers, rows)
```

All 16 formats: `table`, `json`, `csv`, `tsv`, `markdown`, `xml`, `yaml`, `html`, `d2`, `tree`, `mermaid`, `dot`, `jsonl`, `asciidoc`, `toml`, `plantuml`.

---

## Subcommands

```go
listCmd, _ := v5.NewCommand("list", v5.NoFlags{}, listHandler,
    v5.WithShort("List users"),
)
createCmd, _ := v5.NewCommand("create", v5.NoFlags{}, createHandler,
    v5.WithShort("Create a user"),
)
userCmd, _ := v5.NewParentCommand[AppConfig]("user",
    "User management", v5.NoFlags{},
    v5.WithSubcommands(listCmd, createCmd),
    v5.WithShort("User management"),
)
v5.AddCommand(cli, userCmd)
```

Registering many commands? The v5 `Builder` collects constructor errors so you
never write an error ladder, then attaches atomically:

```go
listCmd, err := v5.NewCommand("list", v5.NoFlags{}, listHandler, v5.WithShort("List users"))
createCmd, err2 := v5.NewCommand("create", v5.NoFlags{}, createHandler, v5.WithShort("Create a user"))

b := v5.NewBuilder(cli)
b.Check(err)
b.Check(err2)
v5.AddParent(b, "user", "User management", v5.NoFlags{},
    v5.WithSubcommands(listCmd, createCmd), v5.WithShort("User management"))
err = b.Build() // first collected construction error, or nil after attaching all
```

---

## Lifecycle Hooks

```go
v5.NewCommand("deploy", &Flags{}, runHandler,
    v5.WithPreRunE[AppConfig, *Flags](func(ctx context.Context, cfg *AppConfig, flags *Flags) error {
        return validateConfig(flags)
    }),
    v5.WithPostRunE[AppConfig, *Flags](func(ctx context.Context, cfg *AppConfig, flags *Flags) error {
        return cleanup()
    }),
)
```

`PostRunE` only fires on success — Cobra semantics. For cleanup that must run
even on failure, use [`WithCleanup[T]`](https://cmdguard.lars.software/guides/lifecycle/)
which fires after every `RunE` regardless of outcome.

---

## Raw Cobra Subcommands (Escape Hatch)

cmdguard's `Command[T,F]` is great for new commands, but real apps often mix
raw `*cobra.Command` subcommands (gradual migration, third-party commands, or
commands that don't fit the typed-flags pattern). cmdguard provides three APIs
to bridge raw cobra commands with the cmdguard runtime:

```go
// 1. Register raw subcommands on cmdguard's root
cli.RootCommand().AddCommand(myRawCmd)

// 2. Access resolved config from any cobra command context
func(cmd *cobra.Command, _ []string) error {
    cfg, ok := v5.ConfigFromContext[AppConfig](cmd.Context())
    if !ok { return errors.New("config not initialized") }
    // use cfg.Field...
}

// 3. Run initialization (DI, logging, session) after flag parsing
cli, _ := v5.NewCLI[AppConfig]("app", "...", AppConfig{},
    v5.WithPostFlagParse[AppConfig](func(cmd *cobra.Command, cfg *AppConfig) error {
        // Flags are parsed, config is resolved, context is stored.
        // Initialize DI, set up logging, store session for subcommands.
        return initDI(cfg)
    }),
)
```

**Scoped flags** (`local:"true"`) prevent root-only flags from polluting every
subcommand's `--help`. Use `cli.RegisterLocalCommandFlags(cmd)` on subcommands
that need the root's execution-flag group.

---

## Built-in Value Types

| Type       | Validation                         |
| ---------- | ---------------------------------- |
| `Duration` | Wraps `time.Duration`              |
| `Enum[T]`  | Validated against allowed values   |
| `LogLevel` | debug / info / warn / error        |
| `URL`      | Validated URL string               |
| `Email`    | RFC 5322 email validation          |
| `Port`     | 1–65535 range                      |
| `FilePath` | Path cleaning and existence checks |
| `HostPort` | `host:port` validation             |

Add your own with `RegisterTypeCodec()`:

```go
v5.RegisterTypeCodec(reflect.TypeFor[MyType](), v5.TypeCodecFunc{
    ParseFunc:    func(value string, _ v5.FlagTag) (any, error) { return MyType{Value: value}, nil },
    DefaultFunc:  func(_ v5.FlagTag) any { return MyType{} },
})
```

---

## Flag Tags Reference

```go
type Flags struct {
    Name    string `flag:"name"    short:"n" default:"World"  help:"Name"`
    Verbose int    `flag:"verbose" short:"v" help:"Verbosity" count:"true"`
    Host    string `flag:"host"             default:"localhost" env:"DB_HOST" help:"DB host"`
    Mode    string `flag:"mode"  required:"true"                help:"Required!"`
    Build   string `flag:"build" local:"true"  default:"full"   help:"Root-only flag"`
    Debug   string `flag:"debug" hidden:"true"                  help:"Hidden from --help"`
}
```

| Tag        | Purpose                                                                                      | Example                  |
| ---------- | -------------------------------------------------------------------------------------------- | ------------------------ |
| `flag`     | Flag name (required)                                                                         | `flag:"name"`            |
| `short`    | Short flag                                                                                   | `short:"n"`              |
| `default`  | Default value                                                                                | `default:"World"`        |
| `help`     | Help text                                                                                    | `help:"Name to greet"`   |
| `env`      | Environment variable                                                                         | `env:"DB_HOST"`          |
| `required` | Mark as required                                                                             | `required:"true"`        |
| `validate` | Runtime validation after parsing                                                             | `validate:"email,min=5"` |
| `values`   | Restrict to a fixed set of values                                                            | `values:"a,b,c"`         |
| `count`    | Counting flag                                                                                | `count:"true"`           |
| `local`    | Root-only, not inherited by subcommands                                                      | `local:"true"`           |
| `hidden`   | Exclude from --help but stay functional                                                      | `hidden:"true"`          |
| `prompt`   | Interactive prompt when a flag is missing (`WithPromptOnMissing()` + the prompts sub-module) | `prompt:"Your name?"`    |
| `secret`   | Redact the value to `***` in `config explain`, `describe`, docs, and schemas                 | `secret:"true"`          |

#### Validate rules — the complete registry

Ten rules ship built in; this is the whole registry (source of truth:
`pkg/cmdguard/v5/flags_validate.go:57-67`). Combine any of them comma-separated
in one `validate` tag. An unknown rule name fails with `ErrUnknownValidator`;
a malformed parameter with `ErrInvalidValidatorParam`.

| Rule       | Parameter             | Checks                                  | Failure sentinel          |
| ---------- | --------------------- | --------------------------------------- | ------------------------- |
| `email`    | —                     | RFC 5322 address (empty value passes)   | `ErrInvalidEmail`         |
| `url`      | —                     | Absolute URL with scheme (empty passes) | `ErrInvalidURL`           |
| `minlen=N` | integer (rune count)  | string length ≥ N                       | `ErrValueTooShort`        |
| `maxlen=N` | integer (rune count)  | string length ≤ N                       | `ErrValueTooLong`         |
| `min=N`    | number                | numeric value ≥ N                       | `ErrValueTooSmall`        |
| `max=N`    | number                | numeric value ≤ N                       | `ErrValueTooLarge`        |
| `dmin=D`   | duration (e.g. `10s`) | duration value ≥ D                      | `ErrValueTooSmall`        |
| `dmax=D`   | duration              | duration value ≤ D                      | `ErrValueTooLarge`        |
| `regex=R`  | Go regexp (RE2)       | value matches R                         | `ErrValuePatternMismatch` |
| `nonempty` | —                     | value not empty                         | `ErrValueEmpty`           |

`min`/`max` are type-aware: on string kinds (and `URL`/`Email`/`HostPort`/`FilePath`)
they rewrite to length bounds; on durations (`Duration`, `time.Duration`) to
duration bounds; on everything else they stay numeric. Prefer the explicit
`minlen`/`maxlen`/`dmin`/`dmax` forms when you want the domain spelled out.

Rules run against whatever the flag resolves to (flag → env → default), and tag
defaults are re-checked at construction — an impossible default fails
`NewCLI` with `ErrInvalidFlagDefault` before the program ever runs.

---

## Command Options

| Option                                        | Purpose                                                                                                         |
| --------------------------------------------- | --------------------------------------------------------------------------------------------------------------- |
| `WithShort(short)`                            | Short description                                                                                               |
| `WithLong(long)`                              | Long description                                                                                                |
| `WithExample(example)`                        | Example usage                                                                                                   |
| `WithAliases(aliases...)`                     | Alternative names                                                                                               |
| _(flags passed positionally to `NewCommand`)_ | —                                                                                                               |
| `WithPreRunE[T, F](fn)`                       | Pre-validation hook                                                                                             |
| `WithPostRunE[T, F](fn)`                      | Post-success cleanup                                                                                            |
| `WithHidden(bool)`                            | Hide from help                                                                                                  |
| `WithDeprecated(msg)`                         | Deprecation message                                                                                             |
| `WithGroupID(id)`                             | Help group name                                                                                                 |
| `WithExactArgs(n)`                            | Require exactly n positional args                                                                               |
| `WithMinimumArgs(n)`                          | Require at least n positional args                                                                              |
| `WithMaximumArgs(n)`                          | Allow at most n positional args                                                                                 |
| `WithValidArgs(args...)`                      | Restrict args to allowed values                                                                                 |
| `WithSubcommands(cmds...)`                    | Attach child commands (parent)                                                                                  |
| `WithRangeArgs(min, max)`                     | Require between min and max args                                                                                |
| `WithNoArgs()`                                | Reject any positional args                                                                                      |
| `WithStrictPositionalArgs()`                  | Reject undeclared positional args (inert when an explicit validator like `WithExactArgs` is set) — since v5.1.0 |
| `WithArgsPassthrough()`                       | Accept any positionals, ignore extras — since v5.1.0                                                            |
| `WithArgs(fn)`                                | Custom `cobra.PositionalArgs`                                                                                   |
| `WithPromptOnMissing()`                       | Interactive prompting for missing flags                                                                         |
| `WithCompletion(fn)`                          | Dynamic shell completion                                                                                        |

---

## CLI Options

```go
cli, _ := v5.NewCLI[AppConfig]("myapp", "My app", AppConfig{},
    v5.WithCLIVersion("1.0.0"),
    v5.WithEnvPrefix("MYAPP_"),
    v5.WithSignalHandling(),
    v5.WithFang(true),                  // Styled help output
    v5.WithMiddleware[AppConfig](myMiddleware),     // Wrap all handlers
    v5.WithStrictValidation(),           // Require WithShort on commands
    v5.WithConfigValidation[AppConfig](validateFn), // Validate config after parsing
    v5.WithPostFlagParse[AppConfig](initFn),        // DI init / session storage after flags
)
```

| Option                                      | Purpose                                                                                                            |
| ------------------------------------------- | ------------------------------------------------------------------------------------------------------------------ |
| `WithCLIVersion(v)`                         | Version string                                                                                                     |
| `WithCLILong(desc)`                         | Long description                                                                                                   |
| `WithSilenceErrors()`                       | Suppress error printing (advanced; fang handles this)                                                              |
| `WithSilenceUsage()`                        | Suppress usage on error (**default**; kept for compatibility)                                                      |
| `WithoutSilenceUsage()`                     | Re-enable usage-on-error (opt-in)                                                                                  |
| `WithFang(bool)`                            | Styled help output                                                                                                 |
| `WithEnvPrefix(prefix)`                     | Prefix for env vars                                                                                                |
| `WithSignalHandling()`                      | Cancel context on SIGINT/SIGTERM (**default ON in v5**; `WithoutSignalHandling()` opts out)                        |
| `WithGracefulShutdown()`                    | Additionally shut down DI services on the signal path (**default ON in v5**; `WithoutGracefulShutdown()` opts out) |
| `WithMiddleware[T](mw...)`                  | Middleware for all commands                                                                                        |
| `WithGroup(id, title)`                      | Help group on root                                                                                                 |
| `WithConfigValidation[T](fn)`               | Validate config after flag parsing                                                                                 |
| `WithPostFlagParse[T](fn...)`               | Post-parse hook: DI init, session storage                                                                          |
| `WithCleanup[T](fn...)`                     | Post-RunE cleanup that fires even when RunE errors                                                                 |
| `WithStrictValidation()`                    | Require `WithShort` on all commands (**default ON in v5**; `WithoutStrictValidation()` opts out)                   |
| `WithStrictConfigKeys()`                    | Reject unknown config-file keys (**default ON in v5**; `WithoutStrictConfigKeys()` opts out)                       |
| `WithoutBatteries()`                        | Drop the whole v5 production set (strict, signals, shutdown, strict keys, hints, doctor) in one call               |
| `WithDraconianValidation()`                 | Strict + require `WithExample` on leaf commands                                                                    |
| `WithConfigFile(paths...)`                  | Auto-load JSON config from first found path                                                                        |
| `WithConfigFileLoader(l, paths...)`         | Load config with custom loader (YAML/TOML)                                                                         |
| `glamour.WithHelp()`                        | Render markdown in command help text (glamour sub-module)                                                          |
| `telemetry.WithTelemetry[T](tracer)`        | OpenTelemetry spans for all commands (telemetry sub-module)                                                        |
| `flightrecorder.WithFlightRecorder[T](cfg)` | Runtime trace snapshots on slow/error (flightrecorder sub-module)                                                  |

---

## Error Handling

```go
// All v5 functions return errors — zero panics in library code
cli, err := v5.NewCLI[Config]("app", "...", Config{})
cmd, err := v5.NewCommand("test", NoFlags{}, handler)

// Sentinel errors for errors.Is()
errors.Is(err, v5.ErrInvalidCommand)
errors.Is(err, v5.ErrMissingHandler)
errors.Is(err, v5.ErrDuplicateCommand)

// Rich error types with context
v5.NewCommandError(name, err)
v5.NewFlagError(name, err)
v5.NewFlagErrorWithSuggestion(name, err, suggestion) // includes typo fix
v5.NewExitError(code, err)                            // custom exit code

// ExitCoder interface — check with errors.As
var exitCoder v5.ExitCoder
errors.As(err, &exitCoder)
exitCoder.ExitCode() // returns custom exit code
```

---

## Config Files

`WithConfigFile` auto-detects JSON, YAML, and TOML by file extension. No extra imports needed.

```go
cli, _ := v5.NewCLI[AppConfig]("myapp", "...", AppConfig{},
    v5.WithConfigFile("~/.config/myapp/config.yaml", "/etc/myapp/config.json"),
)
```

Paths are tried in order; missing files are silently skipped. Supports `$ENV` and `~` expansion. Nested config structs are fully supported (case-insensitive Go field name matching).

**Precedence:** explicit flag → env var → config file → default value (highest to lowest priority).

**Where did this value come from?** The opt-in `config explain` command (`WithConfigExplainCommand()`) resolves every field to its source — flag, env var, config file, or tag default — in table or JSON form. Fields tagged `secret:"true"` are redacted to `***` while still reporting their source, so provenance is auditable without leaking credentials. `CLI.ExplainConfig()` is the programmatic form.

---

## Optional Sub-Modules

cmdguard's core stays lean — seven optional features live in standalone sub-modules so you import only what you need:

| Sub-module         | Import path                                      | Provides                                                                     |
| ------------------ | ------------------------------------------------ | ---------------------------------------------------------------------------- |
| **glamour**        | `github.com/larsartmann/cmdguard/glamour`        | Markdown help rendering (`WithHelp`, `RenderMarkdown`)                       |
| **prompts**        | `github.com/larsartmann/cmdguard/prompts`        | Interactive prompts via huh (`Register`)                                     |
| **spinner**        | `github.com/larsartmann/cmdguard/spinner`        | Terminal spinner middleware (`Middleware`)                                   |
| **telemetry**      | `github.com/larsartmann/cmdguard/telemetry`      | OpenTelemetry spans (`WithTelemetry`, `Middleware`)                          |
| **flightrecorder** | `github.com/larsartmann/cmdguard/flightrecorder` | Runtime trace snapshots on slow/error (`WithFlightRecorder`, `Middleware`)   |
| **lint**           | `github.com/larsartmann/cmdguard/lint`           | cmdguard usage linter CG001-CG008 (`cmdguard-lint` CLI + BuildFlow provider) |
| **schema**         | `github.com/larsartmann/cmdguard/schema`         | JSON Schema 2020-12 emitter for config structs (`FromConfig`, `FromCLI`)     |

```go
import (
    "time"

    "github.com/larsartmann/cmdguard/flightrecorder"
    "github.com/larsartmann/cmdguard/spinner"
    "github.com/larsartmann/cmdguard/telemetry"
)

cli, _ := v5.NewCLI[Config]("app", "...", Config{},
    telemetry.WithTelemetry[Config](tracer),
    v5.WithMiddleware[Config](spinner.Middleware[Config]("Working...")),
    flightrecorder.WithFlightRecorder[Config](flightrecorder.Config{
        CaptureOnSlow:  true,
        SlowThreshold:  200 * time.Millisecond,
        CaptureOnError: true,
    }),
)
```

---

## BranchingFlowContext

Track the command execution path and share values across the hierarchy:

```go
func handler(ctx context.Context, cfg *AppConfig, flags *Flags) error {
    bfc, ok := v5.GetBranchingFlowContext(ctx)
    if ok {
        fmt.Println("Path:", bfc.PathString()) // "myapp.resource.list"
        bfc.SetValue("key", "value")              // propagates to children
        val, _ := bfc.GetValue("key")             // looks up hierarchy
        _ = val
    }
    return nil
}
```

---

## Color Output

cmdguard uses [fang](https://github.com/charmbracelet/fang) for styled help output via [lipgloss](https://github.com/charmbracelet/lipgloss). A `--no-color` flag is registered by default — pass it to disable color output. Lipgloss also respects the [`NO_COLOR`](https://no-color.org/) environment variable automatically.

```go
// Check if color is disabled
if cli.NoColor() {
    // use plain output
}
```

```go
cli, _ := v5.NewCLI[AppConfig]("myapp", "...", AppConfig{},
    v5.WithFang(true),   // styled help (default)
    v5.WithFang(false),  // plain text help
)
```

---

## Version Command

```go
cli, _ := v5.NewCLI[AppConfig]("myapp", "...", AppConfig{},
    v5.WithCLIVersion("1.0.0"),
)

versionCmd, err := v5.VersionCommand[AppConfig](cli)
if err != nil {
    log.Fatal(err)
}
v5.AddCommand(cli, versionCmd)
// $ myapp version
```

---

## Test Helpers

The `testutil` package provides panic and assertion helpers for testing cmdguard CLIs:

```go
import "github.com/larsartmann/cmdguard/v5/pkg/testutil"

testutil.AssertNoError(t, err)
testutil.AssertErrorIs(t, err, v5.ErrInvalidCommand)
testutil.AssertPanics(t, func() { /* ... */ })
```

See [`examples/taskctl/main_test.go`](examples/taskctl/main_test.go) for integration test patterns using `ExecuteWithArgs`.

---

## Examples

- [`examples/taskctl/`](examples/taskctl/) — a production-grade task manager CLI demonstrating all features: DI, typed flags, middleware, subcommands, config files, rich output, and more.
- [`examples/config-explain/`](examples/config-explain/) — the opt-in `config explain` provenance command with a sample YAML config.
- [`examples/docs-generator/`](examples/docs-generator/) — `GenerateDocs` usage for publishing command-tree markdown.

---

## Development

```bash
# Enter dev shell (Go 1.27, gopls, golangci-lint)
nix develop

# Run tests
go test ./... -count=1 -timeout 120s -race

# Lint
golangci-lint run ./...

# Format (Nix + Go via treefmt)
nix fmt

# Check everything
nix flake check
```

See [CONTRIBUTING.md](CONTRIBUTING.md) for full contribution guidelines.

---

## Documentation

**Full docs at [cmdguard.lars.software](https://cmdguard.lars.software)**

- [Installation](https://cmdguard.lars.software/getting-started/installation/) — Get started in 30 seconds
- [Quick Start](https://cmdguard.lars.software/getting-started/quick-start/) — Build a CLI in under a minute
- [Type-Safe Flags](https://cmdguard.lars.software/guides/type-safe-flags/) — Struct tags reference
- [Custom Value Types](https://cmdguard.lars.software/guides/custom-types/) — Built-in types and RegisterTypeCodec
- [Dependency Injection](https://cmdguard.lars.software/guides/dependency-injection/) — samber/do/v2 integration
- [Lifecycle & Signals](https://cmdguard.lars.software/guides/lifecycle/) — Graceful shutdown, WithCleanup, Doctor
- [Error Handling](https://cmdguard.lars.software/guides/error-handling/) — Zero panics, exit codes, sentinel errors
- [Audit Log](https://cmdguard.lars.software/guides/audit-log/) — DI audit trail in 11 export formats
- [Migrating from Cobra](https://cmdguard.lars.software/guides/migrating-from-cobra/) — Step-by-step guide
- [API Reference](https://pkg.go.dev/github.com/larsartmann/cmdguard/v5/pkg/cmdguard/v5) — Full API on pkg.go.dev

Local docs: [Tutorial](docs/TUTORIAL.md), [Quick Start](docs/QUICKSTART.md), [Framework Comparison](docs/COMPARISON.md), [Performance](docs/PERFORMANCE.md), [CLI Design Principles](docs/CLI_DESIGN_PRINCIPLES.md), [Domain Language](docs/DOMAIN_LANGUAGE.md), [Error Reference](docs/ERROR_REFERENCE.md).

---

## Related Projects

| Project                                                                 | Description                                |
| ----------------------------------------------------------------------- | ------------------------------------------ |
| [spf13/cobra](https://github.com/spf13/cobra)                           | The CLI framework cmdguard wraps           |
| [samber/do](https://github.com/samber/do)                               | Dependency injection container             |
| [charm.land/fang](https://github.com/charmbracelet/fang)                | Styled output for Cobra                    |
| [larsartmann/go-output](https://github.com/larsartmann/go-output)       | Rich output formats (16 formats)           |
| [samber-do-auditlog](https://github.com/larsartmann/samber-do-auditlog) | DI audit logging integration               |
| [charm.land/huh](https://github.com/charmbracelet/huh)                  | Interactive prompts (`prompts` sub-module) |
| [charm.land/glamour](https://github.com/charmbracelet/glamour)          | Markdown rendering (`glamour` sub-module)  |
| [charm.land/lipgloss](https://github.com/charmbracelet/lipgloss)        | Terminal spinner (`spinner` sub-module)    |

---

## License

[MIT](LICENSE)
