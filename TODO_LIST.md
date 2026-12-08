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

| # | Task | Evidence / notes | Status |
| - | ---- | ---------------- | ------ |

---

## Website Follow-ups (harvested 2026-11-11 01:33 launch report)

The v5 docs site launched; these are its own report's open improvements.
Source: `docs/status/2026-11-11_01-33_website-v5-docs-launch-status.md` §f.

<!-- check-rows:ledger -->

| #   | Task                                                                                                                | Evidence / notes                                                                                                                                                                                             | Priority | Status  |
| --- | ------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | -------- | ------- |
| W2  | Fragment-level type-check harness for docs snippets                                                                 | complete Go programs already compile via `scripts/check-docs-api.py`; partial fragments are still not compiled                                                                                               | Medium   | 🔴 TODO |
| W5  | Settle the `hreflang`/locale question: add it only if a second language is planned, otherwise document English-only | owner call pending (launch report item 37, battery report W5)                                                                                                                                                | Low      | 🔴 TODO |
| W6  | Add a markdown/MDX linter over `src/**/*.mdx`                                                                       | frontmatter required, heading order, code-fence languages; no remark/markdownlint setup yet                                                                                                                  | Low      | 🔴 TODO |
| W7  | Serve `/.well-known/security.txt` (a real reporting address exists in `SECURITY.md`)                                | `firebase.json` ignores `**/.*`, so the dot-directory is not deployed; it needs an ignore exception for that one directory plus an `Expires` date under one year with a renewal tripwire in the smoke script | Low      | 🔴 TODO |
| W8  | Produce the HyperFrames launch video and embed it above the fold                                                    | owner call pending (launch report §g.3); no video asset in `public/`                                                                                                                                         | Low      | 🔴 TODO |
| W9  | Add OG images per route (title + one-line summary)                                                                  | only `public/og/home.png` exists and the landing layout hardcodes it                                                                                                                                         | Low      | 🔴 TODO |
| W10 | Add copy-to-clipboard verification for every code block                                                             | the hero `copy-code.js` and `showCopyToClipboardButton` are exercised by nothing                                                                                                                             | Low      | 🔴 TODO |
| W11 | Schedule external-link checking (not per PR) with lychee                                                            | `lychee.toml` exists; no workflow carries a `schedule:` trigger; needs a token to stay under GitHub's rate limit                                                                                             | Low      | 🔴 TODO |
| W12 | Add a Lighthouse budget for LCP/CLS on `/`                                                                          | `lighthouserc.json` with `assert` budgets plus a Lighthouse CI step after the build in the hosting workflow                                                                                                  | Low      | 🔴 TODO |
| W13 | Assert that every internal link target has a title and description                                                  | only link existence is validated                                                                                                                                                                             | Low      | 🔴 TODO |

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

| # | Task | Evidence / notes | Priority | Status |
| - | ---- | ---------------- | -------- | ------ |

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

| # | Task | Notes | Priority | Status |
| - | ---- | ----- | -------- | ------ |

---

## Lint Sub-Module (`lint/`)

Harvested from `docs/status/2026-10-04_07-11_cmdguard-lint-sub-module-build.md` §f
(full 50-item backlog lives there; these are the near-term actionable ones).

<!-- check-rows:ledger -->

| #   | Task                                                                                                 | Notes                                                                                                                                                                                                                                                                                                                                                                                                                | Priority | Status  |
| --- | ---------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------- | ------- |
| CI1 | Attach an SBOM and license artifact to every GitHub tag                                              | the v5.1.0 tag carries zero assets; add the step to the tag-triggered workflow                                                                                                                                                                                                                                                                                                                                       | Low      | 🔴 TODO |
| CI2 | Run `scripts/fleet-sweep.sh` as a scheduled CI job                                                   | evidence collection only happens on demand; no workflow carries a `schedule:` trigger                                                                                                                                                                                                                                                                                                                                | Low      | 🔴 TODO |
| CI3 | Add required status checks to the `master-protection` ruleset with the reusable-workflow check names | the ruleset carries only deletion and non-fast-forward rules (`gh api .../rulesets/27045498`, 2026-12-08); the reusable workflow renames them, so take the names from a real run                                                                                                                                                                                                                                     | Low      | 🔴 TODO |
| CI4 | Draft `DEPRECATION_POLICY.md`                                                                        | its D8 scope question is answered in the ROADMAP Open Questions; the A52 draft was never written                                                                                                                                                                                                                                                                                                                     | Low      | 🔴 TODO |
| L6  | golangci-lint module-plugin distribution layer                                                       | Scoped 2026-10-09: requires an `analysis.Analyzer` bridge (golangci/plugin-module-register, per go-humanize-linter pattern: `lint/plugin/` package + `.custom-gcl.yml` + `.golangci.custom.yml`). One pass = one package's files, so cross-file tracing carries over; checks need a pass.Files→project adapter. NOT a thin wiring task — do not half-ship. Also needs the custom-gcl build verified against corpora. | Low      | 🔴 TODO |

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

