# AGENTS.md - cmdguard Contributor & AI Assistant Guide

> **End goal:** Make it IMPOSSIBLE to NOT create SUPERB CLI apps with near ZERO-BUGs and fantastic User Experience while keeping Code requirements developers and AI Agents need to write to an absolute minimum!

> **Note:** This file serves as both a contributor guide and context for AI-assisted development. It documents architecture decisions, API reference, coding standards, and known gotchas.

**Project:** cmdguard - CLI Guard Library
**Go Version:** 1.27 (GOEXPERIMENT=jsonv2)
**Status:** v5.0.0 (master) - v4 retired at v4.3.1 on the frozen `release/v4` branch; zero panics, 89.3% core coverage (as-of 2026-11-20; the CI-generated `.github/badges/coverage.svg` badge deliberately reports the FLEET-TOTAL across all 9 workspace modules instead — owner decision 2026-11-21), 0 lint issues, 0 race conditions

---

## Quick Start

```bash
# Enter dev shell (Go 1.27, gopls, golangci-lint)
nix develop

# Run tests (all packages, with race detection)
go test ./... -count=1 -timeout 120s -race

# Core module (dependency-slim engine, own go.mod — see ADR-002)
(cd core && go test ./... -count=1 -timeout 120s -race)

# Build all
go build ./...

# Lint (golangci-lint 2.x)
golangci-lint run ./...

# Format (nix + go via treefmt)
nix fmt

# Coverage
go test ./... -count=1 -timeout 120s -cover

# Check everything (format check)
nix flake check

# Check everything (build + test + lint + format + go mod tidy — all 9 modules)
nix run .#check-all

# Docs-health battery over this repo (same gates the CI dogfood job runs)
docs-gates run .

# Website docs truth gate (stale major, API symbols, compiled doc programs + type-checked doc fragments)
scripts/check-guide-sync.sh

# Website build, typecheck, HTML validation, internal links
(cd website && pnpm build && pnpm exec astro check && pnpm exec html-validate "dist/**/*.html")
python3 scripts/check-website-links.py

# Structured data of the built site (SoftwareApplication JSON-LD shape)
python3 scripts/check-jsonld.py

# Pre-tag gate: release readiness (clean tree, check-all, tests, lint, workflow smoke incl. action pins, website build + JSON-LD + link/social-image check)
scripts/pre-tag-check.sh

# Live-site smoke: served pages respond and carry the expected content
python3 scripts/check-website-smoke.py

# Deploy: CI deploys automatically on every master push (WIF: WIF_PROVIDER
# secret -> GitHub OIDC -> impersonates SA cmdguard-website-deploy@lars-software,
# which carries the custom projects/lars-software/roles/cmdguardHostingDeployer
# role — NOT firebasehosting.admin, and Firebase Hosting has NO per-site IAM
# scope, so the role is capability-narrowed: no sites.create/sites.delete).
# Local path only for emergency fixes: firebase CLI is not on PATH; use the nix
# store binary or nix shell, then authenticate via gcloud ADC
(cd website && firebase deploy --only hosting:cmdguard --project lars-software)
```

**BuildFlow pre-commit hook:** runs golangci-lint + formatters on commit (auto-fixes applied automatically). Commits proceed normally — no `--no-verify` needed.

---

## Project Overview

**cmdguard** is a Go library for building validated Cobra CLI applications with type-safe dependency injection.

| API | Package           | Use Case                         |
| --- | ----------------- | -------------------------------- |
| v5  | `pkg/cmdguard/v5` | Type-safe, DI-powered, no panics |

**Module path:** `github.com/larsartmann/cmdguard/v5`

