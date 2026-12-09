# Pareto Plan — Ship v5.2.0, fleet truth, backlog zero

**Created:** 2026-12-09 16:44 CET · Crush (`glm-5.4`) session.
**Updated:** 2026-12-09 18:49 CET, before first use: R4 added as M11, tier sums and task counts recomputed.
**Updated (2):** 2026-12-09 22:45 CET, after the first execution pass (M1 done, R13 and SA8 purged): errata 9 and 10 added; see `docs/status/2026-12-09_22-41_*` for what ran.
**Question answered:** "What should we really do next? Which 20% deliver 80% of the result, which 4% deliver 64%, which 1% deliver 51%, and what is the rest?"
**Backlog basis:** `TODO_LIST.md` (all sections, read 2026-12-09 16:30: 40 open rows in 9 live
sections, 6 sections carry empty tables), the newest report
`docs/status/2026-12-09_14-20_release-prep-direct-execution-and-zai-outage-status.md` (its 34 §f
items are all harvested into rows R1 to R14), the three plans before it
(`docs/planning/2026-12-07_00-27_*.md`, `2026-11-20_20-37_*.md`, `2026-11-11_15-10_*.md`), the
GitHub state (`gh pr list`, `gh issue list`, the `master-protection` ruleset), and source checks
named in §0. Describes `git rev-parse --short HEAD` = `89f65a6`.

> This plan is a **snapshot**. `TODO_LIST.md` stays the living source. It edits no living doc:
> the row strikes it names (R13, SA8, SU13, SU20, ...) are tasks of the plan, each through the
> repo's strike + purge + battery ritual. Tables carry no status column so they stay out of the
> docs-gates counters.

---

## 0. Step-0 verification (what I read, and what it corrected)

Every claim below was checked in this session; none is inherited from prose.

| Fact                                                                                                                                                                                                    | Evidence (command, 2026-12-09)                                                                                     |
| ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------ |
| The quality gate is green on today's tree: exit 0, 211/245 steps, 589 findings (28 info), 2m47s                                                                                                         | `buildflow --fix --build-mode=full --budget 15m --log-level warn --max-time 15m`, 16:32                            |
| Remaining findings after today's fixes: erraudit 489 (all three rule accepts), branching-flow 87, library-policy 26, module-inventory 13, bandit 1 (info), go-auto-upgrade 1, vulture 0, pytest skipped | same run, findings block                                                                                           |
| Report backlog: 97 unharvested items in 28 files; `audit_max` = 97; docs battery 10/10 PASS under both binaries                                                                                         | `docs-gates run .` (system binary and the `v0.6.0` pin), 15:4x                                                     |
| Exported-API delta v5.1.0..HEAD: 4 core + 17 testutil additions; 5 dead sentinels removed; nothing else                                                                                                 | `x/exp/apidiff`, `~/.cache/crush-cmdguard/release/apidiff-v5.1.0..HEAD.txt`                                        |
| No consumer code references the five removed sentinels                                                                                                                                                  | `rg` over `~/projects` (only hit: the vendored copy in `media-atlas/vendor/`)                                      |
| Only lint needs a sub-module tag (new rule CG010); the other six changed in go.mod/go.sum or tests only                                                                                                 | `git diff --stat <tag>..HEAD -- <dir>` for all seven                                                               |
| 48 sibling `go.mod` files pin `cmdguard/v5 v5.1.0`                                                                                                                                                      | `grep -l 'larsartmann/cmdguard/v5 v' ~/projects/*/go.mod`                                                          |
| `master-protection` ruleset carries `deletion` and `non_fast_forward` only                                                                                                                              | `gh api repos/LarsArtmann/cmdguard/rulesets/27045498`                                                              |
| Four dependabot PRs are red: #37 (cancelled smoke jobs), #36 (old cadence state), #33 and #26 (GOWORK=off go.sum gaps)                                                                                  | `gh pr checks`, job logs                                                                                           |
| `library-policy.yaml` is dead: policies are compiled into the tool, BuildFlow passes no config                                                                                                          | BuildFlow `tools/providers/library_policy.go` header comment; library-policy has no `--config` flag                |
| `docs/PERFORMANCE.md` still reads v4.0.0 / 2026-08-06                                                                                                                                                   | `head -6 docs/PERFORMANCE.md`                                                                                      |
| The website has no MDX linter, no Lighthouse config, no link-check schedule, no `.well-known` directory                                                                                                 | `ls website/.remark* website/lighthouserc.json website/public/.well-known`; `grep -rl schedule: .github/workflows` |
| `release.yml` creates commit-based release notes only; no SBOM, no license artifact                                                                                                                     | `cat .github/workflows/release.yml`                                                                                |
| Six sub-module changelogs are missing or still the template: spinner, telemetry, flightrecorder and schema have no file; glamour and prompts carry the Keep a Changelog template                        | `git tag -l` (15 sub-module tags outside lint), `gh release list`, `head` of each `CHANGELOG.md`                   |

**Errata (corrections the next session must not rediscover)**

