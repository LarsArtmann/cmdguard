---
name: cmdguard
description: Build, extend, or review Go CLIs built with cmdguard v5 (`github.com/larsartmann/cmdguard/v5`) — the LarsArtmann Cobra wrapper with typed struct-tag flags, per-command flag structs, DI, middleware, config files, and exit-code contracts. Use whenever a project imports cmdguard, when adding subcommands or flags (especially per-command or scoped flags), when wiring config/env precedence, output formats, middleware, prompts, spinners, or telemetry, when choosing or asserting exit codes (`$?`, `ExitCodePolicy`, 130/143), when testing a CLI (`testutil` describe goldens, exit-code matrices), or when any cmdguard API question arises — even when cmdguard is not named ("add a flag only to the X subcommand", "why is --foo accepted on every command", "unknown flag" surprises, "which exit code does X return"). Also covers the cmdguard-lint rules, the `core` engine module, and the optional sub-modules. Not for developing cmdguard itself (that repo's AGENTS.md is authoritative for contributors).
---

# cmdguard — validated Cobra CLIs with type-safe flags and DI

cmdguard v5 wraps spf13/cobra with struct-tag flags, samber/do DI, middleware,
config-file loading, rich output, and a no-panics API. Everything returns errors.
Modules (ADR-002, issue #25): **a new consumer imports
`github.com/larsartmann/cmdguard/v5/pkg/cmdguard/v5`** (package `v5`) — the
batteries-on wrapper: fang styling, go-output rendering, koanf config, audit
log. It re-exports the whole engine API through generated aliases: every
re-exported type is a Go alias (`type CLI[T] = core.CLI[T]`), functions are
variable aliases and generic ones thin wrappers, so a `*v5.CLI[T]` IS a
`*core.CLI[T]` and options/commands built through either path interoperate.
`github.com/larsartmann/cmdguard/core` (package `core`) is the
dependency-slim engine — cobra + samber/do + pflag ONLY, plain-Cobra
execution via the `Executor` seam, ~9 net-new modules instead of ~80: import
it when `WithFang(false)`/`WithoutBatteries()` was really a graph request.
Status at 2026-12-29: `core` is not on the module proxy yet (no tag), and
master's root module already requires `core v0.1.0`, so a published pin
reaches the engine only through `v5`. Deliberate differences between the two
APIs: `v5.OutputFormat` stays go-output's `output.Format` while the
`cli.OutputFormat()`/`SetOutputFormat` methods speak `core.OutputFormat`
(and the format option is `core.WithOutputFormatName(name)`, which v5's
`WithOutputFormat(format)` wraps); the audit-log accessors that were
`cli.AuditLog()` methods at v5.1.0 are package funcs on master
(`v5.AuditLog(cli)`) and absent from core; the test helpers live in
`core/testutil` (v5's `pkg/testutil` re-exports them).
Published: v5.0.0 (2026-11-08), v5.1.0 (2026-11-11). v5.2.0 is a release
candidate on master (CHANGELOG section dated 2026-12-09, not tagged at
2026-12-29). Below, **v5.2.0-RC** marks API from that section and
**unreleased** marks API that landed on master after it (2026-12-16..19);
neither exists at a published `go get` pin.

## v5 in one paragraph

v5 ships the paved road: production batteries (strict validation, signal handling
with graceful DI shutdown, strict config keys, hints, `version`/`doctor` commands)
are **on by default**; every one has a `Without*` opt-out. The error ladder is
replaced by the `Builder` (`NewBuilder` + `Add`/`AddParent`/`Try`/`Check`/`Build`).
Renames: `CommandInfo` → `CommandMetadata`, `TypeHandler` → `TypeCodec`,
`HuhRunner` → `HuhPrompter` (prompts sub-module). Migration:
`docs/MIGRATION_v4_v5.md` + `docs/migration_v4_v5/codemod.sh`.

## Verification status

All rows below verified against source in `~/projects/cmdguard` on 2026-12-29
(paths are repo-relative; engine files live in `core/` since the 2026-12-16
module split), unless the Source column says otherwise. Line numbers rot —
when one no longer matches, search the named symbol.

| Claim                                                                                                                                                          | Status      | Source                                                                                                                                                                                                                                                                                                                                                                                                                                                      |
| -------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Per-command F-struct flags registered via `cmd.Flags()` (local, never inherited)                                                                               | ✅ Verified | `core/flags.go` (`RegisterFlags`, :102), called at `core/cli_command.go:217`; end-to-end regression test `core/cli_flag_scoping_test.go`                                                                                                                                                                                                                                                                                                                    |
| Root T fields persistent by default; `local:"true"` → root-only                                                                                                | ✅ Verified | `core/flags.go` (`RegisterScopedFlags`, :118), wired in `core/cli.go` `initialize` (:334); `core/flags_scoped_test.go`                                                                                                                                                                                                                                                                                                                                      |
| `noop --depth` / `scan --build` fail with "Unknown flag"; root accepts `--build`                                                                               | ✅ Verified | `core/cli_flag_scoping_test.go` `TestFlagScopingEndToEnd` (4 subtests; CI runs the suite with `-race`)                                                                                                                                                                                                                                                                                                                                                      |
| Local-flag default + env still apply on commands lacking the flag                                                                                              | ✅ Verified | `core/flags_parse.go` `parseFlag` (:32-76)                                                                                                                                                                                                                                                                                                                                                                                                                  |
| Precedence: flag → env → default (default pre-updated by config file)                                                                                          | ✅ Verified | `core/flags_parse.go` `parseFlag` (:47-73) + `core/cli.go:322` calling `updateTagDefaultsFromConfig` (`core/config_file.go:175`)                                                                                                                                                                                                                                                                                                                            |
| `cli.RegisterLocalCommandFlags(cmd)` opts a subcommand into root-local flags                                                                                   | ✅ Verified | `core/cli_accessors.go` (`RegisterLocalCommandFlags`, :107) → `core/flags.go` (`RegisterLocalFlags`, :148; the subcommand's own flag definition wins)                                                                                                                                                                                                                                                                                                       |
| Full tag set: flag, short, default, help, values, required, count, local, hidden, validate, env, prompt, secret                                                | ✅ Verified | `core/config_parsing.go` (`parseFieldFlag` :124, `parseBoolTags` :209), `FlagTag` struct at `core/config.go:20`                                                                                                                                                                                                                                                                                                                                             |
| Nested config structs recurse (except registered value types)                                                                                                  | ✅ Verified | `core/config_parsing.go:78` (recursion gate `shouldRecurseInto`, :102)                                                                                                                                                                                                                                                                                                                                                                                      |
| `ArgsFromContext(ctx)` retrieves positional args                                                                                                               | ✅ Verified | `core/cli_command.go:19`                                                                                                                                                                                                                                                                                                                                                                                                                                    |
| v5 defaults: batteries, strict validation, signal handling, graceful shutdown, strict config keys ON                                                           | ✅ Verified | `core/cli.go` `NewCLI` (the `cliSpec` literal, :212-222) + `core/cli_defaults_matrix_test.go`                                                                                                                                                                                                                                                                                                                                                               |
| `Builder` API: `NewBuilder` + `Add`/`AddParent`/`Try`/`Check`/`Build`                                                                                          | ✅ Verified | `core/cli_builder.go` (`NewBuilder` :35, `Add` :63, `AddParent` :80, `Try` :117, `Check` :101, `Build` :129) + `core/cli_builder_test.go`                                                                                                                                                                                                                                                                                                                   |
| Renames: `CommandMetadata` (was CommandInfo), `TypeCodec` (was TypeHandler), `HuhPrompter` (was HuhRunner)                                                     | ✅ Verified | `core/middleware.go` (`CommandMetadata`, :65), `core/type_codec.go` (`TypeCodec`, :14), `prompts/prompts.go` (`HuhPrompter`, :27)                                                                                                                                                                                                                                                                                                                           |
| pkg.go.dev page for the package exists (v5.1.0); no `core` page yet                                                                                            | ✅ Verified | Fetched live 2026-12-29: pkg.go.dev renders `github.com/larsartmann/cmdguard/v5/pkg/cmdguard/v5` at v5.1.0 (published Nov 11, 2026); the module proxy lists no v5.2.0 and no `github.com/larsartmann/cmdguard/core` version                                                                                                                                                                                                                                 |
| 57 documented sentinel errors (generated from the canonical fact table); 94 test funcs in `examples/taskctl`                                                   | ✅ Verified | Derived, never hand-counted (2026-12-29): `rg -c '^\|`[a-z_]+`' docs/ERROR_REFERENCE.md` = 57 (matches the generated "57 sentinels" line; the earlier pattern keyed on the Go-name column and stopped matching when the table gained an exit-code column); `grep -h 'func Test' examples/taskctl/*.go` piped to `wc -l` = 94                                                                                                                                |
| CG001-CG012 lint rule semantics (CG009 is a reserved ID with no rule)                                                                                          | ✅ Verified | `lint/rules.go` (rule ID constants) + rule `Description` fields (execute bypass, stale major, constructor panic, runtime SetVersion, duplicate version opts, execute-error reprint, missing short, missing version, hardcoded os.Exit, output battery not adopted, hand-rolled command output) — re-verified 2026-12-29 against `lint/rules.go:17-27`; CG010-CG012 exist on master only (latest published lint tag v0.4.0, 2026-11-21, carries CG001-CG008) |
| `Describe()` / hidden `describe` command contract                                                                                                              | ✅ Verified | `core/describe.go` (`ensureDescribeCommand`, :156) + `core/describe_test.go`, re-verified 2026-12-29                                                                                                                                                                                                                                                                                                                                                        |
| `AddCommands` atomic batch registration                                                                                                                        | ✅ Verified | `core/cli.go` (`AddCommands`, :472) + `core/describe_test.go` (`TestAddCommands_*`: atomicity, mixed F, name-keyed duplicates), re-verified 2026-12-29                                                                                                                                                                                                                                                                                                      |
| `ErrorHint` coverage of classified sentinels                                                                                                                   | ✅ Verified | `core/errors_facts.go` (`ErrorHint`, :394; there is no `errors_hints.go` any more) + `core/errors_hints_test.go` (coverage test), re-verified 2026-12-29                                                                                                                                                                                                                                                                                                    |
| Human `Hint:` line on errors                                                                                                                                   | ✅ Verified | `core/cli.go` (`writePlainErrorHint`, :804 — the fang-off path; `writeErrorWithHint` no longer exists) + `pkg/cmdguard/v5/errors_hints_render_test.go` + `core/errors_plain_hint_test.go`, re-verified 2026-12-29                                                                                                                                                                                                                                           |
| `NewApp` construction + registration (never returns a half-built CLI)                                                                                          | ✅ Verified | `core/cli_batteries.go` (`NewApp`, :22) + `core/cli_batteries_test.go`, re-verified 2026-12-29                                                                                                                                                                                                                                                                                                                                                              |
| Runtime enforcement of `required` / `values` / `validate`                                                                                                      | ✅ Verified | `core/flags.go` (`ValidateFlags`, :206) + `core/flags_runtime_validation_test.go`, re-verified 2026-12-29                                                                                                                                                                                                                                                                                                                                                   |
| Root-run CLIs: `WithRootHandler[T](fn)` runs the root through the full middleware chain; `WithRootCompletion(fn)` completes the root's positionals (issue #42) | ✅ Verified | `core/cli_root.go` (`WithRootHandler` :40, `WithRootCompletion` :59) + `core/cli_root_test.go`, `core/example_root_handler_test.go`, 2026-12-29 — **unreleased**                                                                                                                                                                                                                                                                                            |
| A `values` tag is listed in the flag's usage for every flag kind, plain `string` included (issue #43)                                                          | ✅ Verified | `core/type_codec.go` (`helpWithValues` :45, `tagHelpWithValues` :80, applied in `dispatchRegister` :248) + `core/type_codec_values_help_test.go`, 2026-12-29 — **unreleased**                                                                                                                                                                                                                                                                               |
| Unknown flag, missing flag value, unknown shorthand → `ErrFlagParseFailed` (issue #44)                                                                         | ✅ Verified | `core/flag_parse_errors.go` (`setupFlagErrorHook` :38, `wrapFlagParseError` :94) + `core/cli_flag_errors_test.go`, 2026-12-29 — **unreleased**                                                                                                                                                                                                                                                                                                              |
| Help transforms are re-applied to the pristine text on every `Execute` and never stack (TODO SU53)                                                             | ✅ Verified | `core/pristine_help.go` (`stashPristineHelpText`, `restorePristineHelpText`) + `core/cli.go` (`applyHelpTransforms`, :586) + `core/pristine_help_reuse_test.go`, 2026-12-29 — **unreleased**                                                                                                                                                                                                                                                                |
| Exit-code policy + testable exit seam: `ExitCodePolicy`, `WithExitCodePolicy`, `ExecuteToExit`, `ExecuteWithArgsToExit`, 1..255 clamp                          | ✅ Verified | `core/errors_exit_policy.go` (`ExitCodePolicy` :18, `ExitCode` :51, `WithExitCodePolicy` :94), `core/cli.go` (`ExecuteToExit` :849, `ExecuteWithArgsToExit` :860), `core/cli_errors_json.go` (`ExitCode` :70); contract `docs/EXIT_CODES.md`; `core/errors_exit_policy_test.go`, `core/cli_exit_seam_test.go`, 2026-12-29 — **v5.2.0-RC**                                                                                                                   |
| Test harnesses: `pkg/testutil` re-exports `core/testutil`; error-returning `Verify*` cores (issue #45)                                                         | ✅ Verified | `pkg/testutil/reexport.go`, `core/testutil/exitcode.go` (`AssertExitMatrix` :82, `VerifyExitMatrix` :107), `core/testutil/describe_golden.go` (`VerifyDescribeContract` :40) + `core/testutil/verify_test.go`, 2026-12-29 — the re-export and the `Verify*` cores are **unreleased**; the `Assert*`/`RunBinary` set is **v5.2.0-RC**                                                                                                                        |

## The mental model: one type param on the CLI, a flag struct per command

```go
cli, err := cmdguard.NewCLI("app", "App description", AppConfig{}) // T = root config

scan, err := cmdguard.NewCommand("scan", ScanFlags{}, // F = THIS command's flags
    func(ctx context.Context, cfg *AppConfig, f ScanFlags) error { ... },
    cmdguard.WithShort("Scan things"), // required under v5's default strict validation
)
b := cmdguard.NewBuilder(cli)
cmdguard.Try(b, scan, err) // queue the (value, error) pair — no ladder
err = b.Build()

cli.ExecuteAndExit(ctx) // blessed entry point
```

- `CLI[T]` — `T` is the root config struct; its fields become the root's flags.
- `Command[T, F]` — `F` is this command's OWN flag struct, parsed into the handler's
  third parameter. Commands with no own flags use `cmdguard.NoFlags{}`.
- Type params are inferred at `NewCommand` — no explicit instantiation needed.
- Parents: `NewParentCommand[T, F]("db", "Long description (required)", NoFlags{},
  cmdguard.WithSubcommands(migrate, seed))`. Subcommands must share T and F.
- Handlers receive `(ctx, *T, F)` — no positional args. Get them with
  `cmdguard.ArgsFromContext(ctx)`; cmdguard stores them automatically.
- Positional-args policy: a leaf command silently accepts unexpected positionals
  unless it carries a validator. `WithStrictPositionalArgs()` rejects undeclared
  ones (inert when an explicit validator like `WithExactArgs` is already set);
  `WithArgsPassthrough()` explicitly accepts and ignores extras
  (`core/command_options.go`; matrix pinned by `core/cli_args_strict_test.go`). Both
  flags ship since v5.1.0 (2026-11-11) — they do not exist at a v5.0.0 pin.
- Root-run CLIs (the CLI is the tool: `myapp ./path`): `cmdguard.WithRootHandler[T](fn)`
  with `fn func(ctx, *T) error` gives the root a `RunE` that runs the FULL chain
  like a registered command — context middlewares outermost, plain middlewares
  inside, handler last, `WithCleanup` hooks around it; root-level required flags
  are validated; positionals come from `ArgsFromContext(ctx)`; an argument naming
  a subcommand (`describe`, `version`) is still dispatched to it. A nil `fn`
  fails construction with `ErrMissingHandler`. `cmdguard.WithRootCompletion(fn)`
  sets the root's positional-args completion (`WithCompletion` reaches registered
  subcommands only). Without the option the root keeps printing help (issue #42;
  **unreleased**, `core/cli_root.go`).

### The Builder — no error ladder

Every `New*` constructor returns `(value, error)`. v4 code collected those errors
in a ladder; v5's `Builder` collapses it:

```go
b := cmdguard.NewBuilder(cli)
cmdguard.Add(b, listCmd)                                    // panics-free, error-collecting
cmdguard.AddParent(b, dbCmd)
cmdguard.Try(b, cmdguard.NewCommand(...), err)              // hand a raw (value, err) pair
b.Check(anotherErr)                                         // fold in any other error
err := b.Build()                                            // atomic: attach all or nothing
```

`Add`/`AddParent`/`Try` are free functions taking the builder first (they exist
because `NewCommand` returns multi-value and cannot be chained as a method
argument). `Build()` reports every failure joined (`errors.Join`) and attaches
nothing on failure; duplicate names are detected across the whole batch.

## Machine-readable contract (`describe`)

Every CLI gets a hidden `describe` command at `Execute` time; it prints a
versioned JSON contract for agents and tooling:

```bash
app describe
# {"schema_version":"1","name":"app","version":"1.0.0","flags":[...],"commands":[{"name":"scan","path":"app scan","flags":[...]}]}
```

- Programmatic: `cli.Describe() *CLIDescription` and `cli.WriteDescription(w)`.
- Flag entries carry `type`, `default`, `env` (prefix already applied), `values`
  (enums), `required`, `count`, `prompt`, `validate`, `hidden`, `inherited`, and a
  `usage` text that — like `--help` — lists a `values` tag as
  `(one of: a, b, c)` (issue #43; **unreleased**).
- The schema is additive within `schema_version`; names and meanings never change
  inside a major.
- A consumer command named `describe` wins over the built-in; `WithoutDescribeCommand()`
  opts out entirely (the programmatic API keeps working).
- v5 defaults include the batteries, so `describe`'s tree also carries the
  auto-registered `doctor` (and `version` when a CLI version is set);
  `WithoutBatteries()` gives you the lean tree.
- `long`/`example` in the contract are the PRE-TRANSFORM text: help transforms
  (glamour markdown rendering) style the live cobra fields for terminals, but
  the contract serves the original text — agents never see ANSI escapes. The live
  text is rebuilt from that snapshot on every `Execute`, so a transform never
  stacks on already-styled bytes (TODO SU53; **unreleased**, `core/pristine_help.go`).

Prefer this over scraping `--help` when driving a CLI from an agent or a test.

Pin the contract and your exit codes with the test harnesses. Import
`github.com/larsartmann/cmdguard/v5/pkg/testutil` (package `testutil`; at v5.1.0 it
holds only the generic assert/panic helpers — every harness below is
**v5.2.0-RC**). On master the package is a re-export of
`github.com/larsartmann/cmdguard/core/testutil` (**unreleased**, issue #45): types
are aliases and functions variable aliases, so either path serves.

- `testutil.AssertDescribeContract(t, cli, "testdata/describe.json")` — golden-pins
  the full JSON; regenerate with `go test -update-golden` (call
  `testutil.RegisterUpdateGoldensFlag()` from a test-package `init` so the shared
  flag registers once).
- `testutil.DescribeContractFromBinary(t, binary)` — process capture: runs the built
  executable's `describe` and returns the JSON, for consumers that test the CLI as a
  process rather than a library.
- `testutil.AssertExitMatrix(t, cli, v5.ExitCode, cases)` runs each
  `ExitCase{Name, Args, WantCode, WantErrIs}` through the CLI's in-process exit seam
  (the CLI itself is the `ExitRunner`; `v5.ExitCode` is the mapper) and asserts per
  row: the hook's code is `WantCode`, a failing run called the hook exactly once, a
  successful run never called it, and the hook agrees with `mapper(err)`.
  `AssertExitMatrixGolden` adds a committed golden (`-update-golden` rewrites it);
  `AssertNonZeroExit(t, v5.ExitCode, err)` is the handler-level check;
  `AssertFailureModesExitNonZero(t, binary, args)` and `RunBinary(t, binary, args...)`
  prove a built binary exits non-zero — the only layer that sees `os.Exit`.
- No `*testing.T` (Ginkgo/Gomega fleets): the error-returning cores
  `VerifyDescribeContract(cli, goldenPath)`, `VerifyExitMatrix(ctx, runner, mapper,
  cases)`, `VerifyExitMatrixGolden(ctx, runner, mapper, cases, goldenPath)`,
  `VerifyNonZeroExit(mapper, err)` and `VerifyFailureModesExitNonZero(ctx, binary,
  cases)` return ONE error naming every mismatching case:
  `Expect(testutil.VerifyExitMatrix(ctx, cli, v5.ExitCode, cases)).To(Succeed())`
  (**unreleased**, issue #45).
- Under a non-zero `ExitCodePolicy`, pass a mapper that applies the same policy
  (`func(err error) int { return policy.ExitCode(err, nil) }`): `v5.ExitCode` is the
  default fold, so policy-mapped rows would fail the hook-vs-mapper comparison
  (signal-mapped codes have no in-process mapper at all).
- The repo's own release gate (`scripts/pre-tag-check.sh`) runs the contract, docs,
  and website legs together — run it before tagging any cmdguard release.

## Registering many commands

`AddCommands(cli, a, b, c)` collapses the per-command error ladder into one check
and registers atomically: every command is validated and converted before any is
attached, so a failed batch leaves the CLI unchanged. Commands may have different
flags types; `T` is still type-checked. The `Builder` is the preferred v5 shape
(see above) — `AddCommands` remains for v4-style call sites and raw slices.

```go
if err := cmdguard.AddCommands(cli, listCmd, addCmd, doneCmd); err != nil {
    return err
}
```

Duplicate detection keys on the cobra command name, so `"list [path]"` and
`"list"` correctly collide.

## Production batteries — ON by default in v5

v5 turns the production defaults ON at `NewCLI`: strict command validation (every
command needs a short description), signal handling plus graceful DI shutdown,
strict config keys, actionable `Hint:` lines on errors, and the auto-registered
`doctor` command (`version` appears when `WithCLIVersion` is set). Each has an
opt-out: `WithoutStrictValidation()`, `WithoutSignalHandling()`,
`WithoutGracefulShutdown()`, `WithoutStrictConfigKeys()`, and
`WithoutBatteries()` (the master switch — drops the whole production set).
`WithBatteries()` re-enables the whole set explicitly (options apply in order), which is how v4-flavored call sites keep working.

A consumer-defined command named `version`, `doctor`, or `describe` wins.
`NewApp` combines construction with command registration and never returns a
half-built CLI:

```go
cli, err := cmdguard.NewApp("app", "My app", AppConfig{},
    func(cli *cmdguard.CLI[AppConfig]) error {
        return cmdguard.AddCommands(cli, listCmd, addCmd)
    },
    cmdguard.WithCLIVersion(version.Version),
)
if err != nil {
    return err
}
cli.ExecuteAndExit(ctx)
```

Repeated `ExecuteWithArgs` on one CLI is a supported pattern under v5 defaults:
graceful shutdown fires only when the run was signal-cancelled (never on normal
completion), and explicit teardown is `cli.Shutdown(ctx)`.

## Flag scoping — read this before claiming something is impossible

**Yes, you CAN scope a flag per-command. Three scopes exist:**

| Where the field lives                         | Scope                                                   |
| --------------------------------------------- | ------------------------------------------------------- |
| Root `T` struct (plain)                       | Persistent: inherited by EVERY subcommand               |
| Root `T` struct + `local:"true"`              | Root only — not inherited by any subcommand             |
| A command's own `F` struct (e.g. `ScanFlags`) | That command only — never inherited, rejected elsewhere |

Mechanics (all source-verified):

- Root `T` flags go through `RegisterScopedFlags` (`core/flags.go`), wired in
  `core/cli.go` `initialize`: default persistent, `local:"true"` lands on `cmd.Flags()`
  (root-only).
- Every command's `F` flags go through `RegisterFlags` → `cmd.Flags()`
  (`core/flags.go`, called at `core/cli_command.go:217`) — cobra-local, so they exist
  ONLY on that command. `noop --depth` fails with "Unknown flag: --depth" when
  `depth` lives in `ScanFlags`. That is the designed behavior, not a limitation.
  Pinned by `core/cli_flag_scoping_test.go`.
- A subcommand that needs a root-local flag opts in:
  `cli.RegisterLocalCommandFlags(cobraCmd)` registers the root's `local:"true"` flags
  on it. If the subcommand already defines a flag with the same name, its own
  definition wins.
- `hidden:"true"` hides a flag from `--help` anywhere, fully functional otherwise.

Subtleties worth knowing:

- A `local:"true"` flag's declared DEFAULT (and its `env` var, if tagged) still
  applies on commands where the flag is not registered — a default is a default
  regardless of which command runs. Only the explicit CLI value is impossible there
  (`core/flags_parse.go`, `parseFlag`; pinned by `TestParseFlags_SkipsAbsentLocalFlags`
  in `core/flags_scoped_test.go`).
- The bare root run (no subcommand) shows help and short-circuits BEFORE
  `PersistentPreRunE` parses flags into the config: root-local flags are ACCEPTED on
  the bare root, but their values only materialize in `cfg` when a command actually
  executes.

**What does NOT exist:** excluding one inherited root-persistent flag from one
specific subcommand ("persistent everywhere except `foo`"). The idiomatic fix is not
an exclusion mechanism — it is putting the flag where it belongs:

- Used by exactly one command? → that command's `F` struct.
- Used by root run + a few subcommands? → root `T` with `local:"true"` +
  `RegisterLocalCommandFlags` opt-in on each consumer.
- Genuinely global (verbosity, output, config path)? → root `T`, plain persistent.

The classic smell (seen in erraudit, 2026-10-16): stuffing every flag into the root
`AppConfig` makes them all persistent, so subcommands silently accept flags they
ignore ("dead flags"). That is a consumer-side modeling problem, not a cmdguard
limitation. Migration recipe:

1. Define the flag as a field in the consuming command's `F` struct (create the
   struct if the command used `NoFlags{}`), with the usual struct tags, e.g. a
   `DryRun bool` field tagged `flag:"dry-run"` plus `help:"..."`.
2. Move any `env`/`validate`/`values` tags along with it; keep `local:"true"` OFF —
   F-struct flags are already command-local.
3. Read the value from the handler's `flags` parameter instead of `cfg`.
4. Drop the field from root `T`. Any other command still passing the flag now gets
   the desired "Unknown flag" error instead of silent acceptance.
5. Config-file users of that key need the value re-homed (config file values feed
   root `T` defaults) — check `.yaml` consumers before migrating.

## Struct tag reference

A field becomes a flag only when it has a `flag` tag (`flag:"-"` skips it).

| Tag                      | Effect                                                                                                                                                                                                                                                                       |
| ------------------------ | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `flag:"name"`            | Flag name (required for the field to register at all)                                                                                                                                                                                                                        |
| `short:"v"`              | Single-character shorthand                                                                                                                                                                                                                                                   |
| `default:"..."`          | Default value (zero value when absent)                                                                                                                                                                                                                                       |
| `help:"text"`            | Help text                                                                                                                                                                                                                                                                    |
| `values:"a,b,c"`         | Allowed-value constraint (validated → `ErrInvalidEnum`); also rendered into the flag's usage as `(one of: a, b, c)` in `--help`, `describe` and generated docs — for every flag kind that carries it, plain `string` included, appended once (issue #43; **unreleased**)     |
| `required:"true"`        | Must be set by flag or env var; enforced after parsing (bool tag)                                                                                                                                                                                                            |
| `count:"true"`           | Counting flag (`-vvv` → 3); field must be `int` (bool tag)                                                                                                                                                                                                                   |
| `local:"true"`           | Owning command only, not inherited (bool tag)                                                                                                                                                                                                                                |
| `hidden:"true"`          | Excluded from `--help`, fully functional (bool tag)                                                                                                                                                                                                                          |
| `validate:"email,min=5"` | Rule list enforced after parsing (and against defaults at construction); the canonical rule table lives in the README “Validate Rules” section and [Type-Safe Flags guide](https://cmdguard.lars.software/guides/type-safe-flags/) — never restate counts or rule lists here |
| `env:"VAR_NAME"`         | Environment fallback (prefixable via `WithEnvPrefix`)                                                                                                                                                                                                                        |
| `prompt:"Question?"`     | Interactive prompt when missing (needs `WithPromptOnMissing` + the `prompts` sub-module)                                                                                                                                                                                     |
| `secret:"true"`          | Value is redacted to `***` in `config explain`, the contract, docs, and schemas (bool tag)                                                                                                                                                                                   |

Nested structs recurse automatically into flattened flags — EXCEPT registered value
types (`Duration`, `Port`, `Email`, `URL`, `HostPort`, `Enum`, `FilePath`, `LogLevel`,
`time.Duration`, `time.Time`), which stay atomic. `LogLevel` and `LogFormat` fields
list their built-in value sets in the usage text even without a `values` tag
(`core/type_codec.go`, `listedValues`).

Precedence (source-verified, `core/flags_parse.go` `parseFlag` + `core/cli.go`
`initialize` calling `updateTagDefaultsFromConfig`): explicit
flag → `env` → default, where the config file has already overwritten the defaults
before flags register. Effectively: flag → env → config file → tag default. Config
files (`WithConfigFile(paths...)`, JSON/YAML/TOML auto-detected, `$VAR`/`~` expanded,
missing files skipped) feed root `T` only. Every accepted key spelling (canonical field
name, flag name, case/hyphen/underscore foldings) works; strict keys are ON by default
in v5 (also part of the batteries) so unknown keys fail with `ErrConfigUnknownKey`
plus a "did you mean" suggestion — `WithoutStrictConfigKeys()` reverts to lenient.
The `config explain` command (opt-in `WithConfigExplainCommand()`) reports where each
value came from; `v5.ConfigKeys(cfg)` is the public key vocabulary.

## Error and exit contract

- cmdguard owns error display: the error prints exactly ONCE (fang when enabled,
  cobra when not). Never re-print the error returned by `Execute` — that double-prints.
- `ExecuteAndExit` is the blessed entry point. Need work after execution (flush,
  audit export, teardown)? Use `ExitCode(err)` (0 for nil) and exit yourself — but
  know that `ExitCode(err)` is the DEFAULT policy's fold: under an installed
  `ExitCodePolicy` use the seam below, which applies the policy and the cancelling
  signal.
- Prefer the testable seam over `os.Exit` (**v5.2.0-RC**): `ExecuteToExit(ctx, exit)` /
  `ExecuteWithArgsToExit(ctx, args, exit)` call the hook at most once, only on
  failure, with the CLI's mapped code; `ExecuteAndExit` is a one-line delegate
  passing `os.Exit`. At a v5.1.0 pin only `ExecuteAndExit` exists.
- A usable (`1..255`) code from an `ExitCoder` wins; a zero code means "no
  override" and any out-of-range code is ignored, so the run falls through the
  policy ladder to 1 by default (**v5.2.0-RC**: v5.1.0 only guarded the zero code).
  This matters because `os.Exit` keeps only the low 8 bits: a foreign `ExitCoder`
  returning 256 would make a FAILED CLI exit 0. `ExitCode(nil)` is still 0.
- `NewExitError(code, err)` returns an `*ExitError` for the 0-255 range;
  `ExecuteAndExit` honors `ExitCoder` implementations.
- Default exit code is 1 for EVERY failure. `WithExitCodePolicy(ExitCodePolicy{...})`
  opts into class / signal / timeout codes without changing the default
  (**v5.2.0-RC**): `ByClass` (envelope class → code, e.g. `flag`→2, `config`→78),
  `OnCancel` (`map[os.Signal]int`, e.g. SIGINT→130, SIGTERM→143), `OnTimeout`
  (e.g. 124). The zero policy keeps every failure at 1; a policy code outside
  `1..255` is ignored; precedence is first match wins: `ExitCoder` → timeout →
  signal → class → 1. `130` is a controlled exit, not a signal death. The full ladder
  is `docs/EXIT_CODES.md`; `docs/ERROR_REFERENCE.md` carries the default code per
  sentinel. Test matrices: see the harness bullets above (`AssertExitMatrix`,
  `RunBinary`, `AssertFailureModesExitNonZero`).
- Usage errors share one sentinel: an unknown flag, a missing flag value, an unknown
  shorthand and cmdguard's own parse failures all wrap `ErrFlagParseFailed`, so
  `errors.Is(err, cmdguard.ErrFlagParseFailed)` is the single test for "the user
  typed it wrong" (and `ByClass` maps them to the `flag` class); an unknown long
  flag near an accepted name also gets a "(did you mean --x?)" suggestion (issue
  #44; **unreleased**, `core/flag_parse_errors.go`).
- Reusing one CLI for several `ExecuteWithArgs` calls is safe: every `Execute`
  resets flag state and the typed config to the post-constructor snapshot, so
  flags set in an earlier run never leak into a later one (raw cobra
  escape-hatch flags of pflag's appending kinds like `intSlice` only get their
  `Changed` marker reset).
- `SilenceUsage` is true by default (no usage-on-error spam); `WithoutSilenceUsage()`
  re-enables it.
- 57 documented sentinel errors (docs/ERROR_REFERENCE.md), all `fmt.Errorf("%w: ...", sentinel)`-wrapped — reach
  them with `errors.Is`, typed errors with `errors.AsType[*T]` (Go 1.26+). Full list:
  `docs/ERROR_REFERENCE.md`.
- Human-readable errors print the error once and then a `Hint:` line when
  cmdguard knows the fix (`WithoutErrorHints()` disables it; JSON envelopes keep
  the `hint` field).
- `ErrorHint(err)` returns one actionable fix sentence per classified sentinel
  (empty when unknown). The JSON error envelope includes it as `hint`; use it in
  custom handlers instead of duplicating fix text.

## Gotchas that bite consumers

- **`PostRunE` does not run when `RunE` errors** (Cobra semantics). Hooks that must
  fire on BOTH success and error go through `WithCleanup[T](fn)` — the original error
  is never swallowed; cleanup errors join via `errors.Join`.
- `NoFlags` is a distinct named type, not an alias — compare/call with `(NoFlags{})`.
- `ConfigFromContext[T](ctx)` retrieves the resolved root config from any cobra
  command context — the escape hatch for raw cobra subcommands mixed into the tree.
- `WithPostFlagParse[T](fns...)` runs after flag parsing + config validation but
  before handlers — the replacement for hand-wrapped `PersistentPreRunE`.
- Signal handling: default in v5, cancels the context; graceful DI shutdown is also
  default and fires ONLY when the run was signal-cancelled — a normally completing
  `Execute` never tears down the scope (explicit teardown: `cli.Shutdown(ctx)`).
- Integer flags `int8`/`int16`/`int32`/`uint8`/`uint16` are range-checked → `ErrValueOutOfRange`.
- Counting flags: the field must be `int` with `count:"true"`. AGENTS.md's contributor
  guidance adds "don't reuse flag names from root config"; no test pins that rule.
- `required` is satisfied by an explicit flag or its env var; a tag default does
  not satisfy it. `describe`, `version`, `doctor`, `completion`, and `help` skip
  required enforcement so discovery always works.
- Strict validation is default in v5: every command needs a short description —
  pass `WithShort(...)` (or opt out with `WithoutStrictValidation()`).
- Help transforms (`WithHelpTransform`, e.g. the glamour sub-module) are re-applied
  to the PRISTINE `Long`/`Example` text on every `Execute` and never stack:
  terminal help is byte-identical after a second `Execute`, and `describe`/
  `GenerateDocs` always serve the unstyled original (TODO SU53; **unreleased**,
  `core/pristine_help.go`).

## Optional sub-modules (import only what you need)

Core has zero dependencies on these. Each lives at the repo root and imports as
`github.com/larsartmann/cmdguard/<name>` — directory placement is load-bearing
(moving one under `pkg/` breaks downstream `go get` while local builds still pass).

| Sub-module       | Purpose                                                       | Key API                                           |
| ---------------- | ------------------------------------------------------------- | ------------------------------------------------- |
| `glamour`        | Markdown help rendering for `WithHelpTransform[T]`            | `WithHelp()`, `WithHelpTheme(theme)`              |
| `prompts`        | huh/v2 interactive prompts for `prompt:"..."` tags            | `Register()` (wires `HuhPrompter`)                |
| `spinner`        | Terminal spinner middleware (auto-skips non-TTY stderr)       | `Middleware[T](title)`, `MiddlewareWithConfig[T]` |
| `telemetry`      | OpenTelemetry span per command                                | `Middleware[T](tracer)`, `WithTelemetry[T]`       |
| `flightrecorder` | Go 1.25+ `runtime/trace` flight recorder, zero external deps  | `WithFlightRecorder[T](cfg)`                      |
| `lint`           | cmdguard usage linter (go-finding; BuildFlow provider + CLI)  | `cmdguard-lint`, rules CG001-CG008 + CG010-CG012  |
| `schema`         | JSON Schema 2020-12 emitter for config structs (experimental) | `schema.FromConfig`/`FromCLI`/`Emit`              |

Wiring in one place (compiles against the local modules, checked 2026-12-31; full
examples: `website/src/content/docs/guides/sub-modules.mdx`):

```go
import (
	"github.com/larsartmann/cmdguard/glamour"
	"github.com/larsartmann/cmdguard/prompts"
	"github.com/larsartmann/cmdguard/spinner"
	"github.com/larsartmann/cmdguard/telemetry"
	"github.com/larsartmann/cmdguard/v5"
	"go.opentelemetry.io/otel/trace/noop"
)

prompts.Register() // once at startup: gives `prompt:"..."` tags a PromptRunner

cli, err := v5.NewCLI[AppConfig]("app", "does one thing", AppConfig{},
	glamour.WithHelp(), // markdown help; theme from GLAMOUR_STYLE
	telemetry.WithTelemetry[AppConfig](noop.NewTracerProvider().Tracer("app")),
	v5.WithMiddleware(spinner.Middleware[AppConfig]("Working...")),
)
```

cmdguard-lint rules worth knowing while writing consumers (repo-documented): CG001
execute bypass (`Execute` without exit handling), CG002 stale major version (imports
of cmdguard v1-v4 are flagged; v5 is current), CG003 constructor panic (ignoring
`New*` errors), CG004 runtime `SetVersion`, CG005 duplicate version options, CG006
re-printing the execute error, CG007 missing `WithShort` (blank help line), CG008
missing `WithCLIVersion`, CG010 `os.Exit(<literal>)` (bypasses the exit-code fold;
use `ExecuteWithArgsToExit` or `ExitCode(err)`), CG011 `NewCLI` without
`WithOutputFormat` while a command handler hand-rolls output (no `-o` flag, no
go-output formats, no JSON error envelope), CG012 a handler write site that
bypasses the output battery (`fmt`/`json`/encoder writes reachable from a handler
func literal; stderr and battery-rendering functions are exempt). CG009 is a
reserved ID with no rule. Suppress with
`//cmdguard-lint:ignore <ID> <reason>`.

Published lint tags (module proxy, checked 2026-12-29): v0.1.0 (2026-10-04),
v0.2.0, v0.2.1 and v0.3.0 (2026-11-08), v0.4.0 (2026-11-21). v0.4.0 carries
CG001-CG008 only: CG010 landed on master with the exit-code work (2026-12-07) and
CG011/CG012 sit in `lint/CHANGELOG.md`'s Unreleased section (v0.5.0 pending), so
`go run github.com/larsartmann/cmdguard/lint/cmd/cmdguard-lint@v0.4.0` cannot
report them.

## Where deeper truth lives (cmdguard repo)

- `AGENTS.md` — contributor context, design principles, full gotcha list
- `docs/QUICKSTART.md`, `docs/TUTORIAL.md` — guided walkthroughs (v5-current)
- `docs/MIGRATION_v4_v5.md` + `docs/migration_v4_v5/codemod.sh` — the v4→v5 path
- `docs/ERROR_REFERENCE.md` — the sentinel error catalog, with each sentinel's default exit code
- `docs/EXIT_CODES.md` — the exit-code contract: precedence ladder, policy, signal/timeout numbers
- `docs/adr/002-core-module-split.md` — why the engine lives in `core/` and what moved there
- `README.md` — the Flag Tags Reference (13-tag superset) and Validate Rules table (all 10 rules): the canonical surfaces other docs point at
- `docs/MIGRATION_FROM_COBRA.md`, `docs/MIGRATION_v3_v4.md` — older migration paths
- `docs/COBRA_FOOTGUNS.md` — cobra behaviors cmdguard neutralizes
- `core/flags.go`, `core/cli_command.go`, `core/cli.go`, `core/flags_parse.go` — flag
  scoping and precedence source of truth
- `core/cli_root.go`, `core/errors_exit_policy.go`, `core/flag_parse_errors.go`,
  `core/pristine_help.go`, `core/type_codec.go` — root-run handler, exit-code
  policy, the `ErrFlagParseFailed` hook, pristine help, the `values`-in-usage helper
- `core/testutil/` + `pkg/testutil/reexport.go` — the test harnesses and their
  v5.1.0 import path
- `core/cli_flag_scoping_test.go`, `core/flags_scoped_test.go` — scoping
  regression tests (end-to-end and registry-level)
- `examples/taskctl/` — flagship example (94 test functions)
- pkg.go.dev/github.com/larsartmann/cmdguard/v5/pkg/cmdguard/v5 — godoc

Most of these have rendered mirrors on the docs site ([cmdguard.lars.software](https://cmdguard.lars.software)):

- [Quick start](https://cmdguard.lars.software/getting-started/quick-start/) — the QUICKSTART/TUTORIAL walkthrough, web-rendered
- [Error handling](https://cmdguard.lars.software/guides/error-handling/) — the sentinel catalog as a guide
- [Exit codes](https://cmdguard.lars.software/guides/exit-codes/) — the EXIT_CODES contract: ladder, policy, signal/timeout numbers, the test seam
- [Migrating v4→v5](https://cmdguard.lars.software/guides/migrating-v4-to-v5/) and [migrating from Cobra](https://cmdguard.lars.software/guides/migrating-from-cobra/) — the latter includes the cobra-footgun list
- [Type-Safe Flags](https://cmdguard.lars.software/guides/type-safe-flags/) — tag + validate-rule tables and the flag scoping model
- [Contributing](https://cmdguard.lars.software/contributing/) — the AGENTS.md contributor context
- [API reference](https://cmdguard.lars.software/api-reference/) — godoc entry points

## Works with (fleet pairings)

- **go-cqrs-lite / cqrs-htmx service + cmdguard ops CLI** — the service stack owns
  the domain; a cmdguard CLI (`NewApp` + `Builder`) is the ops/admin surface over
  it: one subcommand per use case, DI-provided clients via `v5.Provide`, DI
  health checks surfaced by the auto `doctor` command. taskctl
  (`examples/taskctl/`) is the flagship pattern to copy.
- **go-aichat** — a chat back-end deserves a cmdguard-driven CLI for probing and
  ops: typed flags for model/temperature, `Enum`/`LogLevel` value types, config
  files for per-provider defaults, and `describe` so agents can drive the probe.
- **samber-do-best-practices skill** — cmdguard's `Scope` IS samber/do/v2, so the
  DO-1 → DO-6 rules apply to every service a CLI registers: audit `v5.Provide`
  registrations and their shutdown/health-checker interfaces with that skill.
- **templ-components** — a templ-components web app renders the UI; cmdguard is
  its operational twin: a `NewApp`-built admin CLI over the same DI scope, with
  `doctor` surfacing the web app's health checks.
- **stack-selection skill** — when a new project needs a CLI, its inventory
  routes to cmdguard for anything user-facing.