**Current Status:** v5.0.0. 479 test functions in the core module (across the 9 workspace modules; +103 in taskctl/integration), 29 benchmarks, 8 fuzz targets, 89.3% core / 97.6% flightrecorder / 93.9% taskctl coverage (as-of 2026-11-20; the core number's live source is the CI-generated badge), 0 build errors, 0 lint issues.

---

## Project Structure

```
cmdguard/
├── pkg/cmdguard/
│   ├── v5/                   # v5 batteries-on WRAPPER (fang + go-output + koanf + auditlog; see ADR-002). Entry points:
│   │                         # cli.go (CLI[T], NewCLI, Execute, execCtx reuse invariants; reset helpers in cli_reuse.go),
│   │                         # cli_builder.go (Builder: NewBuilder + Add/AddParent/Try/Check/Build),
│   │                         # command.go (Command[T,F]), flags.go (FlagRegistry). Supporting:
│   │                         # cli_*.go (options, wiring, output, accessors), command_options.go,
│   │                         # config*.go (files, parsing, SetField), errors*.go (typed errors +
│   │                         # sentinels), flags_*.go (parse, suggest, validate), scope.go (DI),
│   │                         # middleware.go (CommandMetadata), output.go, auditlog.go, plugin.go,
│   │                         # completion.go, docgen.go, version.go, doctor.go, type_codec*.go
│   │                         # (extensible type registry), types_*.go (Duration/Enum/URL/Email/Port/...),
│   │                         # flow_context*.go (branching flow), describe.go (JSON contract +
│   │                         # describe command), errors_hints.go (ErrorHint), flag_helpers.go, doc.go
│   └── testutil/             # (moved 2026-12-16 → core/testutil, see below)
├── pkg/version/              # Example-CLI version stamping (VCS build info → "commit" / "commit-dirty" / "dev")
├── glamour/                  # SUB-MODULE: markdown help rendering (charm.land/glamour/v2)
├── prompts/                  # SUB-MODULE: huh/v2 interactive prompt runner
├── spinner/                  # SUB-MODULE: terminal spinner middleware (lipgloss/v2)
├── telemetry/                # SUB-MODULE: OpenTelemetry middleware
├── flightrecorder/           # SUB-MODULE: Go runtime execution trace flight recorder (stdlib only)
├── lint/                     # SUB-MODULE: cmdguard usage linter (go-finding + toolsdk); provider/ + cmd/cmdguard-lint/
├── schema/                   # SUB-MODULE: JSON Schema emitter for config structs (2020-12 + x-cmdguard)
├── examples/taskctl/         # Flagship example: production task manager CLI (86 test functions, Builder-based)
├── examples/docs-generator/  # Example: GenerateDocs usage
├── benchmarks/               # Performance benchmarks
├── tests/integration/        # Integration tests
├── docs/                     # Documentation (QUICKSTART, TUTORIAL, ERROR_REFERENCE, ADRs, status reports)
├── .agents/skills/cmdguard/ # Consumer-facing Crush skill (symlinked into ~/.config/crush/skills/cmdguard)
├── website/                  # Documentation website (Astro Starlight, pnpm ≥ 11)
├── AGENTS.md                 # This file (enduring context for AI sessions)
├── FEATURES.md               # Feature inventory by status
├── TODO_LIST.md              # Short/mid-term tasks
├── ROADMAP.md                # Long-term direction and raw ideas
├── CHANGELOG.md              # Change history per version
├── .golangci.yml             # Lint configuration
├── .buildflow.yml            # BuildFlow pipeline config (max_file_size 900, art-dupl threshold, tool_options)
├── .buildflow-baseline.json  # BuildFlow findings baseline (rule_accepts = documented deliberate non-fixes)
├── .go-structure-linter.yaml # go-structure-linter rule exclusions (tool-native; honored in fix mode too)
├── .docs-gates.json          # docs-gates cadence pins + the audit_max drain ratchet
├── lychee.toml               # External link checker config (archived-doc exclusions)
├── scripts/                  # Truth gates: pre-tag-check, check-docs-api, check-jsonld, check-website-*, fleet-*
├── go.work                   # Go workspace (9 modules) — LOCAL ONLY, not committed (untracked since d29bc4d)
├── core/                     # CORE MODULE github.com/larsartmann/cmdguard/core (ADR-002): the typed-flag engine (cobra + samber/do + pflag ONLY, stdlib JSON only); slim consumers import THIS. Own go.mod, own tests (171 files), testdata/, core/testutil/ shared assertions
├── pkg/cmdguard/v5/compat_generated.go  # root re-export layer over core (scripts/gen-compat.py regenerates; hand edits lost)
├── pkg/cmdguard/v5/fang.go   # fang executor + WithFang* options (core never imports fang)
├── flake.nix                 # Nix dev shell, formatter, checks
├── flake.lock                # Nix lock file
└── README.md                 # User documentation
```

### Package Guidelines

| Package           | Purpose                             | Importable? | Coverage |
| ----------------- | ----------------------------------- | ----------- | -------- |
| `pkg/cmdguard/v5` | Type-safe API                       | Yes         | ~89.3%   |
| `core` (module)   | Dependency-slim engine              | Yes         | ~89%     |
| `core/testutil`   | Test helpers (all 9 modules use it) | Yes         | —        |
| `flightrecorder`  | Flight recorder middleware (stdlib) | Yes         | 96.1%    |

---

## Key Dependencies

| Library                                     | Purpose              | Version |
| ------------------------------------------- | -------------------- | ------- |
| `github.com/spf13/cobra`                    | CLI framework        | v1.10.2 |
| `github.com/samber/do/v2`                   | Dependency injection | v2.1.0  |
| `github.com/spf13/pflag`                    | Flag parsing         | v1.1.0  |
| `charm.land/fang/v2`                        | Cobra styling        | v2.1.0  |
| `github.com/larsartmann/go-output`          | Rich output formats  | v0.39.1 |
| `github.com/larsartmann/samber-do-auditlog` | DI audit logging     | v0.12.3 |

### Optional Sub-Module Dependencies

Each sub-module is independently importable — core has **zero** dependencies on these libraries.

| Sub-module       | Library                                               | Version                    | Purpose                                          |
| ---------------- | ----------------------------------------------------- | -------------------------- | ------------------------------------------------ |
| `glamour`        | `charm.land/glamour/v2`                               | v2.1.0                     | Markdown help rendering                          |
| `prompts`        | `charm.land/huh/v2`                                   | v2.0.3                     | Interactive prompts                              |
| `spinner`        | `charm.land/lipgloss/v2`                              | v2.1.1                     | Terminal spinner                                 |
| `telemetry`      | `go.opentelemetry.io/otel/trace`                      | v1.48.0                    | OpenTelemetry spans                              |
| `flightrecorder` | _(stdlib `runtime/trace`)_                            | Go 1.25+                   | Execution trace flight recorder                  |
| `lint`           | `go-finding` + `go-finding/toolsdk` + `go-linter-sdk` | v1.16.0 / v1.16.0 / v0.6.1 | cmdguard usage linter (BuildFlow provider + CLI) |

### GOEXPERIMENT=jsonv2

The project uses `encoding/json/v2` and `encoding/json/jsontext` (experimental in Go 1.26, ungated since Go 1.27: on go1.27.5 `GOEXPERIMENT=jsonv2=off` answers `unknown GOEXPERIMENT` and every module builds without the variable, verified 2026-12-30). The `GOEXPERIMENT=jsonv2` flag is still set in `flake.nix` devShells, the workflows and `scripts/pre-tag-check.sh`; on Go 1.27+ it is inert and can be dropped in one change. `core` uses v2 for the error envelope, `config explain`, config loading and key normalization, and v1 only for the byte-parity describe emitter (ADR-002, corrected 2026-12-30).

Key v2 differences handled:

- `json.MatchCaseInsensitiveNames(true)` preserves v1-compatible struct field matching (user config structs lack `json:` tags)
- `jsontext.WithIndent("  ")` replaces v1's `enc.SetIndent("", "  ")`

### Website build (pnpm v11)

`website/` builds with pnpm ≥ 11, which **ignores `pnpm.overrides` and `pnpm.onlyBuiltDependencies` in `package.json`** — build-script approvals live in `website/pnpm-workspace.yaml` instead:

```yaml
allowBuilds:
  esbuild: true
```

Without this, `pnpm install` prints `[ERR_PNPM_IGNORED_BUILDS] Ignored build scripts: esbuild` and `astro build` fails on a missing esbuild binary. (A prior iteration of this file carried the scaffold placeholder `esbuild: set this to true or false`, which pnpm silently ignores — the value must be a real `true`.) Machine-local `pnpm config set verify-deps-before-run false` is NOT a substitute: it does not travel with the repo or CI.

### Website dot paths: security.txt and the deploy artifact

- **Open Graph images (since 2026-12-30)** — `bash website/scripts/gen-og.sh` (ImageMagick `magick`; fonts Red Hat Display/Text, override with `OG_FONT_*`) renders one 1200x630 PNG per docs page from its frontmatter `title`/`description` into `website/public/og/<slug>.png`; re-runs are byte-identical (`png:exclude-chunks=date,time`, verified by checksum), long titles and summaries shrink or cut with an ellipsis, `og/home.png` is the hand-made landing card and is kept unless `OG_HOME=1`. Run it after adding a docs page or changing its title/description. Starlight's `routeMiddleware` (`website/src/routeData.ts`) and `OgImageMeta.astro` (landing page) emit `og:image`, `og:image:width/height/alt`, `twitter:image` through the shared `og-image.ts`; `scripts/check-website-links.py` asserts exactly one `og:image` per built page whose file exists in `dist` and is a 1200x630 PNG plus `twitter:card` = `summary_large_image` (it runs in `website.yml` and in the pre-tag gate). `.gitignore`'s `audit-log.*` pattern matches `og/guides/audit-log.png`, so the `!website/public/og/**` exception below it is load-bearing.
- `website/public/.well-known/security.txt` is the security contact (RFC 9116). `scripts/check-website-smoke.py` asserts it live (200, a `Contact` field, an `Expires` at least 30 days ahead), so renew `Expires` before that window closes (it reads 2027-06-10 today).
- **Two silent droppers sit between `public/` and the live URL (run 48597004481).** (1) `actions/upload-artifact` v7 defaults `include-hidden-files: false`: the build job uploaded 102 of 103 entries and the deploy went live without the file (`FAIL 404 /.well-known/security.txt`). The upload step now passes `include-hidden-files: true`, and the deploy step refuses to deploy when the file is missing after the artifact download. (2) `website/firebase.json` `hosting.ignore` names its exclusions (`**/.DS_Store`, `**/.git*`, `**/.git/**`, `**/node_modules/**`, `**/src/**`) instead of the Astro-default blanket `"**/.*"`. firebase-tools resolves that list with `glob` (`lib/listFiles.js`; glob 10.5.0 in both 15.22.4 and the CI pin 15.37.0), where `**/.*` matches only single-segment dot names: it never blocked `.well-known/`, and it never protected a dot directory either (`.git/HEAD` deploys under it). Verify a change to either file with the pinned tool rather than by reading the glob: `node -e 'console.log(require("<firebase-tools>/lib/listFiles.js").listFiles("website/dist", require("./website/firebase.json").hosting.ignore))'`.

### Website deploy auth (WIF, since 2026-11-21)

- GitHub OIDC → WIF pool `github` / provider `cmdguard` in `lars-software` (project number 132045829579). The provider REQUIRES an attribute condition (`assertion.repository == 'LarsArtmann/cmdguard'`): creation without one fails with "The attribute condition must reference one of the provider's claims" even when NO condition was sent (org-enforced; observed on gcloud 593.0.0).
- The impersonation chain needs BOTH `iamcredentials.googleapis.com` and `sts.googleapis.com` enabled on the project. Without `iamcredentials`, the deploy fails in ~2s with a generic error.
- firebase-tools swallows the real ADC error behind "Failed to authenticate, have you run firebase login?" — run `firebase deploy --debug` to surface the actual cause above the generic line.
- `google-github-actions/auth` (hook-pinned v3 SHA) writes the credentials file into `$GITHUB_WORKSPACE` and exports `GOOGLE_APPLICATION_CREDENTIALS` to later steps automatically; the deploy job carries `id-token: write` and may also run via `workflow_dispatch` for on-demand verification (IAM changes, fire drills).
- IAM least-privilege shape: SA carries `projects/lars-software/roles/cmdguardHostingDeployer` (custom: deploy to existing sites, NO `sites.create`/`sites.delete`) + `roles/serviceusage.serviceUsageConsumer`. Firebase Hosting has NO per-site IAM scope and NO predefined deployer role (only admin/viewer) — do not try a `resource.name` condition; firebasehosting is absent from Google's IAM condition resource-attributes table, so such a condition can never match.

---

## API Reference

Full reference: [pkg.go.dev](https://pkg.go.dev/github.com/larsartmann/cmdguard/v5/pkg/cmdguard/v5) godoc plus [docs/QUICKSTART.md](docs/QUICKSTART.md), [docs/TUTORIAL.md](docs/TUTORIAL.md), and [docs/ERROR_REFERENCE.md](docs/ERROR_REFERENCE.md). (A historical docs/API.md was removed in the flightrecorder docs refresh — do not link it.)

Consumer-facing AI sessions get the [`.agents/skills/cmdguard/SKILL.md`](.agents/skills/cmdguard/SKILL.md) skill (fan-out symlink, self-healed by the devShell shellHook). When public flag/command/scoping APIs change, update that skill in the same change — it documents the flag scoping model with source-line references that can rot.

Quick reference: `NewCLI[T]`, `NewBuilder[T]` + `Add`/`AddParent`/`Try`/`Check`/`Build` (error-ladder-free registration), `NewCommand` (non-generic, flags passed positionally), `NewParentCommand[T]`, `AddCommand`/`AddCommands`, `Execute`. All functions return errors — zero panics. See [pkg.go.dev](https://pkg.go.dev/github.com/larsartmann/cmdguard/v5/pkg/cmdguard/v5) for godoc.

---

## Coding Standards

### Go Conventions

- **Go 1.27** - Use modern Go features
- **gofumpt** formatting (via `golangci-lint fmt`)
- **Error handling** - Always check errors, wrap with `fmt.Errorf("context: %w", err)`
- **No panics** in v5 library code
- **Functional options** pattern for configuration
- **Constructor pattern** - All Command creation via `NewCommand`/`NewParentCommand`, struct fields unexported

### Testing

- `t.Parallel()` in every test function and subtest (paralleltest linter)
- `//nolint:paralleltest` for tests using `t.Setenv` or capturing `os.Stdout`
- `//nolint:fatcontext` at file level for test files with context in closures
- Table-driven tests: `tests := []struct{...}` pattern
- Single internal test package (`v5`, accesses private helpers)

### Test Commands

```bash
go test ./... -count=1 -timeout 120s -race     # All tests with race detection
go test ./... -count=1 -timeout 120s -cover     # Coverage report
golangci-lint run ./...                          # Lint (0 issues)
go build ./...                                   # Verify build
```

---

- Plain `buildflow` is the canonical gate (`--dry-run --verbose` first); never overlap two
  full BuildFlow runs (SQLITE_BUSY on every checkpoint).

## Architecture Decisions

### Core module split (ADR-002, 2026-12-16 — issue #25)

The library is TWO modules: `core/` (module `github.com/larsartmann/cmdguard/core`, package `core` — the typed-flag engine, requires ONLY cobra + samber/do/v2 + pflag, stdlib JSON only) and the root `pkg/cmdguard/v5` (module `github.com/larsartmann/cmdguard/v5`, package `v5` — batteries-on wrapper: fang executor default, go-output, koanf loader, audit-log plugin). Full rationale and measurements in `docs/adr/002-core-module-split.md`. Rules that keep the split honest:

- **In-root import inversion CANNOT prune the graph.** Go resolves a package's module graph from its go.mod's require list, so any root-module package — however few heavy symbols it references — drags fang/koanf/go-output/auditlog into every consumer. Only a separate go.mod can. Do not "simplify" by moving fang wiring back into core.
- **testutil lives in the core module** (`core/testutil`, import `github.com/larsartmann/cmdguard/core/testutil`). A testutil package inside the ROOT module leaks root's whole graph into slim consumers: `go mod tidy` records the TEST dependencies of required modules (`go mod why`: `consumer → core → core.test → pkg/testutil`). testutil imports no cmdguard package, so core's internal (`package core`) and external (`package core_test`) tests both use it without cycles. Adding a testutil feature that wants cmdguard types means the feature does not belong in testutil. The root module ships `pkg/testutil` again (since v5.2.0, issue #45): a HAND-WRITTEN re-export of every exported identifier of `core/testutil` (type aliases, var aliases, thin wrappers for the generic funcs; imports only core/testutil and stdlib), so the v5.1.0 import path keeps compiling. `TestReexportParity` parses both packages and fails when core/testutil grows an export the root does not forward; `scripts/gen-compat.py` does not generate it. New code imports the core path directly, and core's tests still never import the root package.
- **The compat layer is GENERATED.** `pkg/cmdguard/v5/compat_generated.go` re-exports core's API (aliases for generic types, thin wrappers for generic funcs, var/const aliases otherwise); regenerate with `python3 scripts/gen-compat.py` whenever core's exported surface changes — hand edits are lost on the next regen. Deliberate exclusions: `OutputFormat` (root keeps the `output.Format` alias — the ONE type not aliased to core) and the core `Format*` constants (typed `core.OutputFormat`, incompatible with root's alias). The generator emits parenthesized `type (…)`/`var (…)`/`const (…)` blocks and pipes the file through `gofmt` (`write_out`): since the 2026-12-28 nixpkgs bump treefmt's gofumpt groups consecutive single-line declarations, so an ungrouped generated file fails `nix flake check` (`treefmt-check`, 1 changed) while local `gofmt -l` and `golangci-lint` stay green. `NewCLI`/`NewApp` are hand-written in `cli_root.go` (they prepend the fang executor).
- **The executor option-order contract:** machine-readable `--output` formats must silence the executor's error view LAST (`fangExecutor` appends the no-op handler after the user handler and the default hint handler — later options win in fang), and `WithFang(false)` must map to `core.WithExecutor(nil)` regardless of where it appears in the option list (it replaces, not composes). `WithoutBatteries()` does NOT disable the executor.
- **Byte parity encoders:** core's JSON emitters (describe contract, error envelope, config explain) use `json.NewEncoder` + `SetEscapeHTML(false)` + `SetIndent("", "  ")` — the v1 encoder otherwise escapes `<`/`>`/`&` to `\u003c…` and drops the trailing newline the old json/v2 encoder emitted. `CommandDescription.Commands` has NO omitempty so leaf commands keep `"commands": []` (v2 omitzero kept non-nil empty slices; v1 omitempty drops them). The describe goldens are byte-identical to the pre-split contract — verified, do not re-baseline them casually.
- **Output-format enum is dual-tracked:** core owns the static 16-name enum (`core/output_format.go`) that renders `--output` help; root's live registry (go-output) renders the data. `TestOutputFormatEnumMatchesGoOutputRegistry` (root) fails when the two lists diverge — extend BOTH sides in the same change.
- **Dead-sentinel carve-out:** core's `TestNoDeadSentinels` allowlists `ErrFormatRequiresTypedData` + `ErrUnsupportedAuditLogFormat` (root throw sites, core-owned values/fact rows). The list is a tripwire extension, not a junk drawer.
- **Release ordering:** tag `core v0.1.0` BEFORE the root's next publish (root go.mod requires `cmdguard/core v0.1.0`, replaced `=> ./core` locally). Between releases sub-modules carry the unversioned replace (same shape as the v4-era sibling rules).
- **DI extension slot:** root-only plugin state (the audit-log plugin) travels on `cli.DIExtension() any` (`WithDIExtension`), because the plugin's type cannot exist in core. Core options compose via `core.WithOptions(...)`.
- **core's tests import testutil like this:** `github.com/larsartmann/cmdguard/core/testutil` — NOT the old `pkg/testutil` path (moved 2026-12-16; 78 files rewritten).

### Workspace module replaces (2026-11-02)

Every submodule go.mod (`lint/`, `telemetry/`, `spinner/`, `flightrecorder/`, `prompts/`, `glamour/`, `schema/`) carries an **unversioned** `replace github.com/larsartmann/cmdguard/v5 => ../` plus a **real** require pin of the published root it was last built against (`cmdguard/v5 v5.1.0` since 2026-11-15; move it to the new version with every root release that a sub-module tag follows), the same for `cmdguard/core` where used, AND consumer-side replaces for the root module's internal siblings (`flightrecorder`, `glamour`, `spinner`, `core` => `../<name>`). The zero pseudo-version `v5.0.0-00010101000000-000000000000` is the shape only while the root version a sub-module needs is unpublished (the 2026-11-02 rule, retired on 2026-11-15): nothing can fetch it, so it must be gone before any sub-module tag. Two failure modes fixed by this shape:

- A **version-pinned** replace (`cmdguard/v4 v4.0.2 => ../`) goes silently inert the moment a require bumps past the pin — GOWORK=off builds then resolve the stale published tag instead of local source (`v4.AddCommands` existed only locally, tag `v4.1.0` predated it; go-mod-update's compile gate failed and blamed the bump). Workspace-mode builds never notice because `use .` always wins.
- Replaces never propagate: when a submodule resolves the local root go.mod while root's sibling requires are unfetchable, they are only valid with root as the MAIN module — without consumer-side replaces, `GOWORK=off go list -m all` fails with `unknown revision 000000000000` while `go build`/`tidy` pass via graph pruning (same trap as BuildFlow gotcha #241). The consumer-side replaces also keep GOWORK=off builds on local sibling source instead of the published tags.

Note the asymmetry this created: ROOT carries real sibling pins (release shape — published zips must be proxy-resolvable), while SUB-MODULES carried the zero pseudo-version for the cmdguard/v5 require until v5.1.0 was published. The BuildFlow `workspace/pseudo-version-hygiene` preflight therefore reports the root's sibling pins (flightrecorder v0.2.0, glamour v0.3.0, spinner v0.3.0, core v0.1.0) — **that finding is a deliberate, documented deviation (decision D12, 2026-11-11): do not "fix" it.** Normalizing the root to zero pseudo-versions poisons every downstream `go get` of the published module.

### Owner decisions on docs & gates conventions (2026-11-11)

- **D2 — done TODO rows are struck, then purged in one step (revised 2026-12-08).** ``docs-strike . --row '<unique task text>' --verdict 'at `<hash>`' --apply`` flips the status cell to DONE and wraps the task cell; follow it IMMEDIATELY with `docs-gates purge . --apply` in the same command chain (it drafts its own pre-flighted CHANGELOG bullets and removes the rows). A struck row must never survive into a commit: the pre-commit dprint pass re-wraps whole-line strikes into `| ~~   |` per-cell partials and drops the verdicts (six SA rows were mangled that way on 2026-11-22 and restored byte-exact from `3b04e8c`). The cadence counter counts only rows carrying BOTH a strike and a DONE status cell (`internal/docscadence/classify.go` in docs-gates), so a strike over a `🔴 TODO` cell prints "0 struck DONE row(s)". The living-doc token budget sits at its generic bar (`docs-freshness . --margins`): a 27-row purge only passed once the five coincidentally-matched report items its bullets would have drifted were resolved inline first (the purge's pre-flight refuses otherwise).
- **D3 — archive by gate, not by calendar.** A status report moves to `docs/status/archived/` only when its annotation gates are green (`check-rows --strict` + `bare-rows` + `prose-items`), checked BEFORE the `git mv`. Mass-annotating the whole `docs/status/` backlog is scheduled only when the unarchived count nears the battery threshold (23).
- **D13 — AGENTS.md stays load-bearing.** The fleet's 220-line warning is advisory and accepted: moving gotchas out of the auto-loaded file caused the lint `--dir` mistake twice. Trims come from prose, never from gotchas.
- **D14 — file-size gate runs at 900 lines.** `.buildflow.yml` raises the fleet default (350) with rationale inline: the sentinel fact table's length IS the sentinel count, cli.go carries the Execute reuse invariants, and cohesive table-driven test files are by-design large (17 of 32 findings were `_test.go`). Function-level complexity stays governed by funlen/maintidx.

### docs-gates adoption (2026-11-14)

The docs-health battery gates this repo's living docs and `docs/status/` corpus. `.docs-gates.json` pins cadence and the `audit_max` ratchet — everything else rides the fleet defaults (report dir `docs/status`, planning extra globs, strict ratchets).

- **Surfaces.** CI `dogfood` job runs the battery via pinned `go run github.com/Artmann-Technologies/docs-gates/cmd/docs-gates@v0.6.0 run .` — bump the tag when a new docs-gates release lands (dependabot cannot see `go run @version` pins). Keep the pin on the major.minor the local binary reports (`docs-gates version`): the pin moved from v0.3.1 to v0.6.0 on 2026-12-08 (ten gates instead of five — audit-all, stub, citations, stamps, vocabulary, agents joined), and since v0.4.0 the audit-all matcher requires an item's tokens to share ONE living line, so a CI/local version split makes the two surfaces judge the corpus differently (v0.3.1 was green at five gates while v0.6.0 failed audit-all with 144 unharvested items). BuildFlow's compiled-in docs-gates provider rides the default pipeline AND pre-commit mode (`buildflow -s docs-gates` for the step alone); it execs the `docs-gates` binary from PATH, so hosts without the fleet-installed binary fail the step with the install hint.
- **Deliberately NO flake input.** docs-gates' flake carries a PRIVATE erraudit input (git+ssh); consuming any of its outputs would force a private fetch on CI and public clones. The system binary + the pinned `go run` are the only surfaces.
- **Near-bar cadence is intentional.** `max_unarchived: 23` holds exactly one report of headroom until TODO SU22 (the 2026-11-08_02-29 archive batch) lands and returns it to 20. Expect a CI dogfood red when a report ages past `oldest_days: 45` or a 24th report lands: run the archive ritual (D3), never pin the gate further.
- **`audit_max` is a drain ratchet, not a pass.** (2026-12-08) `audit-all` replays every historical report item and fails while more than `audit_max` are unharvested. It was pinned at 124 — the corpus count after the first drain pass — so the CI pin could move to v0.6.0 without a red; the debt is real and is drained report by report (annotate DONE / NOT-DO with evidence through the docs-health writer tool, route true opens into TODO_LIST), lowering the pin to the exact residual after every batch. Never raise it.
- **ROADMAP gets a quarterly trim (D40).** At the start of each quarter, walk `ROADMAP.md` once: drop what shipped (its home is FEATURES.md + CHANGELOG.md), turn raw ideas older than two quarters into TODO_LIST rows or delete them, and re-date the section headers. The docs-health HARVEST pass is the vehicle; nothing else schedules it.
- **Living-doc edit ritual.** Before any TODO_LIST/ROADMAP/CHANGELOG edit, run `docs-freshness --pre-flight` (stdin the candidate lines; rewrite only on SAFE), then the battery (`docs-gates run .`) BEFORE the commit, never after (the ungated-train lesson). Strikes ride `scripts/safe-strike.sh` from the docs-gates checkout — unique-text anchors, `[^|]*`-bounded cells, never row-number seds.
- **Annotate before strike (2026-12-09 lesson).** A TODO row binds report items by wording, so purging the row before those items carry verdicts flips them to unharvested: freshness FAILs and audit-all climbs past the pin (R13 and SA8 cost two flipped items, 99 against the pin 97). Order for every strike: find the items the row binds (`docs-gates freshness . --explain-item '<needle>'`), annotate them in their reports, pre-flight the verdict words (boundary tokens such as `references` and `decide` refused the first purge), then `safe-strike.sh --apply --batch --purge`, the battery, and one commit made at once (the daemon otherwise splits the ritual across two heuristic commits).
- **Never `--battery` with `--purge`, never re-strike, never restore from HEAD (2026-12-10 lesson).** `safe-strike.sh` runs a `--battery` leg BEFORE the purge, that leg fails on the rows it just struck (cadence `SHIFTED STRIKE`), and the script exits with struck rows still in the tree, where the auto-commit daemon commits them within minutes; a second strike over an already-struck line doubles the markers (`~~~~| SU11 |`). The ritual that survived: capture the pre-strike commit (`BASE=$(git rev-parse HEAD)`), require TODO_LIST.md to carry no strike marker before the first strike, run `--apply --batch --purge` without `--battery`, restore from `$BASE` (never from HEAD, which may already be the struck commit) on any non-zero exit, then `docs-gates run .` by hand and one commit. The purge pre-flight models ADDED lines only, so diff `docs-gates freshness . --audit-all --audit-max=1000` before and after the purge and resolve what the removal flips first (five rows cost seven pointer verdicts). Verdict words sit near DF boundaries too: `failed`, `binary`, `internal` and `docs-gates` each refused a purge or a pre-flight.
- **The pre-flight stamp records BYTES, and dprint re-pads tables.** `docs-freshness --land-parity` compares the recorded SAFE batch verbatim, so a later formatter pass that widens a table cell breaks it with the same "retyped bullet" wording as a human rewrite (hit 2026-12-07 on the EX ledger). Re-record instead of clearing: move the section out of the file, run `--pre-flight` with the FINAL formatted lines, land them back, then confirm `--land-parity` AND `dprint check` both pass. `--clear-stamp` drops the guarantee and is only for deliberate divergence. SKILL.md edits are fan-out edits: after touching `.agents/skills/cmdguard/SKILL.md`, run the guard (`bash ~/projects/crush-config/scripts/check-skill-fanout.sh`) and read the skill THROUGH `~/.config/crush/skills/cmdguard` — verify the delivering layer, not just the commit.
- **No backslash-escaped backticks inside an inline code span.** `` `at \`<hash>\` `` is not valid Markdown (a backslash escape does nothing inside a code span), so dprint pairs the backticks shifted by one and strips the spaces around every later code span on that line: a full `buildflow --fix` run removed the space between the closing backtick and the next word at six places in the D2 bullet above on 2026-12-08, and `docs-gates annotate` caught it as `F/spacing: space stripped around inline code`. Write a command that contains backticks in a double-backtick span instead, e.g. ``docs-strike . --verdict 'at `<hash>`' --apply``.

- **Three `docs-gates annotate` verdict shapes that pass only one way (2026-12-30, ten findings repaired).** (1) a `` done at `<hash>` `` verdict is hash-checked against THIS repo only: a commit that lives in another repository is written `` done in the <owner/repo> repo at `<hash>` `` (the B/hash rule matches the `done at` phrase alone). (2) An apostrophe directly after a code span (a possessive right after a closing backtick) trips F/spacing "space stripped around inline code": rephrase around the code span instead of appending an apostrophe to it. (3) An escaped pipe inside a struck table cell reads as a cell boundary (G/uniform "strike crosses a cell boundary"): quote such output with `&#124;`.

### Adoption-surface conventions (2026-11-20, from the 41-review fleet audit)

The `docs/reviews/2026-11-17_16-14_cmdguard-docs-marketing-ai-skills-41-reviews.html` audit (10 findings, all resolved) left standing rules:

- **D15 — headline tiering.** README leads with WHY-SWITCH ("catches missing handlers, duplicate commands, and invalid flags at construction — not at 2am in production"); the website hero leads with WHAT-IT-IS ("From flags to shutdown, type-safe."). Each surface links the other (README header → cmdguard.lars.software; website hero → this repo). Do NOT converge the two lines — the tiering is deliberate.
- **One fact, one home.** Canonical surfaces: tag vocabulary → README "Flag Tags Reference" (13-tag superset); validate rules → README "Validate rules" table + website type-safe-flags guide (same 10-rule registry, `flags_validate.go:57-67` is the source); sentinel counts → `docs/ERROR_REFERENCE.md` only (generated — derive counts with `rg`, never hand-count); coverage number → the CI-generated badge `.github/badges/coverage.svg` (committed by ci.yml on every master push, never hand-edited; it reports FLEET-TOTAL coverage by owner decision 2026-11-21, so core-only headline numbers in README/AGENTS are deliberate tiering, not badge drift; Codecov is not activated for this repo and its badge stays "unknown"); feature availability → "(since vX.Y.Z)" annotations at each mention (CHANGELOG is the version source). SKILL.md, website guides, and AGENTS.md point at these homes instead of restating.

- **D16 — every numbered next step a session executes goes into the `todos` tool first.** A step that lives only in a chat message is lost at the next restart; the 2026-11-08 self-critique report asked for this line (§e3) and it was added on 2026-12-30.

### Lint Strategy

**Goal:** 0 lint issues via real code fixes, not silencing linters.

**Branded-ID gate (brandid-lint BD003, adopted 2026-11-20):** identifier-typed
params/returns/fields use strong types (`TaskID = id.ID[TaskBrand, uint]` in
examples/taskctl; go-branded-id is a direct root-module dep) or carry a
reasoned `//brandid-lint:ignore(BD003)` directive — flag-struct fields stay
primitive (cmdguard binds flags by reflection; brand at the action boundary)
and group IDs stay `string` (cobra `Group.ID` interop: help-section labels,
not entity identifiers). Gate runs via BuildFlow (`tool_options` in
`.buildflow.yml`) and the CI `branded-ID gate` job (pinned `linter/v0.5.1` —
bump manually on new linter tags). Keep suppression directives trailing the
declaration line and the whole line ≤ 120 chars: golines must not rewrap a
directive away from its declaration.

**BuildFlow baseline rule accepts (`.buildflow-baseline.json`, adopted 2026-12-08):** every entry is a documented deliberate non-fix, reversible by deleting the line — `erraudit:stdlib_constructor` + `erraudit:generic_return` (the acceptance posture SA3 asked to machine-artifact: the facts table, codes and hints ARE cmdguard's error family and go-error-family adoption stays ROADMAP-parked; returning `error` is standard Go and erraudit's own default leaves the rule off), `library-policy:github.com/spf13/cobra` (cmdguard IS the cobra wrapper with fang integrated, ADR-001); per FINDING id (never per rule) the baseline also carries the seven `github.com/samber/do/v2` import sites (R8, added 2026-12-08 to 2026-12-16: cmdguard wraps samber/do as its DI container, `doctor` is its health surface, and the httputil companion precedent is APP-class only) and core's five `encoding/json` v1 sites (the byte-parity emitters, see below). The other two deliberate-non-fix families live where the TOOL reads its config, because a rule accept cannot retire an error-severity finding under `--fix` (see Testing & Build): go-structure-linter's four layout rules (`agent-config` = D13, `assets-directory`, `internal-directory` — public sub-modules live at the repo root, SVGs are docs artifacts — and `testdata-directory` — the `describe_golden*.go` names are intentional) are excluded in `.go-structure-linter.yaml`, and the samber/lo suggestions are switched off at the source with `tool_options.go-auto-upgrade.selector: recommended,-lotidy` in `.buildflow.yml` (`samber/lo` is not in the module graph; adopting it is an owner dependency-budget decision, not a rewrite to apply — and `-stdlib2lo` alone is a no-op because the `lotidy` coordinator emits them). NOT accepted, still visible: the `branching-flow` families (reviewed non-fixes, next paragraph), `encoding/json` v1 in the lint CLI (json/v2 would force `GOEXPERIMENT=jsonv2` on every CLI consumer until it is the default), `vulnix` nixpkgs advisories (a direct scan of the devShell closure on 2026-12-08: 21 toolchain derivations with advisories; the flake ships no package, so the remedy is the nixpkgs bump, never a whitelist), `module-inventory` (the untracked local `go.work` carries other sessions' go-output `use` lines; fixed upstream by BuildFlow MI1 at `e898b7e96`, master `abdaa3270` on 2026-12-30, which stopped reading `go.work` — the infos vanish with the next BuildFlow binary bump, `4ce7f37` still reports 13). `art-dupl` runs at `threshold: 15` statements (`.buildflow.yml`) because the provider also crawls `_test.go` files.

**Branching-flow classes are reviewed non-fixes (R10; sites traced 2026-12-09, recorded 2026-12-19).** `buildflow -s branching-flow` reports 75 findings in 13 classes, none a defect. PHANTOM-COLLISION (26) and PHANTOM-TRANSPOSE (9) ask for branded types on same-type parameter pairs (`name`/`shorthand` in `AddGlobalFlag`, `minArgs`/`maxArgs`, `host`/`portStr`, `title`/`defaultValue`) and on concept slots: a branding pass changes public constructor signatures, so it is a v6 decision, not a v5 fix. BOOL_BLIND (6) flags the named bool fields of `CLI`, `cliSpec`, `commandSpec`, `FlagTag`, `boolTagSet` and `FlagDescription` (they mirror the struct tags and read better than bit flags). ANTI_PATTERN_large-struct (4) flags `CLI` (38 fields), `cliSpec` (20), `commandSpec` (19) and `FlagTag` (17): the fields ARE the state. ANTI_PATTERN_base-naming (2) flags `Baseline`/`BaselineEntry` in the lint CLI. COMPOSITION_mixin (2) flags `FlagDescription`/`flagMetadata` and the two copy-on-write registries. FLAG_PARAM (4) flags bool parameters of `AddGlobalBoolFlag` and the `AssertBool*` helpers. IFACE_COMPLETE (2) flags `PromptRunner` and `TypeCodec` (the interface IS the injection point). DO_override-in-prod (2) flags `Override`/`OverrideValue` (the public test seam), DO_injector-in-service (1) the `Scope` wrapper, CONTEXT_PROPAGATION (1) `NewBranchingFlowContext`, PHANTOM-PLUMBING (1) `(host, portStr)`. All 15 INDEX_OUT_OF_RANGE sites were traced by hand (DP loops, `strings.Split`, static tables, guarded frames) and cannot panic by construction. A finding OUTSIDE these classes is a real defect; a new finding inside one needs a one-line reason here.

**What was fixed (code refactored):**

- `wrapcheck` in `output.go` — external errors now wrapped via `wrapIfError` helper (nil-safe)
- `funlen` in `type_handler_kinds.go` — `registerKinds()` split into 7 focused helpers
- `funlen` in `type_handler_custom.go` — `registerCustomTypes()` split into `registerEnumTypes()` + `registerValueTypes()`
- `cyclop`/`funlen` in `cli.go` — `initialize()` split into `ensureScope()` + `setupPersistentPreRun()`
- `paralleltest` in `type_handler_test.go` — added `t.Parallel()` to all test functions and subtests
- `wrapcheck` in `type_handler.go` — `dispatchRegister` return errors now wrapped with `fmt.Errorf("registering flag %q: %w", ...)`
- `ireturn` — `TypeHandler`, `ConfigFileLoader`, `do.Injector`, and `koanf.Parser` added to global ireturn allow list (legitimate interface returns). Zero per-file ireturn exclusions remain.

**What remains as documented design decisions (`.golangci.yml` exclusions):**

- `gochecknoglobals` for `globalTypeRegistry`, `globalValidators`, `regexCache` — package-level registries are the COW pattern's foundation (ADR principle #11); injecting them would break the public `RegisterTypeHandler`/`RegisterValidator` API
- `gochecknoglobals` for `argsKey`/`configKey` in `cli_command.go` — context keys must be package-level (Go convention)
- `forbidigo` for `example_test.go` — godoc examples must use `fmt.Println`
- `godox` — the former `TODO(v5)` source-pattern exclusion was REMOVED (2026-11-08): v5 shipped and all 5 `TODO(v5):` markers were resolved by the renames it tracked (`CommandMetadata`, `TypeCodec`, `HuhPrompter`; `SetConfig`/`RegisterInScope` deletions). Zero `TODO(v5)` markers remain in the tree. The discipline stands: fix the work, defer it to ROADMAP, or scope a marker to `TODO(vN)` — never accumulate open TODOs behind a pattern exclusion.

**Exclusion count:** 4 per-file v5 exclusion rules (`type_codec.go`/`flags_validate.go`/`cli_command.go` gochecknoglobals, `example_test.go` forbidigo) + 4 ireturn allow-list entries + 1 `paralleltest` path exclusion for `flightrecorder/.*_test\.go$` (process-wide singleton) + 1 `schema/` path exclusion (`exhaustruct_v5` + `tagliatelle`, 2026-11-02: JSON Schema field names are fixed by the spec and Property/Hints literals are deliberately partial under `,omitzero`). The godox exclusion count went to zero when v5 shipped (see above). Track this number — if it increases, investigate whether the new exclusion is a real fix or a shortcut.

**Inline (per-line) nolints, tracked like exclusions (2026-11-08):** two in the sentinel-fact cluster — `sentinelFacts()` carries `//nolint:funlen,maintidx` (the canonical data table's length IS the sentinel count; splitting it by class risks the classification-precedence order where the generic `ErrFlagParseFailed` wrapper must stay last) and `referenceClassOrder` carries `//nolint:gochecknoglobals` (fixed section order keeps the generated reference byte-stable). Do not "fix" these by splitting the table or injecting the order — that churns a machine-contract file for a metric that guards logic, not data. The v5 tree adds `execCtx context.Context //nolint:containedctx` on `CLI` (cli.go) — the field holds exactly one Execute call's context to work around cobra's stale-subcommand-ctx shadowing (see Repeated Execute gotcha); it is not a long-lived stored context.

**Exclusion linter names must match the enabled linter name.** The enable list uses `exhaustruct_v5`; the path exclusions for `pkg/cmdguard/`, `examples/`, `benchmarks/`, `tests/` must also say `exhaustruct_v5`. When the linter was renamed (v5 migration), the exclusion entries kept the dead name `exhaustruct` and silently matched nothing — 41 findings appeared repo-wide (fixed 2026-10-04). After any linter rename in the enable list, grep the exclusions for the old name.

### v5 Design Principles

1. **Single type parameter on CLI only** — `CLI[T]` parameterizes on config. `CLIOption` and `CommandOption` are **non-generic** (`func(*spec)`); per-command flag types flow through `Command[T,F]`.
2. **Non-generic options** — Metadata options (`WithShort`, `WithLong`, `WithExample`, `WithAuditLog`, `WithConfigFile`, `WithStrictValidation`, `WithPlugin`, …) take **zero** type parameters. Type safety is preserved via generic constructors that _return_ non-generic options: `WithSubcommands[T,F](...)`, `WithPreRunE[T,F](...)`, `WithConfigValidation[T](...)`, `WithPostFlagParse[T](...)`, `WithCleanup[T](...)`. This eliminates the v2 "7 type params per command" explosion.
3. **No Panics** - All operations return errors
4. **DI-Powered** - samber/do/v2 for dependency injection
5. **Typed Flags** - Struct tags for flag definitions
6. **Builder registration** — `NewBuilder[T](cli)` + free functions `Add`/`AddParent`/`Try` collect constructor errors (no ladder); `Build()` attaches atomically or reports the first error. `AddCommand`/`AddCommands` remain standalone functions (not methods) over the same prepare/attach path, for v4-style call sites and raw batches
7. **Env tags** - `env:"VAR_NAME"` struct tag reads from environment
8. **Counting flags** - `count:"true"` tag enables -v/-vv/-vvv pattern
9. **Signal handling** — `WithSignalHandling()` cancels context on SIGINT/SIGTERM; `WithGracefulShutdown()` additionally triggers DI service shutdown (implies the former)
10. **Rich output** - OutputTable/OutputResult with 16 formats via go-output v0.39.1 registries
11. **Copy-on-write registries** — `FlagRegistry` shares global type/validator registries via copy-on-write; reads use the shared maps, writes trigger a lazy clone. `RegisterTypeHandler()`/`RegisterValidator()` write to global defaults (visible to instances that haven't cloned); `FlagRegistry.RegisterTypeHandler()`/`FlagRegistry.RegisterFlagValidator()` trigger COW clone and write to instance-local maps
12. **Typo suggestions** - `SuggestFlag`/`SuggestCommand` with Levenshtein
13. **Full sentinel coverage** - All 40+ errors identifiable via `errors.Is()`
14. **Generic helpers** - `textMarshal[T]`/`textUnmarshal[T]`, `renderAndWrite`/`marshalAndWrite`, `branchWithCtx`
15. **Modular sub-modules** — 7 optional importable sub-modules (`glamour`, `prompts`, `spinner`, `telemetry`, `flightrecorder`, `lint`, `schema`) isolate heavy or niche dependencies; core stays lean. `flightrecorder` has **zero** external deps (uses Go 1.25+ `runtime/trace`); `schema` imports only core + stdlib. Extension hooks: `WithHelpTransform[T]()` (markdown rendering injection point), `PromptRunner` interface + `SetPromptRunner()` (prompt injection point). Import a sub-module only when you need its feature. **Dependency budget** (direct requires per go.mod, 2026-12-16 post-ADR-002): core 3 (`cobra` + `samber/do/v2` + `pflag` — the whole point of the split), glamour 3, prompts 2, spinner 3, telemetry 3, flightrecorder 2 (sibling requires: core for testutil + v5), lint 6 (5 + core for testutil), schema 0; the ROOT module keeps the heavy requires (fang, lipgloss, go-output, koanf, auditlog) and `go-branded-id` for the BD003 gate. Adding a direct dep to any module needs a reason written into that module's go.mod commit — if a feature can live behind a sub-module, it must.
16. **Audit log integration** — `WithAuditLog(plugin)` wires `samber-do-auditlog` into the DI injector; `AuditMiddleware[T]` / `WithAuditMiddleware[T](plugin)` (auditlog.go) additionally record command execution events (PhaseBefore/PhaseAfter + duration ms + error) via `Plugin.RecordCommand` — pair with `WithAuditLog` using the same plugin; nil plugin = passthrough; `cli.AuditLog()`/`cli.AuditLogReport()` for programmatic access; `AuditLogServiceByName`/`AuditLogFailedServices` query helpers; `ExportAuditLog[T]` supports 11 formats (html, json, ndjson, csv, tsv, mermaid, dot, d2, plantuml, tree, htmltree). No built-in subcommand — consumers export via their own flag/env pattern (e.g. `DO_AUDITLOG_ENABLED` + `AUDIT_LOG_FORMAT`)
17. **Plugin system** — `Plugin` interface bundles custom type handlers + validators; `RegisterPlugin()` applies globally, `WithPlugin()` / `FlagRegistry.RegisterPlugin()` apply per-instance
18. **Nested config structs** — `ParseFlagTags` recurses into nested structs; `FieldTag.Index` tracks the reflect path for flattened flag registration
19. **Docs generation** — `cli.GenerateDocs(w)` writes markdown documentation for the full command tree to any `io.Writer`. It renders from the SAME source as the machine contract (`flagsFor` in describe.go): an eight-column table (flag, type, env, default, values, required, secret, help) with inherited flags in their own section and cell-level table escaping. `docgen_drift_test.go` fails the build if a contract fact stops appearing in the markdown — do not reintroduce pflag's `FlagUsages` as the source
20. **Go workspace** — `go.work` spans 9 modules (the core module + the root module + 7 sub-modules) for unified local builds; LOCAL ONLY — untracked since d29bc4d (a fresh clone builds the published module without it)
21. **Machine-readable contract** — `Describe()` / `WriteDescription()` emit versioned JSON (`schema_version`) of the whole command tree, and a hidden `describe` command is auto-registered at `Execute` time (a consumer-defined `describe` wins; `WithoutDescribeCommand()` opts out). Flag metadata pflag cannot model (env, required, values, count, prompt, validate) is stored in cobra annotations at wiring time.
22. **Atomic batch registration** — `AddCommands[T](cli, cmds...)` prepares and validates every command before attaching any, accepts heterogeneous flags types via the sealed `AddableCommand[T]` interface, and keys duplicate detection on the cobra command name (`"list [path]"` collides with `"list"`). `AddCommand` is now a thin wrapper over the same prepare/attach path.
23. **Hints separate from messages** — error text stays stable for parsing and tests; `ErrorHint(err)` supplies one actionable fix per sentinel and is emitted as `hint` in the JSON error envelope, plus a `Hint:` line under human-readable errors (fang's default view and the plain cobra path; `WithoutErrorHints()` opts out). A coverage test fails when a classified sentinel lacks a hint.
24. **Batteries are the DEFAULT** — v5 turns on strict validation, signal handling with graceful DI shutdown, strict config keys, hints, auto `doctor`, and auto `version` (when a version is set) at `NewCLI`; each has a `Without*` opt-out and `WithoutBatteries()` drops the set wholesale. `WithBatteries()` re-enables the set explicitly (useful after an opt-out, since options apply in order); `NewApp(name, short, defaults, build, opts...)` constructs the CLI, runs `build` to register commands, and discards the half-built app on error
25. **Validation is enforced at run time** — `required`, `values`, and `validate` tags are checked after flag parsing for both the root registry and each command registry, against the value a flag actually resolves to (flag > env > tag default). `min`/`max` on string fields mean length (`minlen`/`maxlen` internally). Introspection commands (`describe`, `version`, `doctor`, `completion`, `help`) skip _required_ enforcement so an agent can always discover the CLI.

### Key Gotchas

#### Testing & Build

- `t.Setenv` + `t.Parallel()` = panic — use `//nolint:paralleltest`
- `NoFlags` is a distinct named type (`type NoFlags struct{}`, not an alias) — use `(NoFlags{})` with parens for comparisons
- **Nested modules** — `go build ./...` from the repo root does NOT descend into the sub-module directories (each has its own `go.mod`, at the repo root). Build/test them individually: `for m in glamour prompts spinner telemetry flightrecorder lint; do (cd $m && go build ./... && go test ./...); done`
- **A go-output root bump does not move its sub-modules.** go-output v0.39.1's own go.mod requires none of its eleven sibling modules (only local `replace` lines, which consumers ignore), so a consumer's sub-module versions come from its own indirect pins and its other dependencies: cmdguard resolves `go-output/serialization` v0.38.7 through `samber-do-auditlog`, and `go get …/serialization@v0.39.1` in the root is undone by the next `go mod tidy`. The visible difference is JSON Lines: serialization v0.39.0+ registers an arbitrary-data renderer for `jsonl`, so `OutputResult` with `--output jsonl` and a struct rendered fine in every workspace-mode run (the untracked `go.work` carries a `use` line for a sibling go-output checkout) and returned `ErrFormatRequiresTypedData` under `GOWORK=off` and in CI; one hard-coded test list stayed red locally for two weeks. `TestOutputResult_AnyData_JSONL` now pins both sides by probing `output.RegisteredUnknownFormats()`, and `jsonl` sits in neither hard-coded list. Do not "fix" the local red by pinning a sub-module newer than the graph needs.
- **go.mod publish shape vs GOWORK=off tidy (2026-11-02 incident)** — `go mod tidy` with `GOWORK=off` rewrites the local-path-replaced sibling requires (root: flightrecorder/glamour/spinner; sub-modules: cmdguard/v5) to unfetchable pseudo-versions (`v0.0.0-00010101000000-000000000000`) — the go-release "replace leak" poison for published tags. Workspace-aware tidy keeps real pins. `check-all`'s tidy step is workspace-aware for this reason; do NOT re-add `GOWORK=off` there. Before tagging ANY module: requires must pin real versions (root shape = real pin + unversioned `replace => ./dir`; sub-module release shape = real pin + version-scoped `replace <mod> vX.Y.Z => ../`, bumped together — the lint/v0.1.0 pattern; between releases sub-modules carry unversioned replaces for GOWORK=off dev builds, see docs/status/2026-11-02_03-07). If go.sum flaps between daemon commits, settle with `nix develop -c go mod tidy` (workspace-aware, go1.27.3) in each module, or point `GOWORK` at a go.work whose `use` lines cover only this repository's nine modules (the untracked local go.work also pulls a sibling go-output checkout), then confirm `GOWORK=off go mod tidy -diff` is clean in every module — a root dependency bump needs that pass in all nine go.mod files, because every sub-module resolves the local root's requirements
- **Sandboxed treefmt vs toolchain download** — `flake.nix` pins `goPkg = pkgs.go_1_27` and wraps the treefmt `goimports` formatter with `GOTOOLCHAIN=local` + `goPkg` on PATH. goimports shells out to `go` for import resolution; in the sandboxed `nix flake check` there is no network, so if `goPkg` is older than the `go` directive in go.mod, the check fails on every Go file with `go: download goX.Y.Z: ... connection refused` under "formatting failures detected". Rule: `goPkg` major.minor must be ≥ the go directive. Symptom signature and fix pattern shared with httputil (2026-09-23 incident).
- `flake.nix` provides devShell + formatter + format check only (no `buildGoModule` or vet checks)
- **Never leave a red-by-design test in the working tree (2026-12-07)** — the auto-commit daemon commits within minutes; a newly written tripwire test that correctly failed on a stale doc sat red on master for ~90 minutes until its fixture was fixed. Dispatch rule: a pinning test lands together with the fix for whatever it pins, or reports the mismatch without committing the test.
- **Subagent dispatch dies mid-flight (z.ai, 2026-12-07)** — the 5-hour usage limit and the local provider proxy (`127.0.0.1:8107`) both dropped agents between edit and report. Prompts must be edit -> verify -> report with a tree that stays green if the agent dies after the edit; verify by re-running the command, never by trusting (or waiting for) the report.
- **The daemon sweeps untracked build outputs into git** — two 18 MB example binaries (`examples/config-explain/config-explain`, `examples/docs-generator/docs-generator`) were committed on 2026-11-08 and reported as `binary-check`/`go-structure-linter` errors for 29 days; `.gitignore` now lists each example binary path. A stale `result` symlink likewise poisons `vulnix` (it scanned an Oct-4 `treefmt-check` closure): `trash result`.
- **lychee parses generic call syntax as a link** — `` `WithPreRunE[T, F](fn)` `` in a table cell is `[text](url)` to lychee (`docs/fn` not found); keep a code-span boundary between `]` and `(`. `lychee.toml` excludes the four point-in-time `/archived` directories the preflight names.
- **Single-step BuildFlow runs skip upstream producers** — `buildflow -s vulnix` prints `vulnix 0ms` and a vacuous "0 findings" (the step's inputs come from the full pipeline); in a full run it is `noop` unless a built store path is present. The 33 vulnix advisories of 2026-12-07 were a stale `result` symlink pointing at a trashed 18 MB binary. Judge input-dependent steps (vulnix, nix-hash-fix, nix-build-verify) from a full run, never from `-s`.
- **A baseline rule accept does not retire an error-severity finding under `--fix`** (BuildFlow 6287ca2, 2026-12-08): with `go-structure-linter:agent-config` accepted, `buildflow -s go-structure-linter` exits 0 while `buildflow --fix -s go-structure-linter` still exits 69 and counts it (the machine output stays empty). Silence such a rule in the tool's own config; baselines are for warning-level noise.
- **Baseline refs carry the producing tool's name** — the samber/lo suggestions are `stdlib2lo:<rule>`, not `go-auto-upgrade:<rule>`; `buildflow baseline add` rejects unknown tool names, and a wrong-prefix accept lists fine but removes nothing (five inert entries sat in the baseline on 2026-12-08). Run `buildflow list providers --json` before writing a rule accept.
- **Pre-commit hook, two files: which one runs depends on `core.hooksPath`.** The tracked `.githooks/pre-commit` is ADVISORY (a BuildFlow failure prints a warning and the commit continues); it is live only where the `core.hooksPath=.githooks` convention is set. On 2026-12-09 this clone carried no `core.hooksPath` at all (`git config --list --show-origin` had no hook entry), so the live hook was the HARD `.git/hooks/pre-commit` that `buildflow precommit install` generated: `set -e` around `buildflow --build-mode pre-commit --staged-only`, so a failed run refuses the commit. At a machine load around 100 that run loses Go steps to spawn starvation (`[Transient:pipeline.environment_starvation]`, `test-compile ... go killed after 48s`), the commit is refused, and the auto-commit daemon lands the change under its heuristic message minutes later. Check `git rev-parse --git-path hooks` before trusting either wording, and re-run a refused commit once the load has dropped (the same staged file passed in 19 s at load 45). The old license-check Go 1.27 fleet blocker is gone: BuildFlow auto-defers the go-licenses stdlib class since 2026-10-07. Hard walls: `nix run .#check-all` and CI. Convention (decided 2026-12-18): the hard hook is the one `buildflow precommit install` generates; the tracked `.githooks/pre-commit` stays advisory and is never wired through `core.hooksPath`.
- **Release workflow lint args** — `golangci-lint-action` already supplies the `run` subcommand, so `args` must be `./...`, never `run ./...` (the latter executes `golangci-lint run run ./...` and exits 7). This broke the v4.3.0 tag's release run; it is fixed on master and on `release/v4`.
- **Every `go` fence in the website docs is checked (since 2026-12-30).** `scripts/check-guide-sync.sh` builds the complete programs (`compile_samples` in `scripts/check-docs-api.py`) and type-checks every other fence through `scripts/check-docs-fragments.py`: a fence is split into top-level items, classified (`stmt`, `mixed`, `decl`, `import`, `options`, `expr`), wrapped into its own `package frag` inside the same throwaway doc module (a small prelude declares only the bindings a fragment references: `cli`, `cfg`, `err`, `ctx`, inferred `xHandler`/`xCmd`/`XFlags`/`xErr` families), and all fragments of one shape go through ONE `go vet` run with diagnostics mapped back to the doc line. A fence that cannot be classified fails as `unclassified`; the only opt-out is `// skip-validate` inside the fence. Scope is `website/src/content/docs/**/*.mdx` (repo `README.md` and `docs/*.md` fences are not compiled). First catch: the lifecycle guide's `WithDoctorCheck` example lacked its type argument. Budget: the whole gate runs in about 20 s.
- **`master` requires six CI checks (2026-12-30, TODO CI3).** The `master-protection` ruleset (`gh api repos/LarsArtmann/cmdguard/rulesets`, id 27045498; deletion and non-fast-forward stay) requires `lint / lint` (the reusable workflow's job name), `test (1.27)`, `nix-check`, `gowork-off`, `branded-ID gate` and `dogfood` on every pull request, with `strict_required_status_checks_policy: false`. The `Website` workflow is path-filtered, so it is deliberately NOT required (a path-skipped workflow never reports and would block the PR forever); `benchmark` and the sub-module smoke matrix stay informational. The `required_status_checks` rule gates DIRECT pushes too and the ruleset carries an empty `bypass_actors` list (`gh api repos/LarsArtmann/cmdguard/rulesets/27045498`), so nobody — admins included — can land a commit on `master` without the six checks passing on that exact commit (verified 2026-12-31: a direct push was rejected with `6 of 6 required status checks are expected`). Every master landing therefore goes through a pull request, the auto-commit daemon's backlog included: branch off master, open a PR, merge when the checks are green, then realign master (`git branch -f master origin/master` from the branch, or `git switch master` + `git reset --mixed origin/master` after a squash merge) and clear the failed sync's runstate with `git town status reset`. Before opening that PR, make the docs battery green locally (`docs-gates run .`) — the `dogfood` job is one of the six required checks and its gates `annotate`/`cadence` judge `docs/status/`.
- **Action pins are commit SHAs, never tag-object SHAs (2026-12-29)** — `gh api repos/O/R/git/ref/tags/<tag>` returns the annotated tag OBJECT for `anchore/sbom-action` (`object.type` = `tag`); a `uses:` line carrying that SHA resolves to no commit, and the release-only SBOM steps had never run to expose it. Dereference before pinning: `gh api repos/O/R/git/tags/<object-sha> --jq .object.sha`. Audit every pin with `gh api repos/O/R/git/commits/<sha> --jq .sha` (must equal the pin; a tag object answers 404). The same pass: `lychee` 0.24.2 (the version `lycheeverse/lychee-action` v2.9.0 installs) has no `--exclude-link` or `--exclude-mail` flags; the weekly Links workflow runs two passes, Markdown on disk and MDX with `--base-url https://cmdguard.lars.software`, and `lychee.toml` excludes the private `erraudit`/`timesheets` repos (they answer 404 to this repository's token; in a TOML literal string one backslash is one backslash).

#### Cobra Behavior

- `PostRunE` is NOT called when `RunE` errors (Cobra semantics)
- `AddCommand` calls `cmd.Validate()` as defense-in-depth even though constructors already validate
- `CommandInfo.FullPath` is set via `cobra.CommandPath()` inside the handler closure, NOT at registration — empty in unit tests unless run through cobra execution

#### Flag System

- **Counting flags** — must use `int` type with `count:"true"` tag; don't reuse flag names from root config
- **Repeated Execute / CLI reuse** — `Execute`/`ExecuteWithArgs` reset per-flag state at every call (`resetFlagStateForReuse` in `cli.go`): `Changed` markers across the whole command tree, values to defaults, and the typed config to a post-constructor snapshot (`pristineConfig`, taken at the end of `initialize`, restored in place so DI/context references stay valid). Two pflag traps baked into the reset: slice values APPEND on `Set` after their first write and cannot re-read their bracketed `"[a,b]"` default, so `stringSlice` flags get a fresh Value built in a scratch FlagSet and transplanted (`f.Value` is public; re-registering in the real set would PANIC — pflag forbids redefinition); other appending kinds (`intSlice` etc., raw cobra escape-hatch only) self-protect because their bracketed default fails the element parser, so `Set(DefValue)` is a no-op and only `Changed` resets. Fields without tag defaults are never rewritten by `ParseFlags` (early return on empty `tag.Default`), which is why the pristine restore exists — the flag reset alone leaves those fields stale. v5 adds two more reuse invariants: `cli.flowCtx` is rebuilt per Execute (a cached flowCtx would carry run 1's cancelled NotifyContext into every later run — the 2026-11-08 `doctor`-idempotency bug), and PersistentPreRunE must derive the command ctx from `cli.execCtx` (the current run's ctx), because cobra subcommand contexts persist across executions — `SetContext` in PersistentPreRunE shadows the root ctx FOREVER, so run 2+ would otherwise inherit run 1's cancelled context (symptom: `DI: health check timeout: context canceled` on every command after the first). Fourth invariant (since v5.2.0): every `Execute` restores each command's `Long`/`Example` from the pristine-help snapshot before re-applying help transforms, so styling never stacks across runs (`restorePristineHelpText`).
- **Copy-on-write registries** — `FlagRegistry` shares global `typeRegistry`/`validatorRegistry` lazily via `share()` and clones only on first write via `register()`. Package-level `RegisterTypeHandler()`/`RegisterValidator()` write to global defaults (visible to instances that haven't cloned); `FlagRegistry.RegisterTypeHandler()`/`RegisterFlagValidator()` trigger the lazy clone and write to instance-local maps. Reduces NewCLI by ~48%.
- **Direct go-output usage** — Users import `output.FormatTable`, `output.FormatJSON`, etc. directly from `github.com/larsartmann/go-output`; cmdguard only re-exports the `OutputFormat = output.Format` type alias. No `ParseOutputFormat`, `SupportedFormats`, `IsFormatSupported`, or `Format*` constant re-exports.
- **Regex validation cache** — `validateRegex` caches compiled patterns in `sync.Map` (concurrency-safe; tests run in parallel)
- **Integer overflow** — `int8`/`int16`/`int32`/`uint8`/`uint16` flag values are range-checked at parse time → `ErrValueOutOfRange`
- **Iterator methods (`iter.Seq`)** — `TagsSeq()`, `FlagNamesSeq()`, `PathSeq()`, `ChildrenSeq()` are zero-allocation alternatives; the slice-returning methods return defensive copies
- **Accepted clone groups** — `art-dupl --semantic -t 3` reports only intentional sibling-pattern groups (3 as of the 2026-11-07 re-run: flags_validate/flag_helpers error-handling pairs; was 5 before the 2026-07-20 dedup pass); `-t 2` reports trivial 2-line snippets only. The remaining intentional sibling pairs are:

#### Config Files

- **Precedence** — explicit flag → `env:"VAR"` (with optional prefix) → config file → default value
- `WithConfigFile(paths...)` creates a `KoanfLoader` that auto-detects JSON/YAML/TOML by file extension; loads config BEFORE flag registration so config values become the new tag defaults, which flags/env still override
- Paths support `$ENV` and `~` expansion; missing files are silently skipped
- If the config struct has a `config` flag, its value overrides the default search paths
- **Nested structs supported** — `ParseFlagTags` recurses into nested structs; `FieldTag.Index` tracks the reflect path
- **Single loader** — `KoanfLoader` (in `koanf_loader.go`) is the only config loader. It uses koanf as a format parser (YAML/TOML/JSON), converts to JSON via `k.Marshal(json.Parser())`, then reuses `loadConfigFromJSON` (shared with the rest of the config system) for case-insensitive key matching and nested struct population. The `configload` sub-package has been deleted.
- **Key spelling vocabulary** — an accepted key is the canonical name (json tag if present, else the Go field name), and every field additionally accepts its flag name plus case/hyphen/underscore foldings (`LogLevel`, `loglevel`, `log-level`, `log_level` all set `LogLevel`). `config_keys.go` is the single vocabulary: value assignment, the set-fields bookkeeping, `v5.ConfigKeys` (schema emission), and strict-key checking all normalize to the canonical key BEFORE decoding. The split-brain trap this replaced: `MatchCaseInsensitiveNames` populated the struct from any casing while `FilterSetFields` matched only exact flag spellings, so `{"LogLevel": ...}` parsed but was then overwritten by the tag default. Any new config feature MUST consume the same normalized payload.
- **Strict keys are ON by default** — unknown keys are rejected with `ErrConfigUnknownKey` (dotted path + file + "did you mean" suggestion, nested/array paths like `servers[0].port`); `WithoutStrictConfigKeys()` opts out. Introspection is unaffected — `doctor` reports config problems via `CLI.ConfigDiagnostics()` and `WithDoctorSchemaValidator` adds an external JSON Schema check.
- **Provenance** — `config explain` (opt-in via `WithConfigExplainCommand()`, auto-registered at Execute like `describe`; consumer override wins) resolves every field to its source (flag > env > config file > default) in table or JSON; `CLI.ExplainConfig()` is the programmatic form. `secret:"true"` on a flag tag redacts values to `***` in every view while still reporting the source.
- **Schema emitter** — the `schema` sub-module (`github.com/larsartmann/cmdguard/schema`) turns `v5.ConfigKeys` into a draft 2020-12 document with `additionalProperties: false` (strict loading and the schema agree by construction). Properties marshal through `PropertyMap` with SORTED keys because encoding/json/v2 emits plain maps in random map iteration order — a plain `map[string]*Property` produces nondeterministic golden fixtures.
- `os.UserHomeDir()` is cached via `sync.OnceValue` (`cachedHomeDir`) to eliminate redundant syscalls across multiple `~/` paths

#### Output & Styling

- **16 output formats** via go-output `v0.39.1` registries — `RenderTableData` (all 16) and `RenderAnyData` (JSON/YAML/TOML, plus JSON Lines when the selected go-output serialization module is v0.39.0 or newer) via thread-safe `formatRegistry[T]`. `OutputTable()` uses `AddRowChecked()` for fail-fast row validation. `--output` flag help is auto-generated from `output.RegisteredTableMarshalFormats()`.
- **`--output` help is sorted on purpose (2026-12-07)** — go-output's `formatRegistry.formats()` ranges over a map ("unspecified order"), so the raw help text and the flag `usage` the `describe` contract carries reshuffled per process. `initOutputFlag` (`cli_output.go`) applies `slices.Sort` before building the string; the taskctl describe golden is byte-stable only because of it. Never iterate `RegisteredFormats()`/`RegisteredTableMarshalFormats()` into user-visible or contract output without sorting.
- **go-output sub-modules** — `markdown/` and `tree/` are standalone sub-modules (like `d2/`, `table/`, etc.); `output.go` imports them explicitly so `FormatMarkdown`/`FormatTree` stay available. The main `go-output` module is at v0.39.1; its indirect sub-modules ride the same version. The `enum` and `envdetect` sub-modules were absorbed into go-output core.
- **fang styling** — styled output by default; `--no-color` persistent flag is registered by default and sets `NO_COLOR=1` for fang; `NO_COLOR` env var also respected automatically via fang's colorprofile. `cli.NoColor()` returns true if either is set.
- **Help rendering hook** — `WithHelpTransform[T](fn)` is the core extension point for transforming command help text. The `glamour` sub-module provides a ready-made markdown transformer (see [Sub-Modules](#sub-modules) below); it is NOT imported by core.

#### Dependency Injection

- **Zero panics** — every function returns errors; no `Must*` variants exist
- **`WithGracefulShutdown()`** enables DI service shutdown on SIGINT/SIGTERM (implies `WithSignalHandling`). Services implementing `do.ShutdownerWithError` shut down in reverse invocation order. `WithSignalHandling` only cancels context and does NOT trigger DI shutdown.
- **Override + CloneScope** — `Override[T](scope, provider)` / `OverrideValue[T](scope, value)` replace services for testing. `CloneScope(scope)` copies registrations without invoked state. Pattern: clone → override → invoke.
- **`NewScopeWithOpts(name, opts)`** — creates scope with `do.InjectorOpts` (custom logging, lifecycle hooks, health check timeouts). `WithDILogging[T](logf)` is the CLI convenience option.
- **`Package[T]`** takes a pre-existing `*Scope` as the first parameter (callers create it with `NewScope(name)` first) — separates scope construction from CLI construction.
- **Shutdown error chain** — `Shutdown()` wraps with `ErrServiceConstruction` once; `ShutdownAll` collects without additional wrapping.
- **v5 graceful-shutdown semantics (2026-11-08)** — the auto-shutdown fires ONLY when the execution context was cancelled (the SIGINT/SIGTERM path), not on normal completion. A normally completing `Execute` must NOT tear down the scope: repeated `ExecuteWithArgs` stays viable under v5 defaults, and explicit teardown is `CLI.Shutdown(ctx)`. (The v4 implementation deferred `scope.Shutdown` on every Execute — correct for one-shot processes only; under v5 defaults it would kill the scope between invocations, breaking taskctl-style multi-exec tests.) Async post-hoc work started during Execute (flightrecorder snapshots) must use `context.WithoutCancel(ctx)` — the NotifyContext wrapper cancels at Execute return.
- **`buildInjectorOpts`** merges `diLogf` and `auditLog` into a single `*do.InjectorOpts`; returns nil (default injector) when neither is configured.

#### Validation

- **Runtime tag enforcement** — `required`, `values`, and `validate` are enforced after parsing (root + command registries). Required is satisfied by an explicit flag **or** its env var; a config-file-supplied default does not satisfy it (command flags cannot come from config files anyway). Env-sourced and default-sourced values are validated too, so an invalid default fails on every run.
- **Defaults die at construction** — `NewFlagRegistry` validates every tag default against that tag's `values`/`validate` rules and rejects violations with `ErrInvalidFlagDefault` (wrapping the underlying sentinel, e.g. `ErrInvalidEnum`). A `validate` tag naming a validator that is not resolvable at construction (instance-scoped validators registered AFTER `NewFlagRegistry`) is skipped at construction and still enforced at run time — the register-after-construction pattern keeps working.
- **Bounds resolve in the flag type's domain** — `min`/`max` are rewritten per field type before validation: string kinds (incl. `Enum`/`LogLevel`/`LogFormat`) → `minlen`/`maxlen`; duration types (`v5.Duration`, `time.Duration`) → `dmin`/`dmax` duration bounds (`min=10s` means ten seconds, and bare nanosecond text from `time.Duration` stays comparable); textual parsed types (URL/Email/HostPort/FilePath) → length bounds; numeric kinds and `Port` stay numeric. One resolver (`validateExprForType` in `flag_bounds.go`) feeds run-time validation, `ValidateConfig`, and construction-time default validation.
- **Meta-command exemption** — `describe`, `version`, `doctor`, `completion`, and `help` skip required-flag enforcement (`skipsFlagValidation`), so `app describe` works before the caller knows any business flags.
- **Strict** — `WithStrictValidation()` requires `WithShort` on all commands; enforced at `AddCommand` time
- **Draconian** — `WithDraconianValidation()` is strict + requires `WithExample` on leaf commands; parent commands are exempt
- **Config validation** — `WithConfigValidation[T](fn)` runs after root flag parsing but before any command handler; blocks execution on error
- **Args** — `WithExactArgs`/`WithMinimumArgs`/`WithMaximumArgs`/`WithRangeArgs` use cobra's built-in validators (run during execution, not registration); invalid args (negative n, min > max) return errors from `NewCommand`/`NewParentCommand`. Leaf commands otherwise silently accept unexpected positionals: `WithStrictPositionalArgs()` rejects undeclared ones (inert when an explicit validator is already set) and `WithArgsPassthrough()` re-accepts them explicitly (`command_options.go`); the matrix is pinned by `cli_args_strict_test.go`
- **Error aggregation** — `ValidateConfig` uses `errors.Join(append([]error{ErrConfigValidation}, errs...)...)` so individual errors are reachable via `errors.Is`
- **Sentinel wrapping** — all errors use `fmt.Errorf("%w: ...", sentinel)` for `errors.Is()` chainability
- **`ErrLogLevel`/`ErrLogFormat` chain** — `ErrLogLevel → EnumError → ErrInvalidEnum`
- **`errors.AsType` (Go 1.26)** — use `errors.AsType[*T]` instead of `errors.As(err, &v)` (consistent with `cli.go`/`output.go`)
- **Deduplicated validators** — `validateEmail`/`validateURL` delegate to `ParseEmail()`/`ParseURL()`

#### Error Handling & Exit Codes

- **One canonical sentinel fact table** — `sentinelFacts()` in `errors_facts.go` is the single source for a sentinel's Go name, envelope class, machine error code, and hint. Error classification (`classifyError`), `ErrorHint`, `ErrorCode`, and the generated `docs/ERROR_REFERENCE.md` table (`GenerateErrorReference`, splice-guarded between `BEGIN/END GENERATED:SENTINEL-TABLE` markers; drift test regenerates with `-update-golden`) all read it. Adding a sentinel = add ONE row + the sentinel itself; coverage tests fail on a missing name/class/code/hint.
- **Machine error codes** — `ErrorCode(err)` returns a stable lowercase snake_case code per sentinel (`required_flag`, …), empty for unknown errors; the JSON error envelope carries it additively as `error_code` next to the int `code` (exit code). Codes survive identifier renames — never "rename" a code, that breaks consumers.
- **Exit seam** — `ExecuteToExit(ctx, exit)` / `ExecuteWithArgsToExit(ctx, args, exit)` are the testable exit path: the hook fires at most once, only when Execute fails, with `cli.exitCode(err)`; `ExecuteAndExit` is a one-line delegate passing `os.Exit`. Never assert exit codes by re-executing a test binary when the seam will do (the old `cli_exec_test.go` subprocess helper was retired onto it 2026-12-07). `core/testutil` ships the harness (moved from pkg/testutil in ADR-002 — a testutil living in the root module leaks root's heavy graph into every core consumer, because `go mod tidy` records the TEST deps of required modules) and imports NO cmdguard package: `AssertExitMatrix`/`AssertExitMatrixGolden` take the runner and the mapper (pass `v5.ExitCode`), `RunBinary`/`AssertFailureModesExitNonZero` cover the process layer, and a self-test feeds a wrong `want` so the harness provably fails.
- **Exit codes are clamped to 1..255** — `os.Exit` keeps only the low 8 bits of the status, so a foreign `ExitCoder` returning 256 makes a FAILED CLI exit 0 (CI reads success): `bash -c 'exit 256'; echo $?` prints 0, 300 prints 44, -1 prints 255. `NewExitError` validates 0..255 but foreign types never call it, so `extractExitCode`/`ExitCodePolicy.ExitCode` accept only 1..255 and fall back to 1 (0 means "no override"). Pinned by `TestExtractExitCodeForeignRange` and the process-level `foreign256` fixture row.
- **Exit-code policy is opt-in; the default stays 1** — `ExitCodePolicy{ByClass, OnCancel, OnTimeout}` with `WithExitCodePolicy`; the zero value reproduces pre-policy behaviour, so adding codes cannot break a script switching on `$?`. `docs/EXIT_CODES.md` is the contract, `TestExitCodePrecedenceLattice` pins the ladder, and `TestSentinelExitCodeSweep` proves every fact-table sentinel maps to a usable non-zero code with an agreeing JSON envelope.
- **Signal identity is remembered, not discarded** — `cli.watchSignals` (`errors_exit_policy.go`) replaces `signal.NotifyContext` with `signal.Notify` plus a mutex-guarded `execSignal` reset per Execute, because policy needs to tell SIGINT (130) from SIGTERM (143). A cmdguard `130` is a CONTROLLED exit: the handler cancels the context, DI graceful shutdown runs, then `os.Exit(130)`. A shell reports a real signal death as 128+n too, so only a process test asserting `ExitCode()==130 && Signaled()==false` (plus the shutdown marker) proves it — `TestSignalExitCodes` does exactly that; there is no in-process signal test.
- **Join order decides the code** — `errors.Join` resolution is first-match depth-first, so `Join(ExitError(7), plain)` exits 7 and `Join(plain, ExitError(7))` also finds 7 at the next depth; a consumer join that puts a usable `ExitCoder` behind another `ExitCoder` gets the FIRST one. `WithCleanup` keeps the original runErr first, so cleanup errors can never steal the code.
- `ExecuteAndExit` checks for `ExitCoder`; `NewExitError(code, err)` returns `(*ExitError, error)` and validates the 0–255 range
- **Typed sentinel declarations** — declare typed error sentinels with the explicit `error` interface type (`var errX error = dashError("...")`, not `var errX = dashError("...")`); erraudit (error severity) flags concrete-typed sentinels as legacy_is because `errors.Is` call sites then hit the legacy guard. Use `errors.AsType[*T]` instead of `errors.As` (Go 1.26).
- **Dead sentinels are tripwired** — `TestNoDeadSentinels` (`errors_dead_sentinel_test.go`) fails when a package-level `Err*`/`err*` var initialized by a call (or typed `error`) is never referenced outside its declaration and `errors_facts.go`. The v5 scaffold had mechanically re-added 5 editor/nil sentinels v3 already cut as dead weight (removed 2026-11-22: `ErrEditorTempFile`/`Write`/`Run`/`Read`, `ErrNilValue`; fact table now 57, `editor` class dropped from `referenceClassOrder`). The detection logic lives in `core/testutil.FindDeadSentinels` (fixture-regression-tested there — never probe real source, the 2026-11-22 §d1 lesson) and the same tripwire runs in `flightrecorder` and `lint`; unexported sentinels are strictly package-scoped, while an exported `Err*` is kept alive by any qualified `pkg.ErrX` reference in the tree (exported sentinels are consumer-facing API — before deleting one, still check real consumers with `rg`). Adding a sentinel = declare AND wire it; a facts row alone keeps neither the API nor the tripwire green. The consumer SKILL.md's stated sentinel count is machine-guarded too (`TestSkillSentinelCountMatchesReference` compares every count in SKILL.md against the live generated reference).
- **`erraudit tree ./... --max` is an audit surface, not a gate** — no erraudit step exists in CI/BuildFlow. Under `--max`, every `errors.New` sentinel earns a `stdlib_constructor` style badge ("[1 violations]" per node) from the opt-in go-error-family enforcement: this is EXPECTED here — the facts table/codes/hints ARE cmdguard's error family, and go-error-family adoption stays ROADMAP-parked (D15-adjacent decision, 2026-11-22) — do NOT "fix" it by migrating sentinels. Why badges show in `tree` but not `lint`: the `tree` runner executes the enforcement analyzers that `--max` enables, while the `lint` runner drops them — `erraudit lint ./... --max` reports 0 stdlib_constructor findings by design (verified 2026-11-22), so a zero-findings lint run is NOT evidence the badges are gone. Also: `[N violations]` badges count declaration-line violations only, and `unreferenced` means "no inline wrap site references it" — plain `return ErrX` and errors.Is checks are invisible to that count, so verify with `rg` before deleting anything on an `unreferenced` badge.
- **Error/exit contract** — cmdguard owns error display: the error is printed exactly once (fang when enabled, cobra when disabled). `SilenceUsage` is **true by default** (kills the #1 cobra footgun: usage-on-error); use `WithoutSilenceUsage()` to re-enable usage-on-error. The error returned by `Execute` is for exit-code mapping only — consumers must NOT re-print it (that double-prints). `ExecuteAndExit` is the blessed entry point; `ExitCode(err) int` (public) supports the post-execution-work case (flush/audit/teardown before exit). `ExitCode(nil)==0`.
- **Cobra escape hatch** — `ConfigFromContext[T](ctx)` retrieves resolved config from any cobra command context (stored by PersistentPreRunE). `WithPostFlagParse[T](fns...)` registers hooks that run after flag parsing + config validation but before command handlers (replaces manual PersistentPreRunE wrapping). `RegisterLocalCommandFlags(cmd)` registers the root's `local:"true"` flags on a subcommand.
- **`WithCleanup[T]`** — registers hooks that fire after EVERY command's `RunE`, including when `RunE` errors (Cobra's `PostRunE`/`PersistentPostRunE` do NOT fire on `RunE` error). Implemented as a tree-walk at `Execute` time (`applyCleanupHooks` in `cli.go`) that wraps each command's `RunE` — so it covers BOTH cmdguard-managed `Command[T,F]` and raw cobra subcommands (escape hatch). Hook signature `func(cmd, cfg, runErr) error`; the original `runErr` is never swallowed (cleanup errors joined via `errors.Join`). Idempotent (`cleanupWired` guard) so calling `Execute` twice doesn't double-wrap. No-op when no hooks registered.
- **Scoped flags** — `local:"true"` tag: registered on owning command only, NOT inherited by subcommands. `hidden:"true"` tag: excluded from `--help` but fully functional. Both parsed via `parseBoolTags`.
- `NewScopeFromInjector` returns `(*Scope, error)` — nil injector returns error
- **Generated-doc guards vs formatters** — a drift guard comparing generated output byte-for-byte fights any formatter that aligns tables: dprint's re-alignment turned the ERROR_REFERENCE guard red with zero fact changes (fixed `0ce8112` by normalizing table spacing before comparing). Any NEW generated-artifact guard must agree with the formatter by contract — normalize shape, then compare facts
- `SuggestFlag` returns `(string, bool)`

#### Middleware

- **Core middleware chain** — `Middleware[T]` (middleware.go), wired via `WithMiddleware[T](mw...)`. `ContextMiddleware[T]` is the context-aware variant (`next func(context.Context) error`), wired via `WithContextMiddleware[T](mw...)`; it runs OUTSIDE plain middleware so derived contexts (timeouts/cancellation) reach all inner middleware and handlers — `TimeoutMiddleware[T](d)` is the reference implementation (`ErrCommandTimeout` + `context.DeadlineExceeded`). v5 keeps both signatures (unification rejected for v5.0.0 — it stays a v6 candidate). The `spinner`, `telemetry`, and `flightrecorder` middleware implementations live in their sub-modules (see below).

#### Sub-Modules (glamour / prompts / spinner / telemetry / flightrecorder / lint)

- **Import path** — each is `github.com/larsartmann/cmdguard/<name>`; import only what you need. Core has zero deps on these.
- **Directory layout is load-bearing** — each sub-module lives at the **repo root** (`<name>/`), NOT under `pkg/cmdguard/`. Go resolves a module path by finding `go.mod` at the matching directory in the repo: `github.com/larsartmann/cmdguard/telemetry` requires `telemetry/go.mod` at the repo root. The root `go.mod` `replace` directives only work locally (in the workspace); they are **ignored by downstream consumers**. Moving a sub-module under `pkg/` breaks external `go get` silently (builds still pass via workspace `replace`).
- **glamour** — provides a markdown help transformer for the `WithHelpTransform[T]()` hook; uses `RenderWithEnvironmentConfig` (checks `GLAMOUR_STYLE` env var, defaults to `"dark"`). The string `"auto"` is NOT a valid glamour theme — pass `""` for env-based detection. Transforms mutate the live cobra `Long`/`Example` fields in place (styling even plain prose), so core snapshots the pristine text into the `cmdguard.io/pristine-help` annotation before any transform runs (`stashPristineHelpText` in pristine_help.go, called from `applyHelpTransforms`); `describe` and `GenerateDocs` serve that snapshot — the machine contract NEVER carries ANSI escapes, while terminal help stays styled. On every `Execute`, `applyHelpTransforms` first restores the live `Long`/`Example` from that snapshot and then re-applies the transforms (`restorePristineHelpText`, since v5.2.0), so styling never stacks on a repeated `Execute` and a transform registered between two runs applies exactly once; cobra's own `help`/`completion` commands are created inside `ExecuteC`, after the pass, so they are styled from the second run on.
- **spinner** — `Middleware[T](title)` and `MiddlewareWithConfig[T](cfg)` auto-skip when `os.Stderr` is not a terminal; override with `Config{Writer: ...}`.
- **telemetry** — `Middleware[T](tracer)` (or `WithTelemetry[T](tracer)`) starts a span per command but cannot propagate the span context to the handler (plain `Middleware[T]` signature); use `WithContextMiddleware[T]` + a custom `ContextMiddleware[T]` when propagation matters; migrating telemetry to it is future work.
- **prompts** — provides the `huh/v2` implementation of the core `PromptRunner` interface; wire via `SetPromptRunner()`.
- **flightrecorder** — wraps Go 1.25+ `runtime/trace.FlightRecorder`. Continuously buffers execution traces in memory; auto-captures `.trace` snapshots when commands are slow (`CaptureOnSlow`+`SlowThreshold`) or error (`CaptureOnError`). Public API: `WithFlightRecorder[T](cfg)` (CLIOption with internal recorder), `WithFlightRecorderRecorder[T](rec *Recorder)` (bring-your-own recorder for advanced setups), `Recorder.CaptureToWriter(ctx, w, commandName, reason)` (write snapshot to any `io.Writer`), `Recorder.Capture(ctx, commandName, reason)` (write snapshot to file). Analyze snapshots with `go tool trace snapshot.trace`. Zero external dependencies. Process-wide singleton: at most one flight recorder active at a time (runtime/trace limitation). Recorder uses a `sync.WaitGroup` so `Stop()` waits for in-flight `WriteTo`/`Capture` operations before calling `fr.Stop()`. Tests use `//nolint:paralleltest` (path-excluded in `.golangci.yml`) since the singleton constraint prevents parallel test execution.
- **lint** — the cmdguard usage linter (`github.com/larsartmann/cmdguard/lint`), built on go-finding + go-linter-sdk; `lint/provider/` registers the BuildFlow toolsdk spec (`cmdguard-lint`, `ModuleFanOut: true`, options `enable`/`disable` = comma-separated rule IDs via `lint.FilterByIDs`); `lint/cmd/cmdguard-lint/` is a dogfood CLI (built with cmdguard v5 itself). Published tags: `lint/v0.1.0` (2026-10-04), `v0.2.0`, `v0.2.1`, `v0.3.0` (CurrentMajor=v5 baseline, shipping fleet-wide via the BuildFlow bump); wired into the BuildFlow repo via the blank import in its `tools/providers/sdk_imports.go` (fleet provider count 118). `CurrentMajor` (walk.go) is `"v5"`, so CG002 flags v1–v4 imports as stale; a `v0.3.0` release + BuildFlow bump ships that v5 baseline fleet-wide (BuildFlow still consumes the pre-v5 pin). 11 rules (CG001 execute bypass, CG002 stale major, CG003 constructor panic, CG004 runtime SetVersion, CG005 duplicate version options, CG006 execute-error reprint, CG007 missing short description, CG008 missing CLI version, CG010 hardcoded os.Exit, CG011 output battery not adopted, CG012 hand-rolled command output; CG009 is reserved by the CT1 idea in TODO_LIST.md), all syntactic (go/parser AST walk, no type info, no build needed). CG007/CG008 are the v5 end-goal baseline: `_test.go` files and calls with spread option lists (`opts...`) are skipped to keep false positives down. CG011/CG012 (issue #40) share a handler-reachability closure (crossfile.go): write signals (fmt Print*, encoding/json + encoding/json/v2 MarshalWrite/NewEncoder, yaml/xml/gob/tabwriter encoders, raw `Write`/`io.Copy` relays) count only when reachable from a `NewCommand`/`NewParentCommand` handler FUNC LITERAL through same-package bare-ident calls — named handlers, Builder-API (`v5.Add`) handlers, methods, struct-field writers and dot imports stay untraced, which is what holds the 0-FP corpus budget (erraudit and cmdguard-lint's own CLI use named handlers; taskctl registers through `v5.Add` and its three `NewCommand` literal handlers render through `OutputTable`); `os.Stderr`/`io.Discard` targets are exempt, a function rendering through the battery (`OutputResult`/`OutputTable`/go-output render calls) contributes none of its sites, and CG011 accepts either option spelling (`WithOutputFormat`/`WithOutputFormatName`). Cross-file name tracing (`crossfile.go`): package-level CLI vars/Execute errors/constructor errors union per directory group (test ⊥ prod, locals never leak) — CG003/CG004/CG006 consult it. Baseline/ratchet (`baseline.go` + CLI `--write-baseline`/`--baseline`, default `.cmdguard-lint-baseline.json`): fails only on findings beyond the baseline, per rule+file with line-drift tolerance. **Invocation gotcha:** the directory is the `--dir` FLAG of the `lint` subcommand (`cmdguard-lint lint --dir <repo>`), not a positional argument. Until 2026-12-30 `cmdguard-lint .` / `cmdguard-lint <path>` analyzed nothing and exited clean (the mistake cost two wasted fleet passes before it was written here); since then `lint` and `rules` carry `WithStrictPositionalArgs()`, so a positional fails with `unknown command "." for "cmdguard-lint lint"` (pinned by `TestPositionalDirectoryIsRejectedInsteadOfIgnored`; a published binary before lint v0.5.0 keeps the silent no-op). README rule table is generated (`rules --markdown`) and drift-guarded by `rules_table_test.go`. Rule table single source of truth in `rules.go` (`allRuleDefs()`); checks take `meta linter.RuleMeta` — do NOT reintroduce package-level rule vars (Go initialization cycles). Suppressions: `//cmdguard-lint:ignore <ID> <reason>` on the finding line or the line above; reason required. `analyze()` memoizes per-directory for the process lifetime — long-lived consumers call `ClearCache()`. `CurrentMajor` (walk.go) must be bumped when a new cmdguard major ships so CG002 tracks. Validated: timesheets corpus 18/18 findings at hand-audited locations, 0 FP on cmdguard/erraudit/go-structure-linter/branching-flow (cross-file pass re-verified 2026-10-09).
- **Lint** — all 7 sub-modules pass `golangci-lint run ./...` with 0 issues (same root `.golangci.yml`). Config-level exclusions for sub-modules: `cobra.Command` in exhaustruct exclude (type-level, 30+ fields), `defaultFrames` nolint:gochecknoglobals in spinner, `go.opentelemetry.io/otel/trace/noop` in depguard Test allow-list, `flightrecorder/.*_test\.go$` paralleltest exclusion (process-wide singleton).

- `WithAuditLog(plugin)` wires `samber-do-auditlog` hooks into the injector via `buildInjectorOpts()`. `cli.AuditLog()` returns the plugin; `cli.AuditLogReport()` returns a snapshot. `AuditLogServiceByName`/`AuditLogFailedServices` query the report.
- `ExportAuditLog[T]` + `AuditLogExportConfig` write to file or `io.Writer` in **11 formats** (html, json, ndjson, csv, tsv, mermaid, dot, d2, plantuml, tree, htmltree). `ParseAuditLogFormat` validates input. No built-in `audit-log` subcommand — consumers implement their own export via flags/env.
- `samber-do-auditlog` is consumed from the Go module proxy (`v0.11.0`). The sibling repo at `../samber-do-auditlog` is for local dev only — a `replace` directive works for local builds but is **ignored by downstream consumers**. Command-level audit events ship since v0.11.0 (`Plugin.RecordCommand`/`EventTypeCommand`); cmdguard's `AuditMiddleware[T]` + `WithAuditMiddleware[T]` wire them (auditlog.go).

#### Fang Integration (ADR-001)

- `WithCLIVersion` auto-pipes to `fang.WithVersion`; `WithCLICommit` auto-pipes to `fang.WithCommit`. Do NOT combine `WithFangOptions(fang.WithVersion(...))` with `WithCLIVersion` (duplicate opts).
- `fang.WithNotifySignal` is intentionally skipped — cmdguard's `WithSignalHandling`/`WithGracefulShutdown` provides DI-aware signal handling that fang cannot. See `docs/adr/001-fang-integration-strategy.md`.

#### Describe & Registration

- **`describe` is added at `Execute` time**, not `NewCLI`: commands are registered after construction, so the contract must be built when the tree is complete. `Describe()` / `GenerateDocs()` called before `Execute` therefore omit the auto-registered command (they still describe every consumer command). It is idempotent across repeated `Execute` calls.
- **A consumer command named `describe` wins** — auto-registration is skipped when the name is already registered, so the default is non-breaking. `WithoutDescribeCommand()` disables it entirely; `Describe()` keeps working.
- **`AddCommands` is atomic**: all commands are validated and converted before any is attached, so a failed batch leaves the CLI unchanged. `AddCommand` shares the same prepare/attach path and no longer reserves a name before conversion succeeds.
- **Env in the description is the effective name** (`WithEnvPrefix` already applied), matching what the process actually reads.

#### Custom Types & Commands

- **Prompt tag** — `prompt:"Question?"` + `WithPromptOnMissing` enables interactive prompting for missing flags via the `PromptRunner` interface. The `huh/v2` implementation (bool → confirm, enum → select, else → input) lives in the `prompts` sub-module; without it, prompting returns an error.
- **envPrefix** — `WithEnvPrefix` sets the prefix on root AND command-level flags
- **GoDuration handler** — `RegisterGoDurationHandler()` validates the default at registration time (error for non-empty invalid defaults; empty defaults allowed as zero value)
- **DoctorCommand** — calls `HealthCheckResultsWithContext(ctx)` returning `map[string]error`; DI services with `do.HealthcheckerWithContext` are included automatically; custom checks via `WithDoctorCheck` run after DI checks

---

## Links

- [Cobra Documentation](https://github.com/spf13/cobra)
- [samber/do/v2 Documentation](https://github.com/samber/do)
- [fang Documentation](https://github.com/charmbracelet/fang)
- [CLI Design Principles](./docs/CLI_DESIGN_PRINCIPLES.md)
- [Deprecation Policy](./docs/DEPRECATION_POLICY.md)
- [Feature Status](./FEATURES.md)
- [TODO List](./TODO_LIST.md)