| #    | Task                                                                                                                                                          | Evidence / notes                                                                                                        | Status  |
| ---- | ------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------- | ------- |
| SU9  | pingen-spike: fix its docs-gates red, then commit the staged v5.1.0 bump                                                                                      | go.mod/go.sum staged; the repo's own hook refuses unrelated commits (no --no-verify)                                    | 🔴 TODO |
| SU11 | CV: pin render-goldens determinism (fixture order; stable ×3 runs)                                                                                            | flapping order suspected; A43 in the 15-10 plan                                                                         | 🔴 TODO |
| SU12 | nsfw-classifier: `TestContainerHealthCheckJoinsAllFailures` single-cause `oops.Join` fix                                                                      | single-cause join wraps as multi-cause; A44 in the 15-10 plan                                                           | 🔴 TODO |
| SU13 | crm: restore the missing `createDeal` test helper + re-verify contact-notes fold after WIP lands                                                              | httpapi tests affected; A46 in the 15-10 plan                                                                           | 🔴 TODO |
| SU20 | Commit the GitHub-Actions secret-quoting lesson to crush-config `references/lessons.md` (repo: crush-config)                                                  | `echo "${{ secrets.X }}"` eats multiline JSON quotes; env + `printf '%s'` is the fix; proven locally (20-43 report §d1) | 🔴 TODO |
| SU40 | templ-components: remediate or baseline the 55 pre-commit-blocking findings (file-size 50 + docs-gates 5) so the repo is committable (repo: templ-components) | its pairing landed via --no-verify; the gate blocks every commit there (2026-11-20_20-15 §f3)                           | 🔴 TODO |

## Sentinel & erraudit follow-ups (harvested 2026-11-22 17-40 report)

Near-term rows from the erraudit tree audit that removed 5 dead sentinels and
added the `TestNoDeadSentinels` tripwire. The long-tail brainstorm stays in the
report's §f (`docs/status/2026-11-22_17-40_erraudit-tree-audit-and-dead-sentinel-removal-status.md`).

| #   | Task                                                                                                     | Evidence / notes                                                                             | Status  |
| --- | -------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------- | ------- |
| SA8 | Owner decision recorded here once made: release vehicle for the 5 removed sentinels (v5.2.0 minor vs v6) | exported identifiers removed; compile-time break only for direct references (2026-11-22 §f1) | 🔴 TODO |

## Exit-code contract ledger (2026-12-07)

| # | Task | Evidence | Status |
| - | ---- | -------- | ------ |

## Quality-gate findings ledger (2026-12-07)

Harvested from `docs/status/2026-12-07_22-39_manager-mode-buildflow-findings-and-backlog-execution-status.md`
(the owner-pasted full quality run: exit 69, 888 findings, the Python repair step failed).

<!-- check-rows:ledger -->

| #    | Task                                                                   | Evidence / notes                              | Status  |
| ---- | ---------------------------------------------------------------------- | --------------------------------------------- | ------- |
| SA15 | After the next root tag: confirm pkg.go.dev renders the testutil godoc | open since the dead-sentinel tripwire session | 🔴 TODO |

## Drain backlog (2026-12-08)

Items routed out of the historical report corpus while the `audit_max` pin comes down.

<!-- check-rows:ledger -->

| #   | Task                                                                                                                                                              | Evidence / notes                                                       | Priority | Status  |
| --- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------- | -------- | ------- |
| DC1 | `PERFORMANCE.md` freshness pass post-v5: re-run the benchmarks on a quiet machine                                                                                 | the file still reads v4.0.0 / 2026-08-06 and cites `pkg/cmdguard/v4/*` | Low      | 🔴 TODO |
| DC2 | Drain the `audit_max` pin: give every remaining unresolved report item an evidence-backed verdict in its report or a TODO row, then lower the pin to the residual | pinned at 124 on 2026-12-08 with 28 report files still undrained       | Low      | 🔴 TODO |