1. **SA8 is the version decision.** TODO row SA8 ("release vehicle for the 5 removed sentinels:
   v5.2.0 minor vs v6") already tracks owner question 1 of the 14-20 report. The 2026-12-07 plan
   (its M25) already called the next release v5.2.0. The plan assumes v5.2.0 and treats SA8 as the
   first blocker.
2. **Two cross-repo rows look done and were never struck.** SU13: `func createDeal` exists at
   `crm/internal/carddavin/projection_test.go:149`. SU20: the secret-quoting lesson exists at
   `crush-config/references/lessons.md:2147`. Both need a merge-by-reference tick (M12).
3. **SU9 is half done.** pingen-spike's `go.mod` is on v5.1.0 with a clean tree (bump committed);
   only its docs-gates state is unknown.
4. **The 2026-12-07 plan's errata calls `CHANGELOG.md` frozen.** This repo contradicts it: the
   pre-tag gate refuses a tag without a `## [X.Y.Z]` section, and `docs-gates purge` writes purge
   lines into the file. This plan treats it as the release-notes source. Owner: say so if the
   freeze was meant for cmdguard too.
5. **DC1 names `PERFORMANCE.md`; the file is `docs/PERFORMANCE.md`.**
6. **CI1 to CI4 sit under the "Lint Sub-Module" heading** in `TODO_LIST.md` (section drift,
   harmless; not fixed here to avoid re-pointing routed arrows).
7. **Six TODO sections are empty tables** (Delivery, Fleet v5 Migration, Release & CI Hardening,
   Harvested 2026-11-07, Security, FM addenda). Left alone: deleting sections is a separate
   cleanup, and `check-rows:ledger` markers must move with them.
8. **The R rows of 2026-12-09 bind ten older report items by wording, not by verdict.** Purging or
   renaming an R row before M16 gives them explicit verdicts makes them re-surface above the pin.
9. **Tag order for lint (found in the first execution pass).** M3 and M4 cannot both sit on the
   `v5.2.0` commit: `lint/go.sum` cannot carry checksums for a version the proxy has not indexed,
   and CI's `GOWORK=off` smoke job for `lint/` goes red until the tag exists. The precedent is
   `lint/v0.4.0` (`ff6913d`, its own later commit with the real `v5.1.0` pin and the
   version-scoped replace). Run the release lane as: M2 cut, CI green, `v5.2.0` on the cut
   commit, wait for the proxy, then M3 (changelog section, pin, version-scoped replace,
   workspace-aware tidy), CI green, `lint/v0.5.0` on that commit. `scripts/pre-tag-check.sh`
   covers only the root tag (it accepts `vX.Y.Z` and reads the root changelog), so the lint tag
   is gated by hand with the same list.
10. **Annotate before strike (same pass).** Striking R13 and SA8 before their bound report items
    carried verdicts flipped two items to unharvested (freshness FAIL, audit-all 99 against the
    pin 97). Order for every strike: annotate the bound items, pre-flight the verdict words,
    strike and purge, battery, one commit.

---

## 1. The Pareto breakdown

Value weights are judgment calls on one scale: what a consumer, an AI session reading the docs,
or a maintainer gets. They sum to 100. Effort shares are the real numbers (2045 minutes total),
so the curve is visible: the release track is 13% of the work.

### The 1% → 51% of the result

**Ship v5.2.0 and lint/v0.5.0, proven.** Everything since 2026-11-11 (exit-code policy,
`ExecuteToExit` seam, error hints, pristine machine contract, deterministic `--output` help,
CG010) is finished and sitting on master. It reaches nobody until it is tagged. M1 to M6: 270
minutes, 13% of the effort, value weight 51.

### The 4% → 64% of the result

**Make the release usable where it is read.** The consumer skill and AGENTS.md still describe the
v5.1.0 surface, the website changelog stops at v5.0.0, six sub-module changelogs are missing or still
templates, and 48 consumers pin v5.1.0. M7 to M11: 390 minutes, cumulative effort share 32%,
value weight 64.

### The 20% → 80% of the result

**Make the backlog tell the truth and keep the tree clean.** A stale backlog misdirects every
future session: six cross-repo rows that are partly done, 97 report items without verdicts, a
dead policy file, four red dependabot PRs, a v4 performance document, findings nobody has
classified. M12 to M19: 670 minutes, cumulative effort share 65%, value weight 80.

### The remaining 20% → 100%

**Hardening and polish.** Security disclosure path, content linting, link and performance
budgets, SBOM artifacts, branch protection, policy documents, website polish, one spike. M20 to
M28: 715 minutes (the remaining 35% of the effort), value weight 20. Four of these rows wait on
an owner decision (M25).

---

## 2. Macro plan — 28 tasks, 30 to 100 min each, ALL work included

Sorted by tier (importance), then by dependency order inside the tier. CV = customer value
(1 to 5), I = impact on the project (1 to 5). Every open TODO row appears in "Covers"; a row
split over several tasks names its half (R1 cut and tag, R6 bump and script) or is a drain row
spread over M13 to M16 (R7, DC2). "owner" in Needs marks a task that cannot start without a
decision or a privilege. 28 tasks is one above the skill's ceiling of 27: R4 was missing from
the first draft, and a complete backlog wins.

| #   | Task                                                                                                              | Covers                            | CV | I | Min | Needs                                | Tier | Value |
| --- | ----------------------------------------------------------------------------------------------------------------- | --------------------------------- | -- | - | --- | ------------------------------------ | ---- | ----- |
| M1  | Quality battery on today's tree: full BuildFlow run, then `golangci-lint` and `go test -race` in both modules     | R13                               | 4  | 5 | 45  | settled tree                         | 1%   | 7     |
| M2  | Record the SA8 verdict and cut `## [5.2.0]` in the root changelog (rename only, purge lines byte-identical)       | SA8, R1 (cut)                     | 5  | 5 | 45  | M1 green, owner (SA8)                | 1%   | 12    |
| M3  | Cut `[0.5.0]` in `lint/CHANGELOG.md`, bump the lint pin to `v5.2.0`, version-scope the replace                    | R2 (cut)                          | 3  | 5 | 45  | M2                                   | 1%   | 6     |
| M4  | Pre-tag gate, two annotated tags on HEAD, push the tags, watch the Release workflow                               | R1 (tag), R2 (tag)                | 5  | 5 | 60  | M1 to M3, CI green, owner ("tag it") | 1%   | 13    |
| M5  | Release pages: replace the v5.2.0 notes with curated ones, create lint/v0.5.0, backfill lint/v0.4.0               | R3                                | 3  | 3 | 45  | M4                                   | 1%   | 6     |
| M6  | Post-release verification: proxy versions, clean-directory `go get`, pkg.go.dev renders the testutil godoc        | SA15                              | 4  | 4 | 30  | M4                                   | 1%   | 7     |
| M7  | Sync the consumer skill and AGENTS.md with the v5.2.0 surface (exit-code policy, testutil harness, versions)      | R12                               | 5  | 4 | 75  | M4                                   | 4%   | 4     |
| M8  | Fleet bump to v5.2.0 with `scripts/fleet-bump.sh`; classify every FAIL and SKIP                                   | R6 (bump)                         | 5  | 5 | 100 | M4                                   | 4%   | 5     |
| M9  | Refresh `scripts/fleet-sweep.sh` and run it on a schedule                                                         | R6 (script), CI2                  | 2  | 3 | 60  | M8                                   | 4%   | 1     |
| M10 | Website changelog document: add the v5.1.0 and v5.2.0 sections, build, deploy, smoke                              | R14                               | 3  | 3 | 60  | M2                                   | 4%   | 1.5   |
| M11 | Sub-module changelog backfill: six files from the 15 sub-module release bodies and tag history                    | R4                                | 2  | 2 | 95  | none                                 | 4%   | 1.5   |
| M12 | Close the six stale cross-repo rows with evidence from their own repos                                            | SU9, SU11, SU12, SU13, SU20, SU40 | 1  | 4 | 75  | read access to the sibling repos     | 20%  | 3     |
| M13 | Drain A: the four 7 to 8-item report files (30 items) through z.ai agents, one file per prompt                    | R7, DC2                           | 1  | 4 | 80  | owner (z.ai budget)                  | 20%  | 2     |
| M14 | Drain B: the four 6 to 7-item report files (25 items)                                                             | R7, DC2                           | 1  | 4 | 75  | M13                                  | 20%  | 2     |
| M15 | Drain C: the nine 3 to 5-item report files (37 items)                                                             | R7, DC2                           | 1  | 3 | 100 | M14                                  | 20%  | 2.5   |
| M16 | Drain D: the eleven 1 to 2-item files, explicit verdicts for the ten coincidental binds, `audit_max` to 0         | R7, DC2                           | 1  | 3 | 80  | M15                                  | 20%  | 2     |
| M17 | Config truth: go-health baseline accepts, delete the dead policy file, branching-flow record, two upstream issues | R8, R9, R10, R11                  | 1  | 4 | 100 | none                                 | 20%  | 2     |
| M18 | `docs/PERFORMANCE.md` refresh: benchmarks on a quiet machine, v5 numbers, v5 paths                                | DC1                               | 3  | 3 | 100 | load average under 8                 | 20%  | 1     |
| M19 | Settle the four dependabot PRs (#37, #36, #33, #26)                                                               | R5                                | 3  | 3 | 60  | owner (push to PR branches or close) | 20%  | 1.5   |
| M20 | Serve `/.well-known/security.txt`                                                                                 | W7                                | 4  | 3 | 30  | none                                 | tail | 3     |
| M21 | MDX linter over `website/src/**/*.mdx`, wired into the website workflow                                           | W6                                | 3  | 3 | 75  | none                                 | tail | 3     |
| M22 | Scheduled external-link check and a Lighthouse budget for `/`                                                     | W11, W12                          | 3  | 3 | 100 | owner (token for the schedule)       | tail | 3     |
| M23 | SBOM and license artifacts on every tag                                                                           | CI1                               | 4  | 3 | 60  | none                                 | tail | 3     |
| M24 | Required status checks on the ruleset; draft `DEPRECATION_POLICY.md`                                              | CI3, CI4                          | 2  | 4 | 90  | owner (ruleset admin)                | tail | 2     |
| M25 | Decisions record: hreflang, the CG009 idea, issue #25 (slim root profile), the launch video                       | W5, CT1, W8, issue #25            | 2  | 3 | 60  | owner (four decisions)               | tail | 2     |
| M26 | Website polish A: OG image per route, copy-to-clipboard verification                                              | W9, W10                           | 3  | 2 | 100 | M25 (video decision first)           | tail | 1.5   |
| M27 | Website polish B: link-target title assertion, fragment type-check harness                                        | W13, W2                           | 2  | 2 | 100 | none                                 | tail | 1.5   |
| M28 | L6 spike (time-boxed): golangci-lint module-plugin distribution for the lint rules                                | L6                                | 1  | 2 | 100 | none                                 | tail | 1     |

Totals: 28 tasks, 2045 minutes (34.1 hours). Tier sums: 1% = 270 min / value 51; 4% = 390 / 13;
20% = 670 / 16; tail = 715 / 20.

---

## 3. Fine plan — 148 task rows, 160 units with repeats, at most 12 min each, ALL work included

"×n" repeats a row; the repeats count toward the 160 units. Minutes are wall-clock for one
person on this loaded box (agent runs overlap).

### M1 — Quality battery (45 min, R13)

| #    | Fine task                                                                                                                                | Min |
| ---- | ---------------------------------------------------------------------------------------------------------------------------------------- | --- |
| M1.1 | `buildflow --fix --build-mode=full --budget 15m --log-level warn --max-time 15m` alone; read the summary to the end (done 16:32: exit 0) | 3   |
| M1.2 | `golangci-lint run ./...` in the root module; read the exit code                                                                         | 12  |
| M1.3 | `golangci-lint run ./...` in `lint/`, then `go test ./... -count=1` there                                                                | 10  |
| M1.4 | `GOEXPERIMENT=jsonv2 go test ./... -count=1 -timeout 120s -race` in the root module                                                      | 12  |
| M1.5 | Record the four exit codes in the status report update line; strike R13 (strike, purge, battery)                                         | 8   |

### M2 — SA8 verdict and the v5.2.0 cut (45 min, SA8 + R1 cut)

| #    | Fine task                                                                                                                                    | Min |
| ---- | -------------------------------------------------------------------------------------------------------------------------------------------- | --- |
| M2.1 | Owner answers SA8; write the verdict on the SA8 row with evidence (apidiff file, consumer grep)                                              | 5   |
| M2.2 | Draft the highlights block: ten user-visible changes from `[Unreleased]` Added and Fixed                                                     | 12  |
| M2.3 | `docs-gates freshness . --pre-flight` the new lines; rename `## [Unreleased]` to `## [5.2.0] - <date>`; insert an empty `[Unreleased]` block | 10  |
| M2.4 | `--land-parity`, `docs-gates run .`, `dprint check` on the touched files                                                                     | 8   |
| M2.5 | Commit; read the CI, Sub-module Smoke Tests and Website conclusions on that commit                                                           | 10  |

### M3 — lint 0.5.0 cut (45 min, R2 cut)

| #    | Fine task                                                                                                                                          | Min |
| ---- | -------------------------------------------------------------------------------------------------------------------------------------------------- | --- |
| M3.1 | Write `## [0.5.0] - <date>` in `lint/CHANGELOG.md`: Added CG010; Changed name-tracing limits, dogfood exit path, jsonv2 report, go-finding v1.16.0 | 12  |
| M3.2 | `cd lint && go mod edit -require=github.com/larsartmann/cmdguard/v5@v5.2.0` and `-replace=github.com/larsartmann/cmdguard/v5@v5.2.0=../`           | 6   |
| M3.3 | Workspace-aware `go mod tidy` in `lint/`; `go build ./...` and `go test ./... -count=1`                                                            | 12  |
| M3.4 | `buildflow -s gomod-check`; confirm `rules_table_test` still pins the README table                                                                 | 12  |

### M4 — Pre-tag gate and tags (60 min, R1 tag + R2 tag)

| #    | Fine task                                                                                                                       | Min |
| ---- | ------------------------------------------------------------------------------------------------------------------------------- | --- |
| M4.1 | Tree clean and `HEAD` equal to `origin/master`; `scripts/pre-tag-check.sh v5.2.0 --fast`, first half (tree checks, tests, lint) | 12  |
| M4.2 | Second half: workflow smoke, website build, JSON-LD; read "ALL PRE-TAG CHECKS PASSED"                                           | 12  |
| M4.3 | `gh run list --branch master`: the release commit is green in all three workflows                                               | 12  |
| M4.4 | On "tag it": `git tag -a v5.2.0` and `git tag -a lint/v0.5.0` on HEAD with highlight messages; `git tag --points-at HEAD`       | 6   |
| M4.5 | `git push origin v5.2.0 lint/v0.5.0`; watch the Release workflow run                                                            | 12  |
| M4.6 | Strike the tag halves of R1 and R2 with the two tag hashes                                                                      | 6   |

### M5 — Release pages (45 min, R3)

| #    | Fine task                                                                           | Min |
| ---- | ----------------------------------------------------------------------------------- | --- |
| M5.1 | Write the v5.2.0 notes file from the highlights block (the removed sentinels first) | 10  |
| M5.2 | `gh release edit v5.2.0 --notes-file` replaces the commit-based notes               | 5   |
| M5.3 | Notes file and `gh release create lint/v0.5.0`                                      | 12  |
| M5.4 | `gh release create lint/v0.4.0` from the `[0.4.0]` section (backfill)               | 10  |
| M5.5 | Strike R3                                                                           | 5   |

### M6 — Post-release verification (30 min, SA15)

| #    | Fine task                                                                                                                                | Min |
| ---- | ---------------------------------------------------------------------------------------------------------------------------------------- | --- |
| M6.1 | `GOEXPERIMENT=jsonv2 GOWORK=off go list -m -versions github.com/larsartmann/cmdguard/v5` lists v5.2.0 (retry until the proxy indexed it) | 5   |
| M6.2 | Throwaway module: `go get github.com/larsartmann/cmdguard/v5@v5.2.0` and `.../lint@v0.5.0`; `go build ./...`                             | 10  |
| M6.3 | Fetch `https://pkg.go.dev/fetch/github.com/larsartmann/cmdguard/v5@v5.2.0`; confirm the `pkg/testutil` page renders                      | 10  |
| M6.4 | Strike SA15 with the proxy and pkg.go.dev evidence                                                                                       | 5   |

### M7 — Consumer skill and contributor guide (75 min, R12)

| #    | Fine task                                                                                                                                               | Min |
| ---- | ------------------------------------------------------------------------------------------------------------------------------------------------------- | --- |
| M7.1 | Read `.agents/skills/cmdguard/SKILL.md`; list every gap against the apidiff additions and CG010                                                         | 12  |
| M7.2 | Write the exit-code section: policy opt-in, `ExitCode`, the `ExecuteToExit` seam, the 1 to 255 clamp                                                    | 12  |
| M7.3 | Write the `pkg/testutil` adoption lines: `AssertExitMatrix`, the golden flag, `RunBinary`                                                               | 10  |
| M7.4 | Fix version wording, the lint tag list and the rule pointer (CG010); run the fan-out guard and read the skill through `~/.config/crush/skills/cmdguard` | 12  |
| M7.5 | AGENTS.md: status line, lint tags, the seven-module smoke matrix, sentinel wording                                                                      | 12  |
| M7.6 | `go test ./pkg/cmdguard/v5 -run TestSkill`; `scripts/check-guide-sync.sh`; strike R12                                                                   | 12  |

### M8 — Fleet bump (100 min, R6 bump)

| #    | Fine task                                                                                                | Min | × |
| ---- | -------------------------------------------------------------------------------------------------------- | --- | - |
| M8.1 | Inventory the pinned consumers; run `scripts/fleet-bump.sh v5.2.0` in the background with a log          | 12  | 1 |
| M8.2 | Read the per-repo verdict lines; group OK, FAIL, SKIP, PARTIAL                                           | 6   | 1 |
| M8.3 | Each FAIL: read the build or vet error, classify (API break or unrelated), fix in the consumer or report | 12  | 3 |
| M8.4 | Each SKIP (dirty tree): hand the bump to the owning session, re-run once                                 | 12  | 1 |
| M8.5 | Re-run until every consumer is on v5.2.0 or has a named owner; write the verdict table                   | 12  | 1 |
| M8.6 | Strike the bump half of R6                                                                               | 5   | 1 |

### M9 — Fleet evidence script and schedule (60 min, R6 script + CI2)

| #    | Fine task                                                                                                                        | Min |
| ---- | -------------------------------------------------------------------------------------------------------------------------------- | --- |
| M9.1 | Rebuild the repo list in `scripts/fleet-sweep.sh` from the M8 inventory; fix the v5.1.0 wording                                  | 12  |
| M9.2 | Run `scripts/fleet-sweep.sh` in the background; read the verdict table                                                           | 12  |
| M9.3 | Draft `.github/workflows/fleet-sweep.yml`: `schedule` plus `workflow_dispatch`, read-only permissions, verdict table as artifact | 12  |
| M9.4 | `scripts/check-workflow-smoke.sh`, `actionlint`, `dprint check` on the new workflow                                              | 6   |
| M9.5 | Trigger `workflow_dispatch`, read the run; strike CI2 and R6                                                                     | 12  |

### M10 — Website changelog document (60 min, R14)

| #     | Fine task                                                                                          | Min |
| ----- | -------------------------------------------------------------------------------------------------- | --- |
| M10.1 | Write the v5.1.0 section of `website/src/content/docs/changelog.mdx` from `CHANGELOG.md` `[5.1.0]` | 12  |
| M10.2 | Write the v5.2.0 section from the highlights block                                                 | 12  |
| M10.3 | `cd website && pnpm build`; `python3 scripts/check-website-links.py`                               | 12  |
| M10.4 | Read the Website workflow run; `python3 scripts/check-website-smoke.py` against the live site      | 12  |
| M10.5 | Strike R14                                                                                         | 5   |

### M11 — Sub-module changelog backfill (95 min, R4)

| #     | Fine task                                                                                                                                                                                          | Min | × |
| ----- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --- | - |
| M11.1 | `gh release view <tag> --json body`, the root `CHANGELOG.md` `[5.0.0]` section and `git log --oneline <prev>..<tag> -- <dir>` for the 15 sub-module tags outside lint; table of tag, date, heading | 12  | 1 |
| M11.2 | Write one sub-module changelog in the shape of `lint/CHANGELOG.md` (one dated `## [x.y.z]` section per tag); replace the two template files                                                        | 12  | 6 |
| M11.3 | Read all six files against `git tag -l '<name>/*'` (every tag has a section, dates match); strike R4                                                                                               | 8   | 1 |

### M12 — Stale cross-repo rows (75 min, SU9, SU11, SU12, SU13, SU20, SU40)

| #     | Fine task                                                                                         | Min |
| ----- | ------------------------------------------------------------------------------------------------- | --- |
| M12.1 | SU13: `git -C ~/projects/crm log -S'func createDeal' --oneline -1`; tick merge-by-reference       | 8   |
| M12.2 | SU20: the crush-config commit behind `lessons.md:2147`; tick merge-by-reference                   | 6   |
| M12.3 | SU9: `docs-gates run .` inside pingen-spike (read-only); green means tick, red means one fix task | 12  |
| M12.4 | SU12: `go test -run TestContainerHealthCheckJoinsAllFailures -count=3 ./...` in nsfw-classifier   | 12  |
| M12.5 | SU11: find the CV render-goldens test, run it three times, read for order stability               | 12  |
| M12.6 | SU40: `buildflow --build-mode pre-commit` in templ-components; count findings; verdict            | 12  |
| M12.7 | Strike and purge the closed rows; `docs-gates run .`                                              | 10  |

### M13 — Drain A (80 min, R7 + DC2): 2026-11-22_17-40, 2026-10-02_16-08, 2026-11-08_03-56, 2026-11-02_04-15

| #     | Fine task                                                                                                                       | Min |
| ----- | ------------------------------------------------------------------------------------------------------------------------------- | --- |
| M13.1 | Probe z.ai with one small read-only dispatch; read its status before batching                                                   | 5   |
| M13.2 | Dispatch four GLM-5.4 drain prompts from `~/.cache/crush-cmdguard/drain/items/` (one file each)                                 | 8   |
| M13.3 | Verify two returned files: `docs-gates annotate .` CLEAN, check-rows --strict, bare-rows, two `merge-base --is-ancestor` checks | 12  |
| M13.4 | Verify the other two returned files the same way                                                                                | 12  |
| M13.5 | Route the OPEN proposals: pre-flight the new rows, or record them owner-gated                                                   | 12  |
| M13.6 | Audit-all replay; lower `audit_max` to the residual; battery; note the number in the status report                              | 10  |

### M14 — Drain B (75 min, R7 + DC2): 2026-11-02_00-05, 2026-11-08_12-25, 2026-10-17_00-00, 2026-10-10_02-01

| #     | Fine task                                                          | Min |
| ----- | ------------------------------------------------------------------ | --- |
| M14.1 | Dispatch the four prompts (GLM-5.4)                                | 8   |
| M14.2 | Verify two returned files (annotate CLEAN, row gates, hash checks) | 12  |
| M14.3 | Verify the other two                                               | 12  |
| M14.4 | Route the OPEN proposals                                           | 12  |
| M14.5 | Audit-all replay; lower the pin; battery                           | 10  |

### M15 — Drain C (100 min, R7 + DC2): 2026-11-21_07-31, 2026-11-02_03-07, 2026-11-02_00-33, 2026-10-17_00-19, 2026-11-02_15-19, 2026-11-21_13-10, 2026-11-21_01-56, 2026-11-11_17-42, 2026-11-11_17-30, 2026-11-11_08-24, 2026-10-04_08-30

| #     | Fine task                                                           | Min |
| ----- | ------------------------------------------------------------------- | --- |
| M15.1 | Dispatch the five 3 to 5-item files (GLM-5.4), at most four at once | 8   |
| M15.2 | Verify three returned files                                         | 12  |
| M15.3 | Verify the other two                                                | 12  |
| M15.4 | Dispatch the six 3-item files (`glm-5.3-flash`)                     | 8   |
| M15.5 | Verify three returned files                                         | 10  |
| M15.6 | Verify the other three                                              | 10  |
| M15.7 | Route the OPEN proposals; audit-all replay; lower the pin; battery  | 12  |

### M16 — Drain D and the final ratchet (80 min, R7 + DC2): the eleven 1 to 2-item files

| #     | Fine task                                                               | Min |
| ----- | ----------------------------------------------------------------------- | --- |
| M16.1 | Dispatch the eleven small files (`glm-5.3-flash`), at most four at once | 8   |
| M16.2 | Verify six returned files                                               | 10  |
| M16.3 | Verify the other five                                                   | 10  |
| M16.4 | Explicit verdicts for the ten coincidental binds (14-20 report, f 25)   | 12  |
| M16.5 | Audit-all at 0; set `audit_max: 0`; battery; strike DC2 and R7          | 10  |

### M17 — Config truth, records, upstream issues (100 min, R8, R9, R10, R11)

| #     | Fine task                                                                                                      | Min |
| ----- | -------------------------------------------------------------------------------------------------------------- | --- |
| M17.1 | `buildflow baseline add` the four exact `samber/do/v2` go-health finding ids                                   | 5   |
| M17.2 | AGENTS.md Lint Strategy: why the go-health companion does not apply to a CLI library                           | 8   |
| M17.3 | `git rm library-policy.yaml`; AGENTS.md note that the policy tool has no on-disk config                        | 10  |
| M17.4 | Close `ROADMAP.md` row 10 (it still says "Verify `library-policy.yaml`")                                       | 5   |
| M17.5 | AGENTS.md: the reviewed branching-flow classes as a table with counts and reasons                              | 12  |
| M17.6 | ROADMAP entry for a PHANTOM branding pass; keep or inline `isAllowedValue` with a one-line note                | 8   |
| M17.7 | Verify the module-inventory source (no filter for `use` paths outside the repo root); file the BuildFlow issue | 12  |
| M17.8 | Verify the pytest banner parser in BuildFlow; file the second issue                                            | 12  |
| M17.9 | `buildflow -s library-policy` (expect 26, all accepted); strike R8 to R11                                      | 12  |

### M18 — `docs/PERFORMANCE.md` (100 min, DC1)

| #     | Fine task                                                                              | Min |
| ----- | -------------------------------------------------------------------------------------- | --- |
| M18.1 | Read the document; list every claim bound to v4                                        | 10  |
| M18.2 | Wait for load under 8 (`uptime`); run the benchmark suite five times in the background | 10  |
| M18.3 | Read the results; compute medians                                                      | 10  |
| M18.4 | Rewrite the TL;DR with v5.2.0 numbers and the recorded machine                         | 12  |
| M18.5 | Rewrite the tables                                                                     | 12  |
| M18.6 | Replace `pkg/cmdguard/v4` paths; `dprint check`; link check; strike DC1                | 12  |

### M19 — Dependabot PRs (60 min, R5)

| #     | Fine task                                                                                  | Min |
| ----- | ------------------------------------------------------------------------------------------ | --- |
| M19.1 | #37: re-run the cancelled smoke jobs; read the result                                      | 10  |
| M19.2 | #36: re-run the failed dogfood job; read the result                                        | 10  |
| M19.3 | #33: reproduce the gowork-off failure in a detached worktree of the PR branch              | 12  |
| M19.4 | #33 fix: workspace-aware tidy in `glamour/`, commit on the PR branch (needs push approval) | 12  |
| M19.5 | #26 fix: the same for `spinner/`                                                           | 12  |
| M19.6 | Strike R5 with the outcome                                                                 | 4   |

### M20 — security.txt (30 min, W7)

| #     | Fine task                                                                                                          | Min |
| ----- | ------------------------------------------------------------------------------------------------------------------ | --- |
| M20.1 | Write `website/public/.well-known/security.txt` (contact from `SECURITY.md`, expiry)                               | 8   |
| M20.2 | Ignore exception in `firebase.json`; confirm `dist/.well-known/security.txt` after the build                       | 12  |
| M20.3 | Add the route and an `Expires`-in-the-future check to `check-website-smoke.py`; live check after deploy; strike W7 | 10  |

### M21 — MDX linter (75 min, W6)

| #     | Fine task                                                                                                              | Min | × |
| ----- | ---------------------------------------------------------------------------------------------------------------------- | --- | - |
| M21.1 | Decide the tool (remark-lint family against markdownlint) on the two needs: frontmatter required, code-fence languages | 10  | 1 |
| M21.2 | Add the devDependency and the config (frontmatter, heading order, fence languages)                                     | 12  | 1 |
| M21.3 | Run on `website/src/**/*.mdx`; triage the findings                                                                     | 12  | 1 |
| M21.4 | Fix the findings, one pass                                                                                             | 12  | 2 |
| M21.5 | Website workflow step; strike W6                                                                                       | 12  | 1 |

### M22 — Scheduled link check and Lighthouse budget (100 min, W11 + W12)

| #     | Fine task                                                                                         | Min | × |
| ----- | ------------------------------------------------------------------------------------------------- | --- | - |
| M22.1 | Draft `.github/workflows/link-check.yml` (schedule, dispatch, lychee, token)                      | 12  | 1 |
| M22.2 | Run it by dispatch; read the report                                                               | 12  | 1 |
| M22.3 | Fix the link rot it reports                                                                       | 12  | 2 |
| M22.4 | `website/lighthouserc.json` with LCP and CLS asserts on `/`; the Lighthouse CLI config            | 12  | 1 |
| M22.5 | Lighthouse CI step after the site build, budgets set from a measured baseline; strike W11 and W12 | 12  | 1 |

### M23 — SBOM and license artifacts (60 min, CI1)

| #     | Fine task                                                                          | Min |
| ----- | ---------------------------------------------------------------------------------- | --- |
| M23.1 | SBOM step in `release.yml` (pinned SHA; CycloneDX and SPDX)                        | 12  |
| M23.2 | License report step (pinned tool)                                                  | 12  |
| M23.3 | `scripts/check-workflow-smoke.sh`, `actionlint`; prove it with `workflow_dispatch` | 12  |
| M23.4 | Attach the artifacts to the v5.2.0 and lint/v0.5.0 releases                        | 12  |
| M23.5 | Strike CI1                                                                         | 5   |

### M24 — Required checks and deprecation policy (90 min, CI3 + CI4)

| #     | Fine task                                                                                                   | Min |
| ----- | ----------------------------------------------------------------------------------------------------------- | --- |
| M24.1 | List the ruleset's check names and the workflow job names that must be required                             | 10  |
| M24.2 | Draft the ruleset update (`required_status_checks`, strict)                                                 | 12  |
| M24.3 | Apply it with `gh api --method PATCH` (owner approval)                                                      | 5   |
| M24.4 | Prove it on a probe pull request                                                                            | 12  |
| M24.5 | Draft `docs/DEPRECATION_POLICY.md` (since-annotations, support windows, when an exported identifier may go) | 12  |
| M24.6 | Link it from README, AGENTS.md and the contributing page; strike CI3 and CI4                                | 12  |

### M25 — Decisions record (60 min, W5 + CT1 + W8 + issue #25)

| #     | Fine task                                                                                                                       | Min |
| ----- | ------------------------------------------------------------------------------------------------------------------------------- | --- |
| M25.1 | Ask the owner the four decisions in one batch                                                                                   | 5   |
| M25.2 | Record the hreflang decision (implement `lang` and `x-default`, or document English-only)                                       | 12  |
| M25.3 | CG009 idea: TODO row or ROADMAP raw idea                                                                                        | 5   |
| M25.4 | Issue #25: triage comment with the two shapes (core sub-module split, import inversion); ROADMAP entry with the acceptance test | 12  |
| M25.5 | Launch video: scope and timing decision (product tour length, HyperFrames skill), then ROADMAP or schedule                      | 12  |
| M25.6 | Strike the decided rows                                                                                                         | 5   |

### M26 — Website polish A (100 min, W9 + W10)

| #     | Fine task                                                         | Min |
| ----- | ----------------------------------------------------------------- | --- |
| M26.1 | Pick the OG image approach (build-time generation per route)      | 12  |
| M26.2 | Generate and wire one OG image per route                          | 12  |
| M26.3 | Extend `check-website-smoke.py` to HEAD every OG URL              | 10  |
| M26.4 | Copy-to-clipboard verification script (one per code block family) | 12  |
| M26.5 | Wire it into the website workflow; strike W9 and W10              | 12  |

### M27 — Website polish B (100 min, W13 + W2)

| #     | Fine task                                                                                 | Min | × |
| ----- | ----------------------------------------------------------------------------------------- | --- | - |
| M27.1 | `check-website-links.py`: assert a title and a description on every internal link target  | 12  | 1 |
| M27.2 | Run it; fix the violations it reports                                                     | 12  | 2 |
| M27.3 | `check-docs-api.py`: compile fenced fragments tagged as fragments into a complete program | 12  | 2 |
| M27.4 | Wire the fragment pass into `check-guide-sync.sh`; strike W13 and W2                      | 12  | 1 |

### M28 — L6 spike (100 min, L6)

| #     | Fine task                                                                                        | Min | × |
| ----- | ------------------------------------------------------------------------------------------------ | --- | - |
| M28.1 | Read the golangci plugin module-register contract; list what an `analysis.Analyzer` bridge needs | 12  | 1 |
| M28.2 | Wrap CG001 and CG002 as analyzers                                                                | 12  | 2 |
| M28.3 | Load the plugin in a throwaway golangci configuration and measure                                | 12  | 1 |
| M28.4 | Verdict into the L6 row: feasible with an effort estimate, or re-frame as ROADMAP                | 12  | 1 |

---

## 4. Execution graph

```mermaid
flowchart TD
    D1["Owner: SA8 verdict (v5.2.0)"]
    D2["Owner: tag it"]
    D3["Owner: z.ai budget"]
    D4["Owner: PR pushes, ruleset, token, four tail decisions"]

    subgraph T1["1% → 51%: ship v5.2.0 and lint/v0.5.0"]
        M1["M1 quality battery"] --> M2["M2 SA8 + v5.2.0 cut"]
        M2 --> M3["M3 lint 0.5.0 cut"] --> M4["M4 pre-tag gate + tags"]
        M4 --> M5["M5 release pages"] --> M6["M6 post-release verification"]
    end

    subgraph T2["4% → 64%: usable where it is read"]
        M7["M7 skill + AGENTS sync"]
        M8["M8 fleet bump"] --> M9["M9 fleet sweep + schedule"]
        M10["M10 website changelog"]
        M11["M11 sub-module changelogs"]
    end

    subgraph T3["20% → 80%: backlog truth"]
        M12["M12 stale cross-repo rows"]
        M13["M13 drain A"] --> M14["M14 drain B"] --> M15["M15 drain C"] --> M16["M16 drain D + ratchet 0"]
        M17["M17 config truth + upstream issues"]
        M18["M18 PERFORMANCE.md"]
        M19["M19 dependabot PRs"]
    end

    subgraph T4["remaining 20% → 100%"]
        M20["M20 security.txt"]
        M21["M21 MDX linter"]
        M22["M22 link check + Lighthouse"]
        M23["M23 SBOM + license"]
        M24["M24 ruleset + deprecation policy"]
        M25["M25 decisions record"] --> M26["M26 polish A"]
        M26 --> M27["M27 polish B"]
        M28["M28 L6 spike"]
    end

    D1 --> M2
    D2 --> M4
    M4 --> M7
    M4 --> M8
    M2 --> M10
    D3 --> M13
    M16 --> M17
    D4 --> M19
    D4 --> M22
    D4 --> M24
    D4 --> M25
    M19 --> T4
```

Read it as four lanes. The release lane is a strict chain (each step needs the one before).
Lanes two and three start as soon as the tags exist (M7, M8 and M10 need the version number
only, M11 needs nothing). Lane four has no release dependency; M19, M22 and M24 wait for an
owner privilege.

---

## 5. Guardrails — do not verschlimmbessern

1. **No tag without three greens on the exact commit:** M1 battery, `scripts/pre-tag-check.sh
   v5.2.0`, and the CI run on the release commit. Tags are immutable once the proxy caches them.
2. **The changelog cut renames one heading.** Purge lines stay byte-identical: the audit-all
   replay binds report items to those lines.
3. **Living docs only through the ritual:** `--pre-flight` on the candidate lines, land,
   `--land-parity`, `docs-gates run .`. Read `--margins` before drafting rows; use only priority
   words that already exist in the file.
4. **Read-only research stays read-only:** `-mod=readonly` in the live tree, old revisions in
   detached worktrees, `git worktree list` as the closing check.
5. **Backup, `cmp`, then act.** No destructive step behind an unverified shell variable.
6. **Drain agents:** one report file per prompt, read-only evidence, the writer tool only, never
   a living doc, at most four at once, one probe dispatch first. Verify every returned file with
   `docs-gates annotate .` and a hash check.
7. **Silence nothing by disabling rules.** Accept with a written reason, or fix.
8. **Fleet bump never touches a dirty tree** (the script already skips it); a FAIL is classified
   before anyone edits the consumer.
9. **Sub-module `go.mod`:** the lint pin moves only with the tag commit, with a version-scoped
   replace; never `GOWORK=off go mod tidy` on a sub-module before the tag is on the proxy.
10. **No new framework for one job:** no release-cut script until the cut has been done by hand
    once and the steps still hurt (the 14-20 report proposed one; it is not in this plan).

---

## 6. Verification recipe (run in this order)

| After           | Command                                                                                                 | Pass when                                 |
| --------------- | ------------------------------------------------------------------------------------------------------- | ----------------------------------------- |
| M1              | `buildflow --fix --build-mode=full --budget 15m --log-level warn --max-time 15m`                        | exit 0, no failed step                    |
| M1, M3, M7      | `golangci-lint run ./...` (root and `lint/`); `GOEXPERIMENT=jsonv2 go test ./... -count=1 -race`        | 0 issues, `ok` for every package          |
| M2, M5 to M16   | `docs-gates run .` and `go run github.com/Artmann-Technologies/docs-gates/cmd/docs-gates@v0.6.0 run .`  | 10/10 PASS under both                     |
| M2, M12         | `docs-gates freshness . --land-parity`                                                                  | OK, recorded lines landed verbatim        |
| M3              | `cd lint && go build ./... && go test ./... -count=1`                                                   | ok                                        |
| M4              | `scripts/pre-tag-check.sh v5.2.0`                                                                       | "ALL PRE-TAG CHECKS PASSED"               |
| M4, M5          | `gh run list --branch master --limit 5`; `gh run list --workflow release.yml`                           | success on the tagged commit              |
| M6              | `go list -m -versions github.com/larsartmann/cmdguard/v5`                                               | v5.2.0 listed; clean `go get` builds      |
| M7              | `go test ./pkg/cmdguard/v5 -run TestSkill`; `scripts/check-guide-sync.sh`; fan-out guard                | all pass                                  |
| M10, M20 to M27 | `cd website && pnpm build`; `python3 scripts/check-jsonld.py`; `python3 scripts/check-website-smoke.py` | build clean, checks pass on the live site |
| M11             | `git tag -l '<name>/*'` for the six sub-modules against `*/CHANGELOG.md`                                | every tag has a dated section             |
| M13 to M16      | `docs-gates freshness . --audit-all --audit-max=<pin>`                                                  | residual at or under the pin, ending at 0 |
| M17             | `buildflow -s library-policy`; `buildflow baseline list`                                                | 26, all accepted                          |
| Any workflow    | `scripts/check-workflow-smoke.sh`; `actionlint <file>`; `dprint check <file>`                           | all clean                                 |

---

## 7. Open owner decisions

| #  | Decision                                                                                             | Blocks     | Recommendation                                                                                       |
| -- | ---------------------------------------------------------------------------------------------------- | ---------- | ---------------------------------------------------------------------------------------------------- |
| O1 | SA8: v5.2.0 minor despite the five removed exported sentinels, or restore them as deprecated aliases | M2 to M6   | v5.2.0: never returned by any code path, zero consumer references, removal documented                |
| O2 | Who tags and pushes the two tags                                                                     | M4         | this session, on your explicit "tag it", after the pre-tag gate is green                             |
| O3 | z.ai budget for the drain (four capped agents on 2026-12-09)                                         | M13 to M16 | one probe, then at most four concurrent; `glm-5.3-flash` for files with three items or fewer         |
| O4 | Push to dependabot PR branches (or close #33 and #26)                                                | M19        | close both; dependabot re-opens them on the next bump with a fresh base                              |
| O5 | Ruleset change (admin) and a token for the scheduled link check                                      | M22, M24   | approve both; both are read-only or additive                                                         |
| O6 | hreflang, the CG009 idea, issue #25 (slim root profile), the launch video                            | M25, M26   | English-only now, CG009 to ROADMAP, #25 to ROADMAP with the acceptance test, video after the release |
| O7 | Is `CHANGELOG.md` frozen for cmdguard? (the 2026-12-07 plan says so; this repo's gates say no)       | M2         | not frozen: the pre-tag gate reads it as the release-notes source                                    |

---

## 8. What this plan deliberately does not do

- It does not delete the six empty TODO sections (see errata 7).
- It does not fix the CI1 to CI4 heading drift (errata 6).
- It does not plan the PHANTOM branding pass itself; M17 only records it as a ROADMAP entry.
- It does not schedule the launch video; M25 decides whether it exists as work at all.
- It does not touch issue #25 beyond a triage decision; the slim root profile is a multi-day
  architecture change and belongs in ROADMAP until the owner picks a shape.
