# Changelog

All notable changes to the `schema` sub-module (the JSON Schema 2020-12
emitter for cmdguard config structs) are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/).
Dates are in YYYY-MM-DD format (ISO 8601).

## [Unreleased]

### Added

- MIT `LICENSE` file (commit `bf1b8cd`).

### Changed

- Tracks `cmdguard/v5 v5.1.0`: the require moved from v5.0.0 to v5.1.0
  (commit `4e17924`, which also dropped the transient `toolchain go1.27.3`
  line added by `695a204`).
- Gains `github.com/larsartmann/cmdguard/core v0.1.0` plus the local
  `replace => ../core` (commit `fdbbb1a`, marked `// indirect` by `d215db9`).
  No file in this module imports core; the entry comes in through the v5
  module graph.
- The `replace github.com/larsartmann/cmdguard/v5` directive lost its version
  scope: the post-tag scaffold churn (`9138c02`, `7ccafc0`) left it as the
  unversioned `=> ../` while the require stayed pinned at v5.0.0 until the
  v5.1.0 bump.
- Dependency refreshes: `go-atomic-write` v0.6.1 to v0.6.2,
  `samber-do-auditlog` v0.12.1 to v0.12.3 and `xo/terminfo` v1.3.0 to v1.3.1
  (commit `143d7fe`); `go-branded-id` v0.7.1 to v0.8.0 (commit `4da3c62`);
  `pflag` v1.0.10 to v1.1.0 (commit `6538df0`); `fang/v2` v2.0.1 to v2.1.0,
  `lipgloss/v2` v2.0.6 to v2.1.1 with the new `charm.land/tone v0.2.0`,
  `go-output` v0.38.7 to v0.39.1, and `golang.org/x/sync`, `x/sys`, `x/term`,
  `x/text` to v0.25.0, v0.51.0, v0.49.0 and v0.44.0 (commit `6c4b308`).
- No source change since the tag: `schema.go`, `schema_test.go`, `README.md`
  and the `testdata/config.schema.json` golden are untouched. The only other
  movement is go.sum churn that nets out (`dc74f37`, `723a2fa`).

## [0.1.0] - 2026-11-08

First release of the `schema` sub-module: turn a cmdguard config struct or a
whole CLI into a JSON Schema draft 2020-12 document, from the same struct
tags that drive flags, environment variables and strict config-key checking.
Created by commit `189f4a2` (2026-11-02) as part of the config-truth work;
the tag sits on `56fd69b`, the same commit that carries cmdguard v5.0.0,
flightrecorder 0.2.0, telemetry 0.3.0 and the glamour, prompts and spinner
releases.

### Added

- Import path `github.com/larsartmann/cmdguard/schema`. At creation the
  module required `github.com/larsartmann/cmdguard/v4` at the development
  placeholder with an unversioned `replace` to `../` (commit `189f4a2`), was
  pinned to the shipped v4.2.0 the same day (`7ab3f21`), and moved to v5 in
  the scaffold below. `go` directive 1.27.
- `Dialect` constant (`https://json-schema.org/draft/2020-12/schema`) and
  `ExtensionKey` (`x-cmdguard`) naming the non-standard hint object.
- `Document` (`$schema`, `title`, `description`, `type`, `properties`,
  `required`, `additionalProperties`) and `Property`: the standard
  constraints (`type`, `description`, `default`, `enum`, `minimum`,
  `maximum`, `minLength`, `maxLength`, `pattern`, `format`, nested
  `properties`/`required`, `items` for array element shapes,
  `additionalProperties`) plus the `x-cmdguard` `Hints` (`Flag`, `Env`,
  cmdguard-only `Format` values such as duration, hostport and path, and the
  `Secret` marker).
- `PropertyMap`, whose keys are sorted on marshal through a custom
  `MarshalJSONTo` for `encoding/json/v2`, so generated schemas are
  byte-for-byte reproducible.
- Builders: `FromConfig` (the result rejects unknown keys with
  `additionalProperties: false`, matching strict config loading),
  `FromCLI[T]` (uses the CLI's name and short description as the document's
  title and description; a nil CLI returns an error wrapping
  `ErrConfigNil`), `Emit` (indented JSON to a writer) and `Marshal`
  (indented JSON bytes).
- `CommandSchemas`: one flag schema per command path ("app", "app deploy"),
  including inherited flags, built from the machine contract
  (`CLIDescription`) — a config schema constrains a file, a flag schema
  constrains an invocation.
- Test suite: 9 tests in `schema_test.go` — `TestFromConfig_Golden` (against
  the `testdata/config.schema.json` fixture, rewritable via
  `-update-golden`), `TestFromConfig_RejectsUnknownKeys`,
  `TestFromConfig_TypesAndConstraints`, `TestFromConfig_NestedObject`,
  `TestFromConfig_ArrayOfObjects`, `TestFromCLI_UsesTheCLIIdentity`,
  `TestCommandSchemas_DescribesEveryCommand`, `TestEmit_WritesIndentedJSON`
  and `TestFromConfig_UnknownKeysMatchStrictLoading` (the schema's unknown-key
  policy matches `WithStrictConfigKeys`). Plus a `README.md` flagging the
  experimental surface.

### Changed

- The tracked core moves from `cmdguard/v4` to `cmdguard/v5` before the
  first tag: every cmdguard identifier this package and its tests reference
  switches from `v4.` to `v5.` (`CLI[T]`, `ConfigKeys`, `CLIDescription`,
  `CommandDescription`, `FlagDescription`, `ErrConfigNil`) in commit
  `5fbdb20`, which also moved the require to the v5 placeholder and the
  `replace` to `github.com/larsartmann/cmdguard/v5 => ../`.
- Tracks `cmdguard/v5 v5.0.0`: the tagged commit (`56fd69b`) replaced the
  placeholder require with the published v5.0.0 pin and a version-scoped
  `replace v5.0.0 => ../`.
- Dependency refreshes between creation and the tag: indirect re-sync of
  go.mod/go.sum (commit `c6c27c4`); `go-atomic-write` v0.6.0 to v0.6.1,
  `go-branded-id` v0.7.0 to v0.7.1, `samber-do-auditlog` v0.11.0 to v0.12.1,
  with the require back on the placeholder to stage the v5 scaffold (commit
  `4ecff5c`).
