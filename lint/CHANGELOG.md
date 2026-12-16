# Changelog

All notable changes to the `lint` sub-module (the cmdguard usage linter) are
documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/).
Dates are in YYYY-MM-DD format (ISO 8601).

## [Unreleased]

### Added

- **CG011 `output battery not adopted`** (warning): fires at a `NewCLI`/`NewApp`
  call that passes no `WithOutputFormat` while a command handler reaches a
  hand-rolled write — the crm shape (14 commands, stdlib `encoding/json/v2`
  receipts, no `-o` flag, no go-output formats, no JSON error envelope). The
  write evidence must be reachable from a handler func literal through
  same-package calls by name, so a consumer that prints outside its commands
  (log setup, LSP transports, tool-protocol output) while its commands render
  nothing stays unflagged. Skips spread option arguments and accepts either
  option spelling (`WithOutputFormat`, `WithOutputFormatName`).
- **CG012 `hand-rolled command output`** (warning): fires at each hand-rolled
  write site reachable from a `NewCommand`/`NewParentCommand` handler func
  literal — `fmt.Print*`/`fmt.Fprint*`, `json.MarshalWrite`/`json.NewEncoder`
  (stdlib `encoding/json` and `encoding/json/v2`), yaml/xml/gob encoders,
  `text/tabwriter.NewWriter`, raw `w.Write(...)` relays and `io.Copy` of a
  response body. Writes to `os.Stderr` and `io.Discard` are exempt (the
  construction-error channel and the drain sink), and a function that renders
  through the output battery (`OutputResult`/`OutputTable` or go-output's
  `RenderUnknown`/`RenderTable`/`WriteRendered`) contributes none of its
  sites — CG011 alone is silenced by a cosmetic `WithOutputFormat`; CG012
  keeps the conversion honest after the opt-in. False-positive budget: 0 on
  the negative corpora (cmdguard itself, examples/taskctl, erraudit,
  go-structure-linter, branching-flow).
- Handler reachability machinery shared by both rules: a per-directory-group
  call graph over package-level functions reached by bare-identifier calls
  from handler literals (cross-file hops traced, the CG003/CG004/CG006 name
  tracing discipline applied to call graphs). Built once in `analyze` and
  cached with the rest of the analysis.

### Fixed

