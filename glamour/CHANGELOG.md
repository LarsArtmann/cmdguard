# Changelog

All notable changes to the `glamour` sub-module (markdown help rendering for
cmdguard CLIs) are documented in this file.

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
  `WithHelp()` and `WithHelpTheme(theme)` return `v5.CLIOption` (previously
  `v4.CLIOption`) and wrap `v5.WithHelpTransform`. Update import aliases from
  `v4` to `v5`.
- No rename in this package: `WithHelp`, `WithHelpTheme`, `RenderMarkdown` and
  `RenderMarkdownWithTheme` keep their names and signatures apart from the
  `CLIOption` major, and `glamour_test.go` is unchanged since v0.2.0. The
  v5.0.0 renames (`CommandInfo` to `CommandMetadata`, `TypeHandler` to
  `TypeCodec`, `HuhRunner` to `HuhPrompter`) live in core (`pkg/cmdguard/v5`)
  and in the `prompts` sub-module.
- Tracks `cmdguard/v5 v5.0.0`: the go.mod at the tag requires v5.0.0 and
  carries a version-scoped `replace` to `../`.
- Dependency refreshes: `go` directive 1.26.5 to 1.27; indirect `go-output`
  v0.37.0 to v0.38.7 and `charm.land/lipgloss/v2` v2.0.5 to v2.0.6; indirect
  `golang.org/x/net` v0.57.0 to v0.62.0, which includes the v0.59.0 to v0.60.0
  security bump for GO-2026-6617/6611/6603 recorded in the parent changelog
  under `[4.2.0]`. The direct dependencies `charm.land/glamour/v2` (v2.0.1)
  and `github.com/spf13/cobra` (v1.10.2) are unchanged.

## [0.2.0] - 2026-08-06

Sub-module release, tagged on the same commit as the cmdguard v4.0.1 release:
the package now targets cmdguard v4 (breaking). See the parent `CHANGELOG.md`
for details.

### Added

- First tests: `glamour_test.go` with 6 test functions for `WithHelp`,
  `WithHelpTheme` and `RenderMarkdown` (commit `f8f3ad4`, tests for all 5
  optional sub-modules).
- Module files: `README.md`, `CONTRIBUTING.md`, `LICENSE`, `CHANGELOG.md`,
  `.gitignore`, `.editorconfig` and `.gitattributes` (commit `b5e0c89`).

### Changed

- **BREAKING: migrated the dependency from `cmdguard/v3` to `cmdguard/v4`.**
  `WithHelp()` and `WithHelpTheme(theme)` return `v4.CLIOption` (previously
  `v3.CLIOption`) and wrap `v4.WithHelpTransform`; `RenderMarkdown` and
  `RenderMarkdownWithTheme` still return a `string`. Update import aliases
  from `v3` to `v4`.
- Tracks `cmdguard/v4 v4.0.1`: the go.mod at the tag requires v4.0.1 plus a
  version-scoped `replace` to `../` (commit `7dbcbf1` moved the pin from
  v4.0.0 to v4.0.1).
- `applyToTree`: the two `if` statements with an initializer became a separate
  assignment plus `if` (golangci-lint cleanup, commit `da3b454`); behavior is
  unchanged.
- Dependency refreshes: `go` directive 1.26.4 to 1.26.5; indirect `go-output`
  v0.30.1 to v0.37.0, `samber-do-auditlog` v0.4.0 to v0.8.1 and
  `golang.org/x/net` v0.56.0 to v0.57.0. The direct dependencies
  `charm.land/glamour/v2` (v2.0.1) and `github.com/spf13/cobra` (v1.10.2) are
  unchanged.

## [0.1.0] - 2026-07-07

Initial release of the `glamour` optional sub-module, extracted from cmdguard
v3.0.0.

### Added

- One of the 5 optional sub-modules extracted in cmdguard v3.0.0 (`glamour`,
  `manpage`, `prompts`, `spinner`, `telemetry`); core has zero dependencies on
  them (parent changelog, `[3.0.0]`).
- Markdown help rendering for cmdguard via `charm.land/glamour/v2` (v2.0.1).
- `WithHelp()`: a CLI option for the `WithHelpTransform[T]()` hook that renders
  the `Long` and `Example` text of every command in the tree; the theme is read
  from the `GLAMOUR_STYLE` environment variable.
- `WithHelpTheme(theme)`: the same rendering with a named theme (`ascii`,
  `dark`, `dracula`, `light`, `notty`, `pink`, `tokyo-night`).
- `RenderMarkdown(markdown)` and `RenderMarkdownWithTheme(markdown, theme)`:
  render markdown to styled terminal output.
- Import path `github.com/larsartmann/cmdguard/glamour`. The directory sits at
  the repository root; commit `9768db9` moved it there from
  `pkg/cmdguard/glamour/` so the module resolves for external consumers.
- Tracks `github.com/larsartmann/cmdguard/v3 v3.0.0`: the go.mod at the tag
  pins the real v3.0.0 and carries no `replace` directive. Commit `22c25cb`
  replaced the placeholder `v3.0.0-00010101000000-000000000000` and dropped
  the `replace` to the parent module so `go get` resolves for consumers. `go`
  directive 1.26.4.
