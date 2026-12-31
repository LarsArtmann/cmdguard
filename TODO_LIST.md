# TODO List

> Short- and mid-term improvement tasks — actionable, bounded, with status.
> Derived from FEATURES.md partially-functional items, status report harvests,
> and code analysis. Updated as work completes. Done rows are struck with
> evidence; the full history lives in CHANGELOG.md.

---

## Delivery Follow-ups (harvested 2026-11-08 12:25 + 2026-11-11 09:14 reports)

Top items from the Pareto v2 execution's next-50 list plus the v4-retirement
session. The full 50-item lists live in
`docs/status/2026-11-08_12-25_self-critique-status-v2-execution.md` §f and
`docs/status/2026-11-11_09-14_v4-retirement-and-v5-master-merge-status.md` §9.

<!-- check-rows:ledger -->

| #  | Task                                                                                                                         | Evidence / notes                                                                                                            | Status  |
| -- | ---------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------- | ------- |
| F8 | Wire `WithOutputFormat(output.FormatJSON)` into `examples/taskctl` so the flagship demonstrates the JSON error envelope live | from the 2026-11-20_20-15 report f 10; the flagship renders tables only (`examples/taskctl/main.go:117`, `commands.go:161`) | 🔴 TODO |

---

## Website Follow-ups (harvested 2026-11-11 01:33 launch report)

The v5 docs site launched; these are its own report's open improvements.
Source: `docs/status/2026-11-11_01-33_website-v5-docs-launch-status.md` §f.

<!-- check-rows:ledger -->

| #   | Task                                                                                                                | Evidence / notes                                                                                                 | Priority | Status  |
| --- | ------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------- | -------- | ------- |
| W2  | Fragment-level type-check harness for docs snippets                                                                 | complete Go programs already compile via `scripts/check-docs-api.py`; partial fragments are still not compiled   | Medium   | 🔴 TODO |
| W5  | Settle the `hreflang`/locale question: add it only if a second language is planned, otherwise document English-only | owner call pending (launch report item 37, battery report W5)                                                    | Low      | 🔴 TODO |
| W6  | Add a markdown/MDX linter over `src/**/*.mdx`                                                                       | frontmatter required, heading order, code-fence languages; no remark/markdownlint setup yet                      | Low      | 🔴 TODO |
| W8  | Produce the HyperFrames launch video and embed it above the fold                                                    | owner call pending (launch report §g.3); no video asset in `public/`                                             | Low      | 🔴 TODO |
| W9  | Add OG images per route (title + one-line summary)                                                                  | only `public/og/home.png` exists and the landing layout hardcodes it                                             | Low      | 🔴 TODO |
| W10 | Add copy-to-clipboard verification for every code block                                                             | the hero `copy-code.js` and `showCopyToClipboardButton` are exercised by nothing                                 | Low      | 🔴 TODO |
| W11 | Schedule external-link checking (not per PR) with lychee                                                            | `lychee.toml` exists; no workflow carries a `schedule:` trigger; needs a token to stay under GitHub's rate limit | Low      | 🔴 TODO |
| W12 | Add a Lighthouse budget for LCP/CLS on `/`                                                                          | `lighthouserc.json` with `assert` budgets plus a Lighthouse CI step after the build in the hosting workflow      | Low      | 🔴 TODO |
| W13 | Assert that every internal link target has a title and description                                                  | only link existence is validated                                                                                 | Low      | 🔴 TODO |

---

## Fleet v5 Migration Follow-ups (harvested 2026-11-11 08:24 report)

Consumer-repo fixes discovered during the 25-repo v5 migration. Rows whose fix
lands outside this repo carry a `repo:` tag — tick them merge-by-reference from
that repo's history, not from greps here.
Source: `docs/status/2026-11-11_08-24_cmdguard-v5-fleet-consumer-migration-status.md` §f.

<!-- check-rows:ledger -->

| # | Task | Evidence / notes | Status |
| - | ---- | ---------------- | ------ |

---

## Release & CI Hardening (harvested 2026-11-11 09:14 report)

From the v4-retirement session's §7/§9. Source:
`docs/status/2026-11-11_09-14_v4-retirement-and-v5-master-merge-status.md`.

<!-- check-rows:ledger -->

