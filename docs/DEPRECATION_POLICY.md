# Deprecation Policy

How cmdguard retires code, behavior, and whole major versions. It applies to
every published module: the root module `github.com/larsartmann/cmdguard/v5`,
the engine `github.com/larsartmann/cmdguard/core`, and each sub-module
(`glamour`, `prompts`, `spinner`, `telemetry`, `flightrecorder`, `lint`,
`schema`).

The promise behind every rule here: an upgrade inside a major version never
breaks compiling consumer code, and nothing that works today disappears
without a written notice and a stated replacement.

## Versions and modules

| Change                                             | Version   | Module path |
| -------------------------------------------------- | --------- | ----------- |
| New identifier, new flag, new config key           | minor     | unchanged   |
| Bug fix, behavior the docs never promised          | patch     | unchanged   |
| Removal or signature change of a public identifier | **major** | new (`/v6`) |
| Removal of a flag, command, or accepted config key | **major** | unchanged   |

Each module versions on its own: a sub-module may cut `v0.4.0` while the root
stays at `v5.2.0`, and its rules are the same.

## Deprecating an identifier

1. The identifier keeps working. Only its documentation changes.
2. The doc comment starts with `Deprecated:` and names the replacement and
   the version that introduced the notice:
   `// Deprecated: use [TypeCodec] instead (since v5.0.0).`
3. The CHANGELOG of the releasing module lists it under "Deprecated".
4. `cmdguard-lint` flags deprecated call sites once a rule exists for them
   (planned: the "Deprecated-API" rule in `ROADMAP.md`).
5. Removal happens in the next major version at the earliest, and never less
   than two minor releases after the notice.

No identifier carries a deprecation notice today.

## Deprecating behavior

- **A command** gets ``WithDeprecated("use `x` instead")``: it still runs
  and prints the notice.
- **A config key** cannot be deprecated quietly, because unknown keys are
  rejected by default. Keep accepting the key, document the replacement, and
  remove it in the next major.
- **Output formats and the `describe` contract** are machine interfaces: a
  field is added, never renamed or dropped, inside a major version
  (`schema_version` in the contract marks a change of shape).
- **Default values** may change in a minor release when the old default was
  wrong; the CHANGELOG says so under "Changed".

## Retiring a major version

1. The last release of the line carries the deprecation everywhere a reader
   looks: the package doc comment (pkg.go.dev shows it as a banner), the
   README of that line, and its CHANGELOG.
2. The line is frozen on a `release/vN` branch. It receives no further
   releases unless the owner asks for one.
3. The next major ships with a migration guide (`docs/MIGRATION_vN_vN+1.md`)
   and a retirement runbook records what was done
   (`docs/V4_RETIREMENT_RUNBOOK.md` is the template).

Precedent: v4 retired at v4.3.1 on `release/v4` (2026-11-11), one minor
release after its deprecation notices in v4.3.0.

## Release notes

The tag workflow publishes GitHub-generated notes (commit subjects since the
previous tag). The CHANGELOG files of each module are the detailed record;
curated release notes are written when the owner asks for them
(`ROADMAP.md`, Open Questions, item 5).

## Deviation record

Policy and history are not the same thing. These breaks shipped inside a
major version and are recorded so the next cut does not repeat them:

- **v5.2.0 (2026-12):** the core module split changed what
  `CLI.OutputFormat()` and `SetOutputFormat` take and return
  (`core.OutputFormat`), turned `AuditLog`, `AuditLogReport` and
  `RecordAuditHealthCheck` into package functions, and replaced the
  core-side `WithOutputFormatName` parameter. Each is listed in the root
  `CHANGELOG.md` under 5.2.0 with its one-line fix; the v5.1.0 import path of
  the test harnesses keeps compiling through a `pkg/testutil` package that
  re-exports `core/testutil`. A module split should have been a major
  version.
