# Changelog

All notable changes to the `spinner` sub-module (terminal spinner middleware
for cmdguard CLIs) are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/).
Dates are in YYYY-MM-DD format (ISO 8601).

## [Unreleased]

### Added

- Nothing yet.

## [0.3.0] - 2026-11-08

Coordinated with the cmdguard v5.0.0 release (2026-11-08, same commit). This is
a sub-module release; see the parent `CHANGELOG.md` `[5.0.0]` section for the
core changes.

### Changed

- **BREAKING: migrated the dependency from `cmdguard/v4` to `cmdguard/v5`**,
  following the module path move of the cmdguard v5.0.0 release
  (`github.com/larsartmann/cmdguard/v4` to
  `github.com/larsartmann/cmdguard/v5`, package `pkg/cmdguard/v5`).
  `Middleware[T](title)` and `MiddlewareWithConfig[T](cfg)` return
  `v5.Middleware[T]` (previously `v4.Middleware[T]`). Update import aliases
  from `v4` to `v5` (commit `5fbdb20`).
- **BREAKING: the middleware follows the `CommandInfo` to `CommandMetadata`
  rename** of cmdguard v5.0.0 (commit `3c4d64d`): the returned function has
  the signature
  `func(context.Context, *T, v5.CommandMetadata, func() error) error`. The
  parent changelog lists the rename under `[5.0.0]`, and the parent repo's
  codemod (`docs/migration_v4_v5/codemod.sh`) rewrites `CommandInfo`.
- No rename in this package: `Config`, `DefaultConfig`, `Middleware` and
  `MiddlewareWithConfig` keep their names. The other two renames of v5.0.0
  (`TypeHandler` to `TypeCodec`, `HuhRunner` to `HuhPrompter`) do not touch
  this package; outside the doc comment, `spinner.go` uses only `Middleware`
  and `CommandMetadata` from the core.
- Tests follow the rename: `TestMiddleware_NilTracerSkips` builds a
  `v5.CommandMetadata{Name: "test", Phase: v5.PhaseRun}`. The 4 test
  functions keep their names.
- Tracks `cmdguard/v5 v5.0.0`: the go.mod at the tag requires v5.0.0 and
  carries a version-scoped `replace` to `../`. The tagged commit (`56fd69b`)
  replaced the placeholder `v5.0.0-00010101000000-000000000000` and swapped
  the unversioned `replace github.com/larsartmann/cmdguard/v5 => ../` for the
  version-scoped one.
- `go.mod` also carries `replace` directives for the sibling sub-modules
  `flightrecorder` and `glamour`, and for this module's own path
  (`github.com/larsartmann/cmdguard/spinner => ../spinner`).
- No `spinner` release was tagged for the core v4.0.2, v4.1.0, v4.2.0 and
  v4.2.1 releases in between; the go.mod at those core tags required
  `cmdguard/v4 v4.0.1` (core v4.0.2), `v4.0.2` (core v4.1.0) and the
  placeholder `v4.0.0-00010101000000-000000000000` (core v4.2.0, v4.2.1).
- Dependency refreshes: `go` directive 1.26.5 to 1.27; `charm.land/lipgloss/v2`
  v2.0.5 to v2.0.6 and `golang.org/x/term` v0.45.0 to v0.47.0; indirect
  `go-output` v0.37.0 to v0.38.7, `samber-do-auditlog` v0.8.1 to v0.12.1 and
  `koanf/v2` v2.3.6 to v2.4.1. The parent changelog records the `koanf`,
  `go-output`, `samber-do-auditlog` and `lipgloss` versions under `[4.2.1]`.
  The indirect `github.com/spf13/cobra` (v1.10.2) is unchanged.

## [0.2.0] - 2026-08-06

Sub-module release, tagged on the same commit as the cmdguard v4.0.1 release:
the package now targets cmdguard v4 (breaking). See the parent `CHANGELOG.md`
for details (sections [4.0.1] and [spinner/v0.2.0]).

### Added

- First tests: `spinner_test.go` with 4 test functions (commit `f8f3ad4`,
  tests for all 5 optional sub-modules): `TestMiddleware_ReturnsNonNil`,
  `TestMiddlewareWithConfig_ReturnsNonNil`, `TestMiddleware_NilTracerSkips`
  (runs the middleware against a `bytes.Buffer` writer and asserts that
  `next` was called) and `TestConfig_DefaultValues`.

### Changed