| #   | Task                                                                                                                                                                                | Evidence / notes                                                                                                                                   | Priority | Status  |
| --- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------- | -------- | ------- |
| CI5 | Run `samber-linter` in CI: add it as a flake input and a `nix flake check` entry so the health-coverage ratchet (1 of 3 core services, baseline 33%) does not depend on a host PATH | `nix run .#check-all` runs the ratchet only where the tool is on PATH (`flake.nix`, samber-linter step, moved to `core` 2026-12-31); CI has no leg | Low      | 🔴 TODO |

---

## Core Module Split Release Prep (2026-12-16, ADR-002 / issue #25)

Follow-ups from the core/root module split. The split itself is done and
green (builds, tests, race, lint in both modules; slim consumer graph = 9
net-new modules; describe goldens byte-identical).

<!-- check-rows:ledger -->

| #  | Task                                                            | Evidence / notes                                                                                                                                                                                     | Priority | Status  |
| -- | --------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------- | ------- |
| C1 | Tag `core v0.1.0` BEFORE the root's next publish                | root go.mod requires `cmdguard/core v0.1.0` with local `replace => ./core`; publishing root first leaves consumers with an unresolvable require (go-release replace rules, ADR-002 release ordering) | P0       | 🔴 TODO |
| C2 | Run the website guide sync over the split (two-profile section) | `scripts/check-guide-sync.sh` pins API symbols; the guides still describe the pre-split single-module surface                                                                                        | P1       | 🔴 TODO |

---

## Config-Truth Follow-ups (2026-11-02)

From the config-truth execution (plan:
[docs/planning/2026-11-02_05-36_config-truth-pareto-execution-plan.md](docs/planning/2026-11-02_05-36_config-truth-pareto-execution-plan.md)).

<!-- check-rows:ledger -->

| #   | Task                                                    | Notes                                                                                                                                                                                                                                                                                                                         | Priority | Status  |
| --- | ------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------- | ------- |
| CT1 | cmdguard-lint CG009 idea: example configs stay truthful | A rule that parses a repo's committed example configs (e.g. `config.example.yaml`) and rejects keys the CLI's config vocabulary does not accept. Needs cross-file type info (or a mode that shells `describe`/`ConfigKeys` from a built binary), so it is an IDEA, not a task — scope it in the lint backlog before building. | Low      | 💡 IDEA |

---

## Harvested (2026-11-07 docs-health pass)

Items pulled forward from the 2026-06→2026-09 status reports during the
annotate/archive sweep. Everything else those reports contained was either
resolved (struck with evidence in the report itself) or routed to ROADMAP
"Harvested from 2026-0X status reports".

<!-- check-rows:ledger -->

| #    | Task                                                                                         | Notes                                                                                                   | Priority | Status  |
| ---- | -------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------- | -------- | ------- |
| SEC1 | Audit the fleet repos for long-lived cloud keys in CI and apply the WIF playbook where found | asked in the 2026-11-22_14-53 report (§g item 3); `scripts/fleet-sweep.sh` is a vet and lint sweep only | Low      | 🔴 TODO |

---

## Lint Sub-Module (`lint/`)

Harvested from `docs/status/2026-10-04_07-11_cmdguard-lint-sub-module-build.md` §f
(full 50-item backlog lives there; these are the near-term actionable ones).

<!-- check-rows:ledger -->

| #   | Task                                                                                                                    | Notes                                                                                                                                                                                                                                                                                                                                                                                                                | Priority | Status  |
| --- | ----------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------- | ------- |
| CI1 | Attach an SBOM and license artifact to every GitHub tag                                                                 | the v5.1.0 tag carries zero assets; add the step to the tag-triggered workflow                                                                                                                                                                                                                                                                                                                                       | Low      | 🔴 TODO |
| CI2 | Run `scripts/fleet-sweep.sh` as a scheduled CI job                                                                      | evidence collection only happens on demand; no workflow carries a `schedule:` trigger                                                                                                                                                                                                                                                                                                                                | Low      | 🔴 TODO |
| CI3 | Add required status checks to the `master-protection` ruleset with the reusable-workflow check names                    | the ruleset carries only deletion and non-fast-forward rules (`gh api .../rulesets/27045498`, 2026-12-08); the reusable workflow renames them, so take the names from a real run                                                                                                                                                                                                                                     | Low      | 🔴 TODO |
| CI4 | Draft `DEPRECATION_POLICY.md`                                                                                           | its D8 scope question is answered in the ROADMAP Open Questions; the A52 draft was never written                                                                                                                                                                                                                                                                                                                     | Low      | 🔴 TODO |
| L6  | golangci-lint module-plugin distribution layer                                                                          | Scoped 2026-10-09: requires an `analysis.Analyzer` bridge (golangci/plugin-module-register, per go-humanize-linter pattern: `lint/plugin/` package + `.custom-gcl.yml` + `.golangci.custom.yml`). One pass = one package's files, so cross-file tracing carries over; checks need a pass.Files→project adapter. NOT a thin wiring task — do not half-ship. Also needs the custom-gcl build verified against corpora. | Low      | 🔴 TODO |
| L7  | Trace Builder-API handlers (`v5.Add`/`AddParent`) for CG011/CG012 after a battery-exemption audit of `examples/taskctl` | `lint/README.md` "Known limitations": named handlers, Builder-API handlers, methods, struct-field writers and dot imports stay untraced; taskctl registers through the Builder, so CG011/CG012 never see the flagship                                                                                                                                                                                                | Medium   | 🔴 TODO |

