# Changelog

All notable changes to the `flightrecorder` sub-module (Go runtime
execution-trace snapshots for cmdguard CLIs) are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/).
Dates are in YYYY-MM-DD format (ISO 8601).

## [Unreleased]

### Added

- First post-release tests: `capture_survives_test.go` with
  `TestMiddleware_ErrorCaptureSurvivesExecuteReturn` (commit `e72651f`,
  refined in `22d85ea` and `dbb9846` the same day). It pins the
  `context.WithoutCancel` contract of the 2026-11-08 fix (see [0.2.0]):
  under v5's default signal handling the run context is cancelled when
  `Execute` returns, and the error-triggered snapshot must still land.
- `dead_sentinels_test.go` with `TestNoDeadSentinels` (commit `c71f028`):
  a module-local instance of the dead-sentinel tripwire guarding
  `ErrAlreadyStarted` and `ErrNotEnabled` against the declared-but-unwired
  scaffold-rot bug class, running the shared detection logic from
  `testutil.FindDeadSentinels`.
- MIT `LICENSE` file (commit `c2e1360`).

### Changed

- The shared test helpers moved from the root module's `pkg/testutil` to
  `core/testutil` (commit `bf40bcb`, the 2026-12-16 helper relocation).
  `dead_sentinels_test.go` now imports
  `github.com/larsartmann/cmdguard/core/testutil`, and `go.mod` gains
  `github.com/larsartmann/cmdguard/core v0.1.0` plus the local
  `replace => ../core` — a require this module needs only for its tests;
  `recorder.go` itself stays stdlib-only.
- Tracks `cmdguard/v5 v5.1.0`: the require moved from v5.0.0 to v5.1.0
  (commit `4e17924`, which also dropped a transient `toolchain go1.27.3`
  line added by `695a204`).
- Dependency refreshes: `go-atomic-write` v0.6.1 to v0.6.2,
  `samber-do-auditlog` v0.12.1 to v0.12.3 and `xo/terminfo` v1.3.0 to
  v1.3.1 (commit `143d7fe`); `go-branded-id` v0.7.1 to v0.8.0
  (commit `ef92a83`); `pflag` v1.0.10 to v1.1.0 (commit `a38a99f`);
  `fang/v2` v2.0.1 to v2.1.0, `lipgloss/v2` v2.0.6 to v2.1.1 with the new
  `charm.land/tone v0.2.0`, `go-output` v0.38.7 to v0.39.1, and
  `golang.org/x/sync`, `x/sys`, `x/term`, `x/text` to v0.25.0, v0.51.0,
  v0.49.0 and v0.44.0 (commit `ef2b322`).

## [0.2.0] - 2026-11-08

Second release of the `flightrecorder` sub-module: the move to cmdguard v5
plus the fix that makes background captures survive `Execute` returning.
Coordinated with the cmdguard v5.0.0 release (2026-11-08, same commit
`56fd69b`, which also carries telemetry 0.3.0); the core side is in the
parent `CHANGELOG.md`, section [5.0.0].

### Added

- Two godoc examples for the writer-based API:
  `ExampleRecorder_CaptureToWriter` and `ExampleWithFlightRecorderRecorder`
  (commit `854abd3`).
- `TestTraceSnapshot_IsParseableByGoToolTrace` in `recorder_test.go`
  (commit `4ea6795`): every snapshot file must be parseable by
  `go tool trace`.
- Benchmark modernization (commit `331e5f4`): `BenchmarkNew`,
  `BenchmarkMiddleware_Overhead` and `BenchmarkCapture` moved from
  `for range b.N` to the Go 1.24+ `for b.Loop()` form, with log spam
  suppressed via a no-op `Config.Log`.

### Changed

- **BREAKING: the tracked core moves from `cmdguard/v4` to `cmdguard/v5`.**
  `Middleware[T]` returns `v5.Middleware[T]` (previously `v4.Middleware[T]`)
  and takes `v5.CommandMetadata` (previously `v4.CommandInfo`);
  `WithFlightRecorder[T]` and `WithFlightRecorderRecorder[T]` return
  `v5.CLIOption` (previously `v4.CLIOption`) and wrap `v5.WithMiddleware`.
  Update import aliases from `v4` to `v5` (commits `5fbdb20` and
  `3c4d64d`, the same v5.0.0 scaffold commits the telemetry sub-module
  tracks).
- Tracks `cmdguard/v5 v5.0.0`: the go.mod at the tag requires v5.0.0 and
  carries the version-scoped `replace` to `../`, plus unversioned
  `replace` directives for this module itself (`=> ../flightrecorder`)
  and the sibling sub-modules `glamour` and `spinner`.
