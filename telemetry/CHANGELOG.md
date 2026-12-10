# Changelog

All notable changes to the `telemetry` sub-module (OpenTelemetry middleware for
cmdguard CLIs) are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/).
Dates are in YYYY-MM-DD format (ISO 8601).

## [Unreleased]

### Added

- Nothing yet.

## [0.3.0] - 2026-11-08

Third release of the `telemetry` sub-module: the `CommandMetadata` rename and
the move to cmdguard v5. Coordinated with the cmdguard v5.0.0 release
(2026-11-08, same commit); the core side is in the parent `CHANGELOG.md`,
section [5.0.0].

### Changed

- **BREAKING: the tracked core moves from `cmdguard/v4` to `cmdguard/v5`.**
  `Middleware[T]` returns `v5.Middleware[T]` (previously `v4.Middleware[T]`)
  and `WithTelemetry[T]` returns `v5.CLIOption` (previously `v4.CLIOption`)
  and wraps `v5.WithMiddleware`. The package imports the core as
  `v5 "github.com/larsartmann/cmdguard/v5/pkg/cmdguard/v5"` (commit
  `5fbdb20`). Update import aliases from `v4` to `v5`.
- **BREAKING: the `info` parameter is `v5.CommandMetadata`** (previously
  `v4.CommandInfo`), following the core rename `CommandInfo` to
  `CommandMetadata` of cmdguard v5.0.0 (parent CHANGELOG, [5.0.0], "BREAKING:
  renames"; commit `3c4d64d`). The struct keeps the four fields this package
  reads: `Name`, `FullPath`, `Phase` and `HasRunE`.
- `Middleware` and `WithTelemetry` keep their names, and span naming,
  attributes and error recording are unchanged: between the two tags,
  `telemetry.go` differs only in the import alias and the `CommandMetadata`
  type. The two other renames of v5.0.0, `TypeHandler` to `TypeCodec` and
  `HuhRunner` to `HuhPrompter`, are identifiers this package does not
  reference.
- Tests follow the rename: `telemetry_test.go` imports the core as `v5` and
  builds `v5.CommandMetadata{Name: "test", Phase: v5.PhaseRun}`; the four
  test functions keep their names.
- Tracks `cmdguard/v5 v5.0.0`: the go.mod at the tag requires v5.0.0 and
  carries a version-scoped `replace` to `../`. The tagged commit (`56fd69b`)
  replaced the development-time shape (placeholder
  `v5.0.0-00010101000000-000000000000` plus an unversioned `replace`) with
  the published pin.
- `go.mod` also gains `replace` directives for the sibling sub-modules
  `flightrecorder`, `glamour` and `spinner` (`=> ../<name>`, unversioned).
- No `telemetry` release was tagged for the core v4.0.2, v4.1.0, v4.2.0 and
  v4.2.1 releases in between; untagged commits of this directory tracked
  `cmdguard/v4` at v4.0.2, v4.1.0 and v4.2.0.
- Dependency refreshes: `go` directive 1.26.5 to 1.27;
  `go.opentelemetry.io/otel` and `go.opentelemetry.io/otel/trace` v1.45.0 to
  v1.47.0; indirect `go-output` v0.37.0 to v0.38.7, `samber-do-auditlog`
  v0.8.1 to v0.12.1, `koanf/v2` v2.3.6 to v2.4.1, `charm.land/lipgloss/v2`
  v2.0.5 to v2.0.6, `go-branded-id` v0.5.1 to v0.7.1, `go-error-family`
  v0.10.0 to v0.12.0, `go-atomic-write` v0.4.1 to v0.6.1, and
  `golang.org/x/sync`, `x/sys`, `x/term`, `x/text` to v0.24.0, v0.49.0,
  v0.47.0 and v0.43.0.

## [0.2.0] - 2026-08-06

Second release of the `telemetry` sub-module: the OpenTelemetry middleware on
cmdguard v4, now with tests. Sub-module release, tagged on the same commit as
the cmdguard v4.0.1 release: the package now targets cmdguard v4 (breaking).
See the parent `CHANGELOG.md` for details (sections [4.0.1] and
[telemetry/v0.2.0]). The GitHub release page was published on 2026-11-08,
together with 0.3.0.

### Added

- First tests: `telemetry_test.go` with 4 test functions (commit `f8f3ad4`,
  tests for all 5 optional sub-modules): `TestMiddleware_ReturnsNonNil`,
  `TestMiddleware_NilTracerCallsNext`, `TestMiddleware_NoopTracerCallsNext`
  and `TestWithTelemetry_ReturnsNonNil`. The tracers come from
  `go.opentelemetry.io/otel/trace/noop`; commit `da3b454` (golangci-lint
  cleanup) switched the tests from `trace.NewNoopTracerProvider()` to
  `noop.NewTracerProvider()`.

### Changed

- **BREAKING: migrated the dependency from `cmdguard/v3` to `cmdguard/v4`.**
  `Middleware[T]` returns `v4.Middleware[T]` (previously `v3.Middleware[T]`)
  and takes `v4.CommandInfo` (previously `v3.CommandInfo`);
  `WithTelemetry[T]` returns `v4.CLIOption` (previously `v3.CLIOption`) and
  wraps `v4.WithMiddleware`. Update import aliases from `v3` to `v4`. Commit
  `c4fa2b1` (v4 package introduced as parallel evolution of v3); the parent
  CHANGELOG records the migration under [telemetry/v0.2.0].
- Tracks `cmdguard/v4 v4.0.1`: the go.mod at the tag requires v4.0.1 plus a
  version-scoped `replace` to `../` (the tagged commit `7dbcbf1` moved the
  pin from v4.0.0 to v4.0.1).
- No `telemetry` release was tagged for the core v3.1.0 and v4.0.0 releases in
  between; untagged commits of this directory tracked `cmdguard/v3` at v3.1.0
  and `cmdguard/v4` at v4.0.0.
- Dependency refreshes: `go` directive 1.26.4 to 1.26.5;
  `go.opentelemetry.io/otel` and `go.opentelemetry.io/otel/trace` v1.44.0 to
  v1.45.0 (commit `bf2124e`); indirect `go-output` v0.30.1 to v0.37.0,
  `samber-do-auditlog` v0.4.0 to v0.8.1, `go-branded-id` v0.3.1 to v0.5.1,
  and `golang.org/x/sync`, `x/sys`, `x/term`, `x/text` to v0.22.0, v0.47.0,
  v0.45.0 and v0.40.0.
- New indirect entries in go.mod: the koanf config-loading family added with
  the v4 go.mod update (commit `fbaa233`): `koanf/v2 v2.3.6`, its json, toml
  and yaml parsers and `koanf/maps`, `go-viper/mapstructure/v2 v2.5.0`,
  `mitchellh/copystructure`, `mitchellh/reflectwalk`,
  `pelletier/go-toml v1.9.5`, `go.yaml.in/yaml/v3 v3.0.5`; plus
  `gofrs/flock v0.13.0`, `go-atomic-write v0.4.1`, `go-error-family v0.10.0`
  and `go-ndjson v0.0.1`.

## [0.1.0] - 2026-07-07

Initial release of the `telemetry` optional sub-module, extracted from cmdguard
v3.0.0: OpenTelemetry middleware that starts one span per command execution
phase. The tag (`22c25cb`) sits six commits after the core `v3.0.0` tag
(`f9a4d7c`), on the same day.

### Added

- One of the 5 optional sub-modules extracted in cmdguard v3.0.0 (`glamour`,
  `manpage`, `prompts`, `spinner`, `telemetry`); core has zero dependencies on
  them (parent changelog, `[3.0.0]`). Commit `3541134` (2026-07-06, `feat:
  extract telemetry into optional sub-module`) created the module's `go.mod`
  and moved the middleware out of the core package.
- Import path `github.com/larsartmann/cmdguard/telemetry`. It requires
  `github.com/larsartmann/cmdguard/v3 v3.0.0` and the two OpenTelemetry API
  modules `go.opentelemetry.io/otel` and `go.opentelemetry.io/otel/trace`
  (both v1.44.0); `go` directive 1.26.4. No SDK or exporter ships with it:
  the caller passes the `trace.Tracer` (the doc example uses
  `otel.Tracer("myapp")`).
- `Middleware[T](tracer)`: returns a `v3.Middleware[T]` that starts one span
  per command execution phase. The span is named `<name> <phase>`, or
  `<full path> <phase>` when the command has a `FullPath` (`deploy pre-run`,
  `deploy run`, `deploy post-run`), with span kind `trace.SpanKindServer` and
  the attributes `command.name`, `command.phase` and `command.has_handler`
  plus `command.fullpath` when set. A nil tracer skips tracing and calls
  `next()` directly; an error returned by the handler is recorded on the span
  (`span.RecordError`, status `codes.Error`).
- `WithTelemetry[T](tracer)`: a CLI option that registers the middleware via
  `v3.WithMiddleware`. It is generic to instantiate `Middleware[T]` but
  returns the non-generic `v3.CLIOption` (commit `a704611`, which changed the
  return type from `v3.CLIOption[T]`).
- Known limit: the span context does not reach the handler. The middleware
  calls `next()` with no context argument, as the plain `v3.Middleware[T]`
  signature defines it (`next func() error`). AGENTS.md lists moving the
  middleware to `WithContextMiddleware[T]` as future work.
- No test file at this tag: the directory holds `go.mod`, `go.sum` and
  `telemetry.go` only. The first tests arrived in 0.2.0.

### Fixed

- **The module path resolves for external consumers.** The module declared
  `github.com/larsartmann/cmdguard/telemetry` but lived at
  `pkg/cmdguard/telemetry/`. Commit `9768db9` moved the directory to the repo
  root `telemetry/` (a `git mv`, history preserved).
- **Real `v3.0.0` requirement, `replace` directive dropped.** `go.mod`
  required `cmdguard/v3` at the placeholder
  `v3.0.0-00010101000000-000000000000` with
  `replace github.com/larsartmann/cmdguard/v3 => ..`; a `replace` is ignored
  downstream. The tagged commit (`22c25cb`) requires the published `v3.0.0`
  and removes the `replace`, so the go.mod at the tag carries no `replace`
  directive.