---

## Security

<!-- check-rows:ledger -->

| # | Task | Notes | Priority | Status |
| - | ---- | ----- | -------- | ------ |

---

## Blocked on Upstream

Currently nothing. (The 2026-10 audit-middleware block resolved when
samber-do-auditlog v0.11.0+ shipped `Plugin.RecordCommand`; `AuditMiddleware[T]`
has been in core since — see FEATURES.md Audit Log table.)

### FM addenda (2026-11-11 audit-all pass)

<!-- check-rows:ledger -->

| # | Task | Evidence / notes | Status |
| - | ---- | ---------------- | ------ |

## Session follow-ups (2026-11-11 v5.1.0 execution pass)

| #    | Task                                                                                                                                                                                                                                                                      | Evidence / notes                                                                                                                                                                                  | Status  |
| ---- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------- |
| SU9  | pingen-spike: fix its docs-gates red (freshness FAIL and audit-all FAIL, 6 unharvested open items in its 2026-12-02_05-31 report) (repo: pingen-spike)                                                                                                                    | the staged v5.1.0 bump is committed and in sync (HEAD a32192c, tree clean, 2026-12-09); `docs-gates run .` there exits 1                                                                          | 🔴 TODO |
| SU49 | crm: `TestCatalogCoversEveryRegisteredCommand` is red on master: document `deal.dismiss_email`, `deal.link_email` and `deal.unlink_email` in the command catalog (repo: crm)                                                                                              | found 2026-12-10 while re-verifying SU13: `go test ./internal/app/ -count=1` fails at `catalog_coeffect_internal_test.go:97`; crm tree clean at `03849089`                                        | 🔴 TODO |
| SU50 | BuildFlow: bump the cmdguard-lint provider pin past `v0.3.0` once `lint/v0.5.0` is on the proxy (repo: BuildFlow)                                                                                                                                                         | BuildFlow `go.mod` still requires `github.com/larsartmann/cmdguard/lint v0.3.0`, so the v0.4.0 dot-import tracing never reached the fleet (2026-11-21_23-10 report f 1)                           | 🔴 TODO |
| SU51 | docs-gates: harden `safe-strike.sh`: purge before any gate leg (or refuse `--battery` with `--purge`), echo the NOTE cell in dry-run, refuse a row that carries a verdict, wire `safe-strike-test.sh` into CI, and add a removal-aware pre-flight mode (repo: docs-gates) | the 2026-12-10 run left five marked rows in the tree for minutes and the auto-commit daemon committed the mangled list; none of these guards exists in `scripts/safe-strike.sh` (grep 2026-12-10) | 🔴 TODO |
| SU52 | nsfw-classifier: name and fix the BuildFlow step that fails there (repo: nsfw-classifier)                                                                                                                                                                                 | carried from the 2026-11-21_23-10 report f 14; never chased                                                                                                                                       | 🔴 TODO |
| SU53 | Pristine-help: guard the live cobra help fields against double-styling on a second `Execute` (the contract snapshot is protected, the terminal view is not)                                                                                                               | `stashPristineHelpText` never re-stashes, so a second `Execute` runs the transforms again on styled fields (`pristine_help.go:19`); carried from the 2026-11-21_23-10 report f 10                 | 🔴 TODO |

## Sentinel & erraudit follow-ups (harvested 2026-11-22 17-40 report)