- `go` directive 1.26.5 to 1.27. Dependency refreshes: `lipgloss/v2`
  v2.0.5 to v2.0.6, `koanf/v2` v2.3.6 to v2.4.1, `go-output` v0.37.0 to
  v0.38.7, `samber-do-auditlog` v0.8.1 to v0.12.1, `go-atomic-write`
  v0.4.1 to v0.6.1, `go-branded-id` v0.5.1 to v0.7.1, `go-error-family`
  v0.10.0 to v0.12.0, and `golang.org/x/sync`, `x/sys`, `x/term`,
  `x/text` to v0.24.0, v0.49.0, v0.47.0 and v0.43.0.
- No `flightrecorder` release was tagged for the cmdguard v4.0.1, v4.0.2,
  v4.1.0 and v4.2.0 releases in between; untagged commits of this
  directory tracked `cmdguard/v4` at v4.0.1, v4.0.2 and v4.2.0 pins
  (commits `e29b5c0`, `1479b5b`, `7ab3f21`).

### Fixed

- **Error- and slow-triggered snapshots survive `Execute` returning.**
  The background capture goroutine used the request context, but v5's
  signal handling cancels that context on every run's exit, so the capture
  raced the cancellation and could write nothing. `evaluateCapture` now
  detaches it with `context.WithoutCancel` — values kept, cancellation
  dropped (commit `3cdcdbb`). The regression test arrived after the tag
  (see [Unreleased]).

## [0.1.0] - 2026-08-06

Initial release of the `flightrecorder` optional sub-module: continuous
execution-trace buffering on the Go 1.25+ stdlib
`runtime/trace.FlightRecorder`, with slow-command and error capture
middleware. Created by commit `ba818e3` (2026-08-01) as the sixth
workspace module; the tag sits on `a5fc2f2`, between cmdguard v4.0.0 and
the v4.0.1 release tagged the same day (`7dbcbf1`, which also carries
telemetry 0.2.0).

### Added

- Import path `github.com/larsartmann/cmdguard/flightrecorder`. It
  requires `github.com/larsartmann/cmdguard/v4 v4.0.0` with a
  version-scoped `replace` to `../`; `go` directive 1.26.5. The recorder
  itself is stdlib-only (`recorder.go` imports nothing outside the
  standard library, `runtime/trace` included); cmdguard is the only
  direct dependency and every other go.mod entry is indirect. At most one
  flight recorder may be active per process (a `runtime/trace`
  constraint).
- `Config` with `MinAge` (default 5s), `MaxBytes` (10 MiB),
  `CaptureOnSlow` (true), `SlowThreshold` (100ms), `CaptureOnError`
  (false), `OutputDir` (empty resolves to `os.TempDir()`),
  `FilenamePrefix` ("cmdguard") and `Log` (nil writes to stderr);
  `DefaultConfig()` returns these defaults and `New` applies them while
  preserving explicit values.
- `Recorder` lifecycle: `Start`/`Stop`/`Enabled` (restart after `Stop`
  works; double start returns the `ErrAlreadyStarted` sentinel; `Stop`
  waits for in-flight captures), `WriteTo` for the raw buffer, `Capture`
  writing a sanitized `{prefix}-{command}-{reason}-{timestamp}.trace`
  file (creates `OutputDir`, falls back to the temp dir, rejects a
  cancelled context), and `CaptureToWriter` for piping snapshots without
  touching the filesystem. Disabled operations return the `ErrNotEnabled`
  sentinel. `CaptureReason` constants: `slow` and `error`.
- `Middleware[T](rec)`: returns a `v4.Middleware[T]` that lazily starts
  the recorder on first execution, evaluates capture conditions only in
  the run phase, captures on slow or error (error takes precedence) and
  writes the snapshot from a background goroutine.
  `WithFlightRecorder[T]` and `WithFlightRecorderRecorder[T]` wrap it as
  `v4.CLIOption` via `v4.WithMiddleware`.
- Test suite: 25 `recorder_test.go` tests, 13 `middleware_test.go` tests,
  3 `integration_test.go` tests (`TestIntegration_CaptureOnCommandError`,
  `TestIntegration_CaptureOnSlow`, `TestIntegration_NoCaptureOnSuccess`),
  3 godoc examples, `FuzzSanitizeFilename` and 3 benchmarks
  (`BenchmarkNew`, `BenchmarkMiddleware_Overhead`, `BenchmarkCapture`).