- **Suppression directives stack on one line.** The per-line directive map was
  last-write-wins, so a trailing `//cmdguard-lint:ignore CG011 ...` on a line
  that also carries a finding suppressed by the directive directly above (the
  migration roundtrip fixture's CG008) erased that rule's suppression. The
  line map now holds a set of rule IDs; covered by
  `TestSuppressionDirectivesStackOnOneLine`.

## [0.4.0] - 2026-11-21

### Fixed

- **Dot-imported cmdguard constructors are now traced.** Under a dot import
  of a cmdguard core package, constructor calls carry no selector
  (`NewCLI(...)` is a bare identifier in file scope), so the constructor
  tracing behind CG003 (panic on a cmdguard constructor error) saw none of
  them. A bare-identifier call now matches when THIS file dot-imports a
  cmdguard core package (a dot import makes every bare name unambiguous
  file scope); files without such an import are unaffected, and blank
  imports are skipped without crashing. Covered by
  `TestDotImport_BareConstructorsAreTraced` and
  `TestBlankImport_IsSkippedWithoutCrash`.

### Changed

- **Registry rules now report coverage evidence.** `treeWalkingRule`
  implements the go-linter-sdk `CoverageReporter` interface, so registry
  reports carry real `filesScanned` (the parsed-file count from the shared
  analyze walk — clean files included, generated and unparseable excluded)
  instead of a meaningless zero that fleet dashboards cannot distinguish
  from "scanned nothing". `NewRegistry` registers the addressable wrappers;
  `AllRules` returns plain `linter.RuleFunc` values built from them (a
  coverage lookup needs the addressable wrapper, so a bare `RuleFunc` value
  can never carry it).
- Tracks `cmdguard/v5 v5.1.0` and `go-linter-sdk v0.6.1` (release-shape
  go.mod: real pin + version-scoped replace, the v0.3.0 pattern).

## [0.3.0] - 2026-11-08

### Changed

- **`CurrentMajor` bumped to `"v5"`** — CG002 (stale major) now flags
  `github.com/larsartmann/cmdguard/v1`–`/v4` imports as stale and accepts
  `/v5` as current. Shipping this to the BuildFlow fleet nudges every
  consumer to the v5 module path at lint time.
- Tracks `cmdguard/v5 v5.0.0` (release-shape go.mod: real pin +
  version-scoped replace).

## [0.2.1] - 2026-11-08

### Fixed

- **Rules now detect generic instantiations.** `v4.NewCLI[Config](...)`,
  `v4.NewCommand[C, F](...)`, and package-level `var cli, err =
  v4.NewCLI[T](...)` wrap the called selector in type arguments
  (`IndexExpr`/`IndexListExpr`); every rule (CG001–CG008) and the cross-file
  name tracing previously saw through none of them, so consumers using
  cmdguard's recommended generic entry points were unlinted. A new
  `selectorExprOf` helper unwraps the type arguments at all four extraction
  sites, with regression tests for single- and two-type-parameter calls,
  cross-file constructor-error tracing, and the non-generic forms.

Dogfooding the fix immediately caught one previously invisible CG008
violation (`examples/config-explain`), which gained `WithCLIVersion`.

## [0.2.0] - 2026-11-08

Second release of the `lint` sub-module: ships the baseline ratchet, cross-file
name tracing, provider options, and the CG007/CG008 end-goal baseline rules.

### Added

- **Baseline/ratchet mode.** `--write-baseline` snapshots current findings into
  `.cmdguard-lint-baseline.json`; subsequent runs fail only on findings beyond
  the baseline (per rule+file, line-drift tolerant, stale entries reported so
  the ratchet can tighten). Library surface:
  `LoadBaseline`/`WriteBaseline`/`ApplyBaseline`.
- **Cross-file name tracing for CG003/CG004/CG006.** Package-level CLI
  variables, Execute errors, and constructor errors are unioned per directory
  group (test files never merge with prod files; function-local names never
  leak), so a constructor in one file plus its misuse in another is caught.
  FP budget held: cmdguard itself and examples stay at 0 findings.
- **Provider options.** The BuildFlow provider declares `enable` and `disable`
  (comma-separated rule IDs, same semantics as the CLI flags via the new
  `lint.FilterByIDs`).
- **Generated README rule table.** `rules --markdown` emits the rule table from
  `allRuleDefs()`; `rules_table_test.go` fails the build when the README
  section drifts.
- **CG007 missing short description, CG008 missing CLI version.** The
  end-goal baseline: a command without `WithShort` renders as a blank help
  line, and a CLI without `WithCLIVersion` cannot identify its build. Both are
  warnings, skip `_test.go` files and calls with spread option lists, and are
  suppressible with the usual `//cmdguard-lint:ignore`.

### Changed

- Dependency updates: go-finding v1.15.1, go-finding/toolsdk v1.16.0,
  go-linter-sdk v0.4.0, cmdguard v4 core pinned to v4.2.1.

## [0.1.0] - 2026-10-04

First release of the `lint` sub-module: a usage linter for cmdguard-based CLIs.

### Added

- 6 syntactic rules (CG001–CG006): execute bypass (`fang.Execute` around
  cmdguard), stale major import, constructor panic (`MustNew*`), runtime
  `SetVersion`, duplicate version options, execute-error reprint
- Pure `go/parser` AST walk — no type info, no build required
- BuildFlow provider (`lint/provider`, toolsdk spec `cmdguard-lint`, module
  fan-out)
- Dogfood CLI `cmd/cmdguard-lint` (built with cmdguard v4 itself) with text,
  JSON, and SARIF 2.1.0 output (round-trips via `finding.FindingsFromSARIF`)
- Suppressions: `//cmdguard-lint:ignore <ID> <reason>` (reason required) on the
  finding line or the line above
- Per-directory memoized analysis with `ClearCache()` for long-lived processes
- `CurrentMajor` constant tracks the latest cmdguard major for CG002
- Validated: timesheets corpus 18/18 findings at hand-audited locations, 0
  false positives on cmdguard/erraudit/go-structure-linter/branching-flow
