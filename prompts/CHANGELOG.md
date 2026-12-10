# Changelog

All notable changes to the `prompts` sub-module (interactive prompts for
cmdguard via charm.land/huh/v2) are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/).
Dates are in YYYY-MM-DD format (ISO 8601).

## [Unreleased]

### Added

- Nothing yet.

## [0.3.0] - 2026-11-08

Third release of the `prompts` sub-module: the `HuhPrompter` rename, tracking
cmdguard v5.0.0. Coordinated with the cmdguard v5.0.0 release (2026-11-08,
same commit); the core side is in the parent repo CHANGELOG, section [5.0.0].

### Changed

- **BREAKING: `HuhRunner` is renamed to `HuhPrompter`.** The struct and its
  three methods (`PromptString`, `PromptSelect`, `PromptConfirm`) now live
  on `*HuhPrompter`, and `Register()` passes `&HuhPrompter{}` to the core.
  The core interface keeps its name: `HuhPrompter` implements
  `v5.PromptRunner`. The parent CHANGELOG lists this among the breaking
  renames of cmdguard v5.0.0, and the parent repo's codemod
  (`docs/migration_v4_v5/codemod.sh`) rewrites it.
- **BREAKING: the tracked core moves from `cmdguard/v4` to `cmdguard/v5`.**
  Tracks `cmdguard/v5 v5.0.0` (go.mod: real pin plus a version-scoped
  `replace` to `../`). The package imports the core as
  `v5 "github.com/larsartmann/cmdguard/v5/pkg/cmdguard/v5"` and `Register()`
  calls `v5.SetPromptRunner`. The sub-module's own module path is unchanged
  (`github.com/larsartmann/cmdguard/prompts`).
- The two other renames of that release, `CommandInfo` to
  `CommandMetadata` and `TypeHandler` to `TypeCodec`, are core identifiers
  that this package does not reference: `prompts.go` uses only
  `PromptRunner` and `SetPromptRunner` from the core.
- Tests follow the rename: `TestHuhPrompter_ImplementsPromptRunner` and
  `TestHuhPrompter_PromptConfirm` are typed against `v5.PromptRunner`.
- No `prompts` release was tagged for the core v4.0.2, v4.1.0, v4.2.0 and
  v4.2.1 releases in between; untagged commits of this directory tracked
  `cmdguard/v4` at v4.0.2, v4.1.0 and v4.2.0.
- Dependency refresh: `go` directive 1.26.5 to 1.27; indirect `go-output`
  v0.37.0 to v0.38.7, `samber-do-auditlog` v0.8.1 to v0.12.1 and
  `koanf/v2` v2.3.6 to v2.4.1; the indirect `bubbles`, `bubbletea` and
  `lipgloss` modules move to v2.2.1, v2.1.1 and v2.0.6. `charm.land/huh/v2`
  stays at v2.0.3. `go.mod` also gains `replace` directives for the sibling
  sub-modules `flightrecorder`, `glamour` and `spinner`.

## [0.2.0] - 2026-08-06

Second release of the `prompts` sub-module: the huh/v2 interactive prompt
runner on cmdguard v4. A plain sub-module release, cut on the same commit as
cmdguard v4.0.1; see the parent repo CHANGELOG for details (sections [4.0.1]
and [prompts/v0.2.0]).

### Added

- Tests in `prompts_test.go`: `TestHuhRunner_ImplementsPromptRunner` (a
  compile-time check that `*HuhRunner` satisfies the core `PromptRunner`),
  `TestHuhRunner_PromptConfirm` (only assigns the runner to that
  interface) and `TestRegister_DoesNotPanic`.
- Repository scaffolding in the directory: `README.md` (the generic project
  scaffold), a proprietary `LICENSE`, `CONTRIBUTING.md`, `.gitignore`,
  `.gitattributes` and a `CHANGELOG.md`.

### Changed

- **BREAKING: the dependency moves from `cmdguard/v3` to `cmdguard/v4`.**
  `HuhRunner` now implements `v4.PromptRunner` instead of
  `v3.PromptRunner`; the package imports the core as
  `v4 "github.com/larsartmann/cmdguard/v4/pkg/cmdguard/v4"` and `Register()`
  calls `v4.SetPromptRunner(&HuhRunner{})`. The parent CHANGELOG marks this
  migration as breaking for the sub-module. No exported name was added or
  removed and no function returns a `CLIOption`: the public surface is
  still `HuhRunner` with its three prompt methods, plus `Register()`.
- Tracks `cmdguard/v4 v4.0.1` (go.mod: real pin plus a version-scoped
  `replace` to `../`); the tagged commit raised the pin from v4.0.0. No
  `prompts` release was tagged for the core v3.1.0 and v4.0.0 releases in
  between (untagged commits of this directory tracked `cmdguard/v3 v3.1.0`
  and `cmdguard/v4 v4.0.0`).
- `PromptSelect` builds its option list by appending to a slice allocated
  with capacity `len(options)` instead of assigning by index.
- Comment only: the `HuhRunner` doc comment gained a `TODO(v5)` note that
  the "Runner" suffix is generic and `HuhPrompter` should be considered
  (the rename shipped in 0.3.0).
- Dependency refresh: `go` directive 1.26.4 to 1.26.5; indirect `go-output`
  v0.30.1 to v0.37.0 and `samber-do-auditlog` v0.4.0 to v0.8.1;
  `charm.land/huh/v2` stays at v2.0.3.

## [0.1.0] - 2026-07-07

First release of the `prompts` sub-module, extracted from cmdguard v3.0.0:
interactive prompts for cmdguard via charm.land/huh/v2, implementing the core
`PromptRunner` interface as `HuhRunner`.

### Added

- The `prompts` optional sub-module, importable as
  `github.com/larsartmann/cmdguard/prompts`. It requires
  `github.com/larsartmann/cmdguard/v3 v3.0.0` and `charm.land/huh/v2 v2.0.3`
  (`go 1.26.4`, no `replace` directive in `go.mod`). The core has zero
  dependencies on it (parent CHANGELOG, [3.0.0]).
- `HuhRunner`, an implementation of the core `PromptRunner` interface on
  huh/v2, with `PromptString(title, defaultValue string) (string, error)`,
  `PromptSelect(title string, options []string) (string, error)` and
  `PromptConfirm(title string) (bool, error)`.
- `Register()` wires huh-based prompting into cmdguard: call it once at
  startup, it runs `v3.SetPromptRunner(&HuhRunner{})` and enables
  interactive prompts for missing flags with the `prompt:"..."` tag.
- Optional by design: import the module only when interactive prompts are
  needed, to avoid pulling in bubbles, bubbletea and the full TUI framework.

### Fixed

- **The module path resolves for external consumers.** The module declared
  `github.com/larsartmann/cmdguard/prompts` but lived at
  `pkg/cmdguard/prompts/`. Go resolves a module path by finding the
  `go.mod` at the matching repo-root-relative directory and ignores the root
  `replace` directives downstream, so `go get` could not fetch a sub-module.
  Commit 9768db9 moved the directory to the repo root `prompts/` (a
  `git mv`, history preserved).
- **Real `v3.0.0` requirement, `replace` directive dropped.** `go.mod`
  required `cmdguard/v3` at the placeholder version
  `v3.0.0-00010101000000-000000000000` with `replace ... => ..`; a
  `replace` is ignored downstream, so the placeholder would not resolve for
  anyone running `go get github.com/larsartmann/cmdguard/prompts`. The
  tagged commit (22c25cb) requires the published `v3.0.0` and removes the
  `replace`; local development keeps working through the `go.work` `use`
  directives.