- **BREAKING: migrated the dependency from `cmdguard/v3` to `cmdguard/v4`.**
  `Middleware[T](title)` and `MiddlewareWithConfig[T](cfg)` return
  `v4.Middleware[T]` (previously `v3.Middleware[T]`), so the returned
  middleware takes a `v4.CommandInfo` instead of a `v3.CommandInfo`. Update
  import aliases from `v3` to `v4` (commit `c4fa2b1`). No exported name was
  added or removed and no function returns a `CLIOption`, although the
  parent changelog's `[spinner/v0.2.0]` entry lists it: the public surface
  is still `Config`, `DefaultConfig`, `Middleware` and `MiddlewareWithConfig`.
- Tracks `cmdguard/v4 v4.0.1`: the go.mod at the tag requires v4.0.1 plus a
  version-scoped `replace` to `../` (commit `7dbcbf1` moved the pin from
  v4.0.0 to v4.0.1). No `spinner` release was tagged for the core v3.1.0 and
  v4.0.0 releases in between; the go.mod at those core tags required
  `cmdguard/v3 v3.0.0` (no `replace`) and `cmdguard/v4 v4.0.0`.
- Lint cleanup without behavior change (commit `da3b454`): a
  `//nolint:gochecknoglobals` comment on `defaultFrames`, explicit zero
  values (`stopOnce: sync.Once{}`, `mu: sync.Mutex{}`) in `newTextSpinner`
  to satisfy `exhaustruct`, and the test variables `mw` renamed to
  `middleware` (`varnamelen`).
- Dependency refreshes: `go` directive 1.26.4 to 1.26.5; `golang.org/x/term`
  v0.44.0 to v0.45.0; indirect `go-output` v0.30.1 to v0.37.0 and
  `samber-do-auditlog` v0.4.0 to v0.8.1. The direct dependency
  `charm.land/lipgloss/v2` (v2.0.5) is unchanged, and so is the indirect
  `github.com/spf13/cobra` (v1.10.2). The go.mod gains the indirect
  `koanf/v2` (v2.3.6).

### Fixed

- The tag message and the parent `CHANGELOG.md` (`[spinner/v0.2.0]`) report
  `sync.Once` and `sync.Mutex` added to `textSpinner` for a concurrency-safe
  stop as the fix of this release. Both fields (`stopOnce`, `mu`) already
  existed at v0.1.0; the diff to this tag only initializes both explicitly
  in `newTextSpinner` (commit `da3b454`). `Stop()` is unchanged: it still
  runs once, guarded by `stopOnce`, and clears the line under `mu`.

## [0.1.0] - 2026-07-07

Initial release of the `spinner` optional sub-module, extracted from cmdguard
v3.0.0.

### Added

- One of the 5 optional sub-modules extracted in cmdguard v3.0.0 (`glamour`,
  `manpage`, `prompts`, `spinner`, `telemetry`); core has zero dependencies on
  them (parent changelog, `[3.0.0]`). The middleware started in core v2 as
  `SpinnerMiddleware[T]` with `SpinnerConfig` (`pkg/cmdguard/v2/spinner.go`,
  commit `7b5d732`); commit `548aaa4` (2026-07-06) added the standalone
  module at `pkg/cmdguard/spinner/` under the names below and deleted the
  core v2 files.
- Terminal spinner middleware for cmdguard via `charm.land/lipgloss/v2`
  (v2.0.5) and `golang.org/x/term` (v0.44.0); the frame is styled with
  lipgloss in the color `#00D7FF`.
- `Middleware[T](title)`: a middleware for the `WithMiddleware[T]()` hook
  that displays a terminal spinner in front of the title while the command
  handler runs. The spinner writes to stderr and is cleared when the
  command completes.
- `MiddlewareWithConfig[T](cfg)`: the same spinner built from a `Config`
  with the fields `Title`, `Writer`, `Frames` and `Interval`.
  `DefaultConfig(title)` presets `os.Stderr`, ten braille frames and an
  interval of 100ms.
- Auto-skips when not a TTY: if the writer is not a terminal, the middleware
  calls `next()` without starting a spinner. The same applies when `Writer`
  is nil, `Interval` is not positive or `Frames` is empty.
- Import path `github.com/larsartmann/cmdguard/spinner`. The directory sits at
  the repository root; commit `9768db9` moved it there from
  `pkg/cmdguard/spinner/` so the module resolves for external consumers.
- Tracks `github.com/larsartmann/cmdguard/v3 v3.0.0`: the go.mod at the tag
  pins the real v3.0.0 and carries no `replace` directive. Commit `22c25cb`
  (the tagged commit) replaced the placeholder
  `v3.0.0-00010101000000-000000000000` and dropped the `replace` to the
  parent module so `go get` resolves for consumers. `go` directive 1.26.4.
- No tests in this release: the tag contains `go.mod`, `go.sum` and
  `spinner.go` only.