Near-term rows from the erraudit tree audit that removed 5 dead sentinels and
added the `TestNoDeadSentinels` tripwire. The long-tail brainstorm stays in the
report's §f (`docs/status/2026-11-22_17-40_erraudit-tree-audit-and-dead-sentinel-removal-status.md`).

| # | Task | Evidence / notes | Status |
| - | ---- | ---------------- | ------ |

## Exit-code contract ledger (2026-12-07)

| # | Task | Evidence | Status |
| - | ---- | -------- | ------ |

## Quality-gate findings ledger (2026-12-07)

Harvested from `docs/status/2026-12-07_22-39_manager-mode-buildflow-findings-and-backlog-execution-status.md`
(the owner-pasted full quality run: exit 69, 888 findings, the Python repair step failed).

<!-- check-rows:ledger -->

| #    | Task                                                                                                        | Evidence / notes                                                                                                           | Status  |
| ---- | ----------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------- | ------- |
| SA15 | After the next root tag: confirm pkg.go.dev renders the testutil godoc                                      | open since the dead-sentinel tripwire session                                                                              | 🔴 TODO |
| SA16 | Re-run `art-dupl --semantic` after the v5 rewrite and the core split and re-judge the accepted clone groups | the accepted sibling-pattern list in AGENTS.md dates from 2026-11-07, before the split moved the engine into `core/`       | 🔴 TODO |
| SA17 | Drop the inert `GOEXPERIMENT=jsonv2` setting from `flake.nix`, the workflows and the scripts                | `encoding/json/v2` is ungated on Go 1.27 (verified 2026-12-30: the toolchain rejects `GOEXPERIMENT=jsonv2=off` as unknown) | 🔴 TODO |

## Drain backlog (2026-12-08)

Items routed out of the historical report corpus while the `audit_max` pin comes down.

<!-- check-rows:ledger -->

| #   | Task                                                                                                                                                              | Evidence / notes                                                       | Priority | Status  |
| --- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------- | -------- | ------- |
| DC1 | `PERFORMANCE.md` freshness pass post-v5: re-run the benchmarks on a quiet machine                                                                                 | the file still reads v4.0.0 / 2026-08-06 and cites `pkg/cmdguard/v4/*` | Low      | 🔴 TODO |
| DC2 | Drain the `audit_max` pin: give every remaining unresolved report item an evidence-backed verdict in its report or a TODO row, then lower the pin to the residual | pinned at 124 on 2026-12-08 with 28 report files still undrained       | Low      | 🔴 TODO |

## Release v5.2.0 + lint v0.5.0 readiness and triage (harvested 2026-12-09 14-20 report)

From the release-preparation and non-gating-findings pass of 2026-12-09. Source:
`docs/status/2026-12-09_14-20_release-prep-direct-execution-and-zai-outage-status.md`.

<!-- check-rows:ledger -->

