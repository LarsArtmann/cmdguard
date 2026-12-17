# Changelog

All notable changes to the `core` module (the dependency-slim typed-flag
engine) are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/).
Dates are in YYYY-MM-DD format (ISO 8601).

## [Unreleased]

### Added

- Nothing yet.

## [0.1.0] - 2026-12-17

First release of the module. It carries the engine that lived in
`github.com/larsartmann/cmdguard/v5` up to v5.1.0; the split is recorded in
ADR-002 (`docs/adr/002-core-module-split.md` in the repository).

### Added

- **Command trees:** `core.NewCLI`, `core.NewApp` and `core.NewBuilder` with
  `Add`/`AddParent`/`Try`/`Check`/`Build`; typed leaf and parent commands
  (`NewCommand`, `NewParentCommand`, `AddCommand`, `AddCommands`); every
  constructor returns an error, none panics.
- **Typed flags from struct tags:** `flag`, `short`, `default`, `help`, `env`,
  `required`, `values`, `validate`, `count`, `prompt`, `local`, `hidden`,
  `secret`, with run-time enforcement of `required`, `values` and `validate`,
  `min`/`max` bounds, counting flags, scoped and hidden flags, and typo
  suggestions.
- **Custom flag types:** `Duration`, `Enum`, `LogLevel`, `LogFormat`, `URL`,
  `Email`, `Port`, `FilePath`, `HostPort`, and the `TypeCodec` registry for
  consumer-defined types.
- **Config files:** any format through the `ConfigFileLoader` interface
  (`WithConfigFileLoader`), strict unknown-key checking, nested structs, and
  `config explain` for the source of every field. The batteries-on module
  `github.com/larsartmann/cmdguard/v5` ships the JSON, YAML and TOML loader
  (`WithConfigFile`).
- **Dependency injection** on `samber/do/v2`: scoped services, clone and
  override for tests, health checks, and graceful shutdown on SIGINT and
  SIGTERM.
- **Middleware and hooks:** `Middleware[T]`, `ContextMiddleware[T]`, cleanup
  hooks that also fire when a handler fails, pre-run, post-run and
  post-flag-parse hooks.
- **Error contract:** sentinels resolvable with `errors.Is`, the
  machine-readable `describe` contract, one hint per sentinel, stable
  `error_code` values, `ExitCodePolicy`, and the testable exit seam
  (`ExecuteToExit`, `ExecuteWithArgsToExit`).
- **Batteries on by default:** strict validation, signal handling with
  graceful DI shutdown, strict config keys, error hints, `doctor`, `version`
  when a version is set, and `describe`; each has a `Without*` opt-out.
- **Shell completion** (`WithCompletion`, `WithValidArgs`), documentation
  generation (`GenerateDocs`), and the `core/testutil` package for consumer
  contract tests (describe goldens, exit matrices, the dead-sentinel scan).
- **Dependency budget:** `github.com/spf13/cobra`, `github.com/spf13/pflag`
  and `github.com/samber/do/v2` only; the standard library's `encoding/json`
  everywhere, so a consumer needs no `GOEXPERIMENT`.