| #   | Task                                                                                                                                                                                                                                                           | Evidence / notes                                                                                                                                                                                                                                                                                    | Priority | Status  |
| --- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------- | ------- |
| R1  | Cut `## [5.2.0]` in the root `CHANGELOG.md` (rename the Unreleased heading, keep every purge line byte-identical) and tag `v5.2.0` from a pushed, CI-green commit                                                                                              | apidiff v5.1.0..HEAD: additions only (`ExecuteToExit`, `ExecuteWithArgsToExit`, `ExitCodePolicy`, `WithExitCodePolicy`, 17 testutil identifiers) plus the five dead-sentinel removals; no fleet consumer names the removed sentinels; `scripts/pre-tag-check.sh v5.2.0` refuses without the heading | High     | 🔴 TODO |
| R2  | Cut `[0.5.0]` in `lint/CHANGELOG.md` and tag `lint/v0.5.0` with the core `v5.2.0` require pin and a version-scoped replace                                                                                                                                     | delta since the last lint tag: new rule CG010 hardcoded os.Exit (warning), rule-table and name-tracing Known-limitations documentation, dogfood CLI exits through `v5.ExitCode`, JSON report on encoding/json/v2 (byte-identical output verified 2026-12-09), go-finding v1.16.0                    | High     | 🔴 TODO |
| R3  | Publish release notes as GitHub Releases: the missing `lint/v0.4.0` page, plus curated notes for `v5.2.0` and `lint/v0.5.0` (the tag workflow only generates commit-based notes)                                                                               | `gh release list` shows no lint/v0.4.0 release although the tag exists since 2026-11-21; commit subjects are `chore: auto-commit`, so generated notes are useless                                                                                                                                   | Low      | 🔴 TODO |
| R4  | Backfill sub-module changelogs: `glamour/CHANGELOG.md` and `prompts/CHANGELOG.md` are untouched templates, and flightrecorder, spinner, telemetry and schema have no changelog file                                                                            | only `lint/CHANGELOG.md` is current; the GitHub releases of 2026-11-08 carry the notes that never landed in files                                                                                                                                                                                   | Low      | 🔴 TODO |
| R5  | Settle the four dependabot PRs (#33 glamour 2.1.0, #26 spinner group, #37 root lipgloss + pflag, #36 website starlight): re-run cancelled checks, or close the two whose GOWORK=off build needs a workspace-aware go.sum sync                                  | #33 fails gowork-off with "updates to go.mod needed", #26 fails with missing go.sum hashes in sub-module builds, #37 smoke jobs were cancelled, #36 dogfood failed on the old cadence state                                                                                                         | Low      | 🔴 TODO |
| R6  | After the tag: run `scripts/fleet-bump.sh v5.2.0` and update the stale v5.1.0 wording in the fleet evidence script                                                                                                                                             | 25 consumers were pinned to v5.1.0 on 2026-12-07; the script's repo list predates the lint CG010 rule                                                                                                                                                                                               | High     | 🔴 TODO |
| R7  | Drain the remaining unharvested report items (107 after the 2026-12-09 archive) with one report file per agent prompt, then lower `audit_max` to the residual                                                                                                  | per-file item lists and paths are staged in `~/.cache/crush-cmdguard/drain/items/` (29 files at 02:10, one resolved since); four z.ai agents died on the 5-hour cap at 02:40                                                                                                                        | Low      | 🔴 TODO |
| R8  | Resolve the go-health companion finding (the dependency-policy tool flags the four samber/do import sites): accept the four exact finding ids in the baseline, or scope the companion rule upstream to service-class projects                                  | a CLI framework has nothing that polls HTTP probes and `doctor` is the health surface; precedent: the httputil companion is APP-class only (2026-11-27)                                                                                                                                             | Low      | 🔴 TODO |
| R9  | Delete the dead policy file `library-policy.yaml`: the tool compiles its policies into the binary and BuildFlow runs it as `library-policy . -q --output json` without any config                                                                              | the file claims to configure the scanner (header says so, Go 1.26.1) but nothing reads it; its two false-positive rationales are already recorded under Lint Strategy                                                                                                                               | Low      | 🔴 TODO |
| R10 | Record the reviewed branching-flow classes as deliberate non-fixes in the contributor guide (PHANTOM-COLLISION, PHANTOM-TRANSPOSE, BOOL_BLIND, large-struct, FLAG_PARAM, IFACE_COMPLETE, mixin, base-naming) and pick a branding pass for the PHANTOM family   | all 15 INDEX_OUT_OF_RANGE sites and the context nil-guard were reviewed on 2026-12-09 and cannot panic by construction (DP loops, strings.Split, static tables, guarded frames); one unchecked type assertion was hardened                                                                          | Low      | 🔴 TODO |
| R11 | File the two upstream tool issues: BuildFlow module-inventory flags go.work `use` paths outside the repo root, and the pytest step surfaced pytest's zero-tests banner as six findings                                                                         | the 13 module-inventory infos come from the local untracked go.work (absolute go-output paths); pytest-test is now skipped in `.buildflow.yml` with the rationale                                                                                                                                   | Low      | 🔴 TODO |
| R12 | Sync the consumer skill and the contributor guide with the v5.2.0 surface: `ExitCodePolicy`, `WithExitCodePolicy`, `ExecuteToExit`, the `pkg/testutil` exit assertions, and the version wording (status line still says v5.0.0, lint tag list stops at v0.3.0) | `TestSkillSentinelCountMatchesReference` guards only the sentinel count; `.agents/skills/cmdguard/SKILL.md` is a fan-out edit (run the fan-out guard afterwards)                                                                                                                                    | High     | 🔴 TODO |
| R14 | `website/src/content/docs/changelog.mdx`: carry the newer release notes after each cut (the site document stops at v5.0.0)                                                                                                                                     | v5.1.0 never landed there and the next core release is not on it either; the document is hand-kept, not generated from `CHANGELOG.md`                                                                                                                                                               | Low      | 🔴 TODO |
