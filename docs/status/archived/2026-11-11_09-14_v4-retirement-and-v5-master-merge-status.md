# cmdguard — v4 Retirement, v5 Master Merge: Status & Self-Critique

> **Live remainder:** archived 2026-12-31 (cadence: past the 45-day age limit). Every item
> carries an inline verdict (annotation pass of 2026-12-31): 82 prose items and all 34 table rows
> done with a landing commit, 11 routed to living `TODO_LIST.md`/`ROADMAP.md` rows (the arrows
> name them), 5 NOT-DO with their reasons and a one-line proposal each.

**Date:** 2026-11-11 09:14 CET (Wednesday)
**Session scope:** decide whether to merge `v5-scaffold` into `master`, execute the
merge, retire the v4 major line with a final release, and leave the trunk green.
**Starting point:** `master` at `0ef84dd` (module path `/v4`), `v5-scaffold` 53
commits ahead / 0 behind, `v5.0.0` already tagged on the branch and published.
**Ending point:** `master` at `359feb3` (module path `/v5`), `release/v4` at
`d887363` with `v4.3.1` as the final v4 release.
**Operator note:** the auto-commit daemon was active throughout and committed
some of this session's changes itself (see §2.4).

---

## 0. Executive summary

The merge was the easy part: `master` was a strict ancestor of `v5-scaffold`, so
it was a clean fast-forward — no rebase, no conflicts, 72 commits and 417 files.

The hard part was that **the tree was not actually mergeable as found**. Four
independent defects had to be fixed before `master` could go green:

1. ~~**v4 was uninstallable.** Every v4 tag since `v4.2.1` pinned the~~ done — the v4 line installs again: release/v4 carries real sibling pins and v4.3.1 resolves through the proxy
   ~~`flightrecorder`/`glamour`/`spinner` siblings to the zero pseudo-version~~
   ~~(`v0.0.0-00010101000000-000000000000`), which no proxy can resolve.~~
2. ~~**`v5-scaffold` did not build.** A dependency-bump commit had dropped four~~ done at `0ce8112`
   ~~`go.sum` `/go.mod` checksum lines, so `go build ./...` failed outright.~~
3. ~~**All seven sub-modules failed CI** with "updates to go.mod needed" after the~~ done at `143d7fe`
   ~~same bump.~~
4. ~~**The error-reference drift guard fought the markdown formatter**: dprint~~ done at `0ce8112`
   ~~aligns tables, the guard compared bytes, so any formatting pass turned it red~~
   ~~without a single fact changing.~~

All four are fixed, `nix run .#check-all` is green, and CI plus Sub-module Smoke
are green on `master`. One red check remains (website deploy, §4.1) and one
permanently red tag exists (`v4.3.0`, §4.2).

| Item                                                                                                        | State                                          |
| ----------------------------------------------------------------------------------------------------------- | ---------------------------------------------- |
| ~~`master` on v5, pushed~~ done at `359feb3`                                                                | ~~DONE (`359feb3`)~~                           |
| ~~v4 retired with final release~~ done — v4.3.1 shipped and is the final v4 release (gh release list today) | ~~DONE (`v4.3.1`)~~                            |
| ~~Full quality gate green~~ done at `359feb3`                                                               | ~~DONE (`check-all` → "All checks passed!")~~  |
| ~~CI + Sub-module Smoke on master~~ done at `359feb3`                                                       | ~~DONE (both `success`)~~                      |
| ~~Website deploy~~ done — guard fixed at 870bc1b; CI deploys green, run 43086278951, smoke 30/30            | ~~**RED** (pre-existing + stale guard, §4.1)~~ |
| ~~`v4.3.0` tag release check~~ done — permanent by tag immutability, superseded by the green v4.3.1         | ~~**RED forever** (own workflow bug, §4.2)~~   |
| ~~v5.1.0 release~~ done at `671c128`                                                                        | ~~NOT STARTED (42 commits past `v5.0.0`)~~     |

---

## 1. Why the merge was safe (evidence)

| Check                                                                                                | Result                                                                                                    |
| ---------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------- |
| ~~Divergence~~ done at `359feb3`                                                                     | ~~`v5-scaffold` 53 ahead, **0 behind** `master` → fast-forward, no merge commit~~                         |
| ~~Local `v5.0.0` tag~~ done at `56fd69b`                                                             | ~~annotated, SSH-signed, identical object to remote (`79757cb` → `56fd69b`)~~                             |
| ~~Tag ancestry~~ done at `56fd69b`                                                                   | ~~`v5.0.0` is an ancestor of the branch~~                                                                 |
| ~~Root `go.mod` at v5~~ done at `359feb3`                                                            | ~~real sibling pins (`flightrecorder v0.2.0`, `glamour v0.3.0`, `spinner v0.3.0`) → consumer-resolvable~~ |
| ~~Consumer smoke~~ done — proxy fetch and compile of the v5.0.0 pin re-verified per the 17-30 report | ~~`go get .../v5@v5.0.0` resolved from the proxy~~                                                        |
| ~~Working tree~~ done at `359feb3`                                                                   | ~~clean; only `go.work`/`go.work.sum` untracked-by-design (gitignored)~~                                  |

The decisive argument for landing it on `master`: `ci.yml` triggers only on
`push`/`pull_request` to `master|main`, so **the branch had never run CI**. The
only place to get CI validation was `master` itself.

---

## 2. What landed

### 2.1 Topology after the session

| Ref                                                                                           | Commit        | Meaning                                              |
| --------------------------------------------------------------------------------------------- | ------------- | ---------------------------------------------------- |
| ~~`master` / `origin/master`~~ done at `359feb3`                                              | ~~`359feb3`~~ | ~~v5 trunk (72 commits, 417 files since `0ef84dd`)~~ |
| ~~`v5-scaffold`~~ done at `359feb3`                                                           | ~~`359feb3`~~ | ~~fast-forwarded to `master` (kept, not deleted)~~   |
| ~~`release/v4`~~ done — the frozen branch exists locally and on origin at the final v4 commit | ~~`d887363`~~ | ~~frozen v4 line (2 commits since `0ef84dd`)~~       |
| ~~`v4.3.0`~~ done — tag exists, superseded by v4.3.1 (gh release list today)                  | ~~`52c73af`~~ | ~~first installable v4 (superseded)~~                |
| ~~`v4.3.1`~~ done — final v4 release; its release run 42981819212 is green (gh today)         | ~~`d887363`~~ | ~~**final** v4 release, green release run~~          |
| ~~`v5.0.0`~~ done at `56fd69b`                                                                | ~~`56fd69b`~~ | ~~current v5 release, now GitHub "Latest"~~          |
| ~~`release/v2.10`~~ done — legacy v2 branch untouched on origin                               | ~~`1c61a0d`~~ | ~~untouched legacy v2 maintenance~~                  |

### 2.2 v4 retirement content (`release/v4`)

- `go.mod`: `flightrecorder v0.1.0`, `glamour v0.2.0`, `spinner v0.2.0` (real
  pins; local `replace` directives stay unversioned, matching the documented
  release shape).
- `pkg/cmdguard/v4/doc.go`: `Deprecated:` retirement paragraph pointing at v5
  and at the migration guide.
- `README.md`: retirement banner at the top; "API Stability" rewritten; install
  command now points at v5.
- `CHANGELOG.md`: `[4.3.0]` and `[4.3.1]` sections, `[Unreleased]` reset.
- `AGENTS.md`: status line marks the line FINAL/retired.
- `.golangci.yml`: one scoped `staticcheck` / SA1019 exclusion for
  `(benchmarks|examples|tests)/` restricted to the retirement message text —
  without it the deprecation notice produced 13 self-inflicted findings.

### 2.3 Pre-merge repairs on the v5 trunk

| Fix                                                                 | Why it was blocking                                                                         | Commit                             |
| ------------------------------------------------------------------- | ------------------------------------------------------------------------------------------- | ---------------------------------- |
| ~~`go.sum` restore (4 `/go.mod` lines)~~ done at `0ce8112`          | ~~`go build` failed: "missing go.sum entry" — CI would have been red on the merged master~~ | ~~`0ce8112`~~                      |
| ~~Drift guard normalization~~ done at `0ce8112`                     | ~~formatter vs byte-equality split brain~~                                                  | ~~`0ce8112`~~                      |
| ~~7 sub-modules workspace-aware `go mod tidy`~~ done at `143d7fe`   | ~~"updates to go.mod needed" in the smoke job~~                                             | ~~`143d7fe` (+ daemon `8568abd`)~~ |
| ~~`release.yml` lint args `run ./...` → `./...`~~ done at `2218a19` | ~~every `v*` tag since v4.1.0 had a red release run~~                                       | ~~`2218a19`~~                      |
| ~~Docs: retirement + topology + workflow trap~~ done at `78354b2`   | ~~AGENTS.md/CHANGELOG had no record~~                                                       | ~~`78354b2`, `359feb3`~~           |

### 2.4 Commits the daemon made for this session

- `8b35230` — `docs/ERROR_REFERENCE.md` regeneration + `go.sum` + an untracked
  status report written by a concurrent session.
- `8568abd` — the `glamour` tidy (generic message; not amended).

Everything else was committed deliberately with a message explaining the why.

### 2.5 Release / CI evidence

| Run                                                                                                            | Workflow             | Commit/tag           | Result                              |
| -------------------------------------------------------------------------------------------------------------- | -------------------- | -------------------- | ----------------------------------- |
| ~~`42980794798`~~ done — re-verified via gh today: red on the args bug, as recorded                            | ~~Release~~          | ~~`v4.3.0`~~         | ~~**failure** (own `args` bug)~~    |
| ~~`42981819212`~~ done — re-verified via gh today: green                                                       | ~~Release~~          | ~~`v4.3.1`~~         | ~~**success**~~                     |
| ~~`42981877056`~~ done — re-verified via gh today: red on the stale guard; the guard is since fixed at 870bc1b | ~~Website~~          | ~~master `2218a19`~~ | ~~**failure** (stale `/v4` guard)~~ |
| ~~`42982137576`~~ done — re-verified via gh today: green                                                       | ~~CI~~               | ~~master `78354b2`~~ | ~~success~~                         |
| ~~`42982137501`~~ done — re-verified via gh today: green                                                       | ~~Sub-module Smoke~~ | ~~master `78354b2`~~ | ~~success~~                         |
| ~~`42982409522`~~ done — re-verified via gh today: green                                                       | ~~CI~~               | ~~master `359feb3`~~ | ~~success~~                         |
| ~~`42982409482`~~ done — re-verified via gh today: green                                                       | ~~Sub-module Smoke~~ | ~~master `359feb3`~~ | ~~success~~                         |

`nix run .#check-all` on `359feb3`: build (8 modules), race tests (8 modules),
lint (8 modules, 0 issues), format check, tidy check (8 modules), docs/guide
sync, dependency tables — **"All checks passed!"**.

---

## 3. Verification performed

- v4 release candidate, consumer shape: copy of the tree with the `replace`
  block stripped → `go build ./...` and `go test ./...` green, `go mod tidy`
  left the real pins untouched, no `00010101` anywhere.
- v4.3.1 through the proxy: scratch module, `go get .../v4@v4.3.1`, real program
  importing the library → built and ran.
- v5 consumer: `go get .../v5@v5.0.0` resolved.
- Retired-line lint: 0 issues after the scoped exclusion.
- Sub-modules: build + tests green for all 7 with `GOWORK=off` (the CI shape).
- GitHub: `v4.3.0` and `v4.3.1` release pages exist; `v5.0.0` marked _Latest_
  (it had been shadowed by the newly created v4.3.1).

---

## 4. (d) What is genuinely broken / my mistakes

### 4.1 Website deploy is RED and has been since 2026-11-08 (pre-existing, now merged)

`website.yml` guards import paths with a hard-coded `/v4` check:

```bash
BAD=$(grep -n 'github.com/larsartmann/cmdguard"[^/]\|github.com/larsartmann/cmdguard/v3' "$file")
```

The v5 changelog page (`website/src/content/docs/changelog.mdx:63`) legitimately
quotes the historical `/v3` module path, so the guard fails. The guard was never
updated during the v5 migration, and the workflow is path-filtered to
`website/**`, so it only fires when website files change — it stayed red on the
Nov 8 master push, on Dependabot PR #24, and now on the merged commit.

Consequence: **the documentation website has not deployed since the v5 docs
landed.** This is a real user-facing regression caused by a stale gate, not by
the merge itself, but the merge made it visible on trunk.

### 4.2 `v4.3.0` has a permanently red release check — my error

I tagged `v4.3.0` after verifying code locally (build, tests, lint, fmt,
consumer-shape) but **without reading `release.yml` first**. The workflow passed
`args: run ./...` to `golangci-lint-action`, which already supplies `run`, so it
executed `golangci-lint run run ./...` and exited 7. Tag immutability means that
check is red forever.

Cost: one extra tag on the proxy (`v4.3.0`), one superseded tag (`v4.3.1`),
and a manual backfill release page. The module content is identical between the
two, and `v4.3.1` is green, but the correct move was to read the workflow before
tagging. This bug had also silently failed the `v4.1.0`, `v4.2.0`, and `v4.2.1`
release runs — I could have spotted the pattern earlier.

### 4.3 Smaller things I did not leave clean

- The daemon's `8568abd` (glamour tidy) kept a generic auto-commit message; I
  amended the `release.yml` one (`2218a19`) but not this one.
- I left `release/v4`'s **sub-module** `go.mod` files carrying the same
  pseudo-version pins the root module had. They are unpublished dev artifacts
  (the last published sub-module tags are `v0.2.0` and resolve their own pins),
  so nothing external is broken — but the frozen branch is not internally
  consistent with the hygiene standard I applied to the root module.
- `/tmp/fix-master` worktree metadata is still `prunable` (not mine; untouched).

---

## 5. (a) FULLY DONE

1. ~~Merge decision backed by hard evidence (divergence, tags, proxy, consumer).~~ done at `359feb3`
2. ~~Fast-forward `master` → v5 tree, pushed (`0ef84dd..2218a19`, then docs).~~ done at `2218a19`
3. ~~v4 released as `v4.3.0` (pins + deprecation) and `v4.3.1` (green).~~ done — both tags exist and the v4.3.1 release run is green (gh release list today)
4. ~~`release/v4` branch created, pushed, and frozen as the v4 home.~~ done — the frozen branch exists locally and on origin
5. ~~Root module's poison pinned to published sibling versions; verified by a~~ done at `359feb3`
   ~~stripped-`replace` consumer-shape build **and** a real `go get` + program run.~~
6. ~~Deprecation signals: package doc, README banner, CHANGELOG, AGENTS.md.~~ done — pkg.go.dev renders the v4.3.1 Deprecated banner per the 11-08 archived report
7. ~~Scoped SA1019 exclusion so the retirement does not fail the line's own lint.~~ done — the scoped exclusion lives on release/v4 and the line lints clean
8. ~~`go.sum` repaired (4 missing `/go.mod` sums) so the trunk builds.~~ done at `0ce8112`
9. ~~Error-reference drift guard made formatting-proof; doc regenerated.~~ done at `0ce8112`
10. ~~All 7 sub-modules re-tidied and verified with `GOWORK=off`.~~ done at `143d7fe`
11. ~~`release.yml` `args` bug fixed on both branches; v4.3.1 release run green.~~ done — fixed on master (2218a19) and on release/v4; the v4.3.1 run is green
12. ~~`master` CI and Sub-module Smoke green on the final commit.~~ done at `359feb3`
13. ~~`nix run .#check-all` green (build/test/lint/fmt/tidy/docs/dep-tables).~~ done at `359feb3`
14. ~~GitHub releases: `v4.3.0` (backfilled, not latest), `v4.3.1`, `v5.0.0`~~ done — all three release pages exist (gh release list today)
    ~~marked _Latest_.~~
15. ~~Dependency table drift in AGENTS.md fixed (v0.12.3).~~ done at `359feb3`
16. ~~AGENTS.md records the retirement topology and the workflow-args trap.~~ done at `78354b2`
17. ~~Dependabot rebase requested on all three open PRs (#21, #22, #24).~~ done — rebase requested; the PRs were since renumbered into the current dependabot set
18. ~~Temp worktree and scratch dirs removed; `v5-scaffold` fast-forwarded to~~ done at `359feb3`
    ~~`master` so no stale divergent branch remains.~~

---

## 6. (b) PARTIALLY DONE

1. **v4 line hygiene** — root fixed; sub-module pseudo pins on the frozen branch **→ routed to ROADMAP Open Questions (owner decisions pending) section, the "**v4 frozen-branch hygiene:**" row**
   untouched (deliberate, but inconsistent).
2. ~~**v4 branch gates** — build/test/lint/fmt verified; `check-all`-equivalent~~ **NOT-DO — the frozen line never got the dep-table or guide-sync run; folded into the v4 frozen-branch hygiene question on ROADMAP.**
   ~~(dep tables, guide sync, tidy gate) never run on `release/v4`.~~
3. **Dependabot** — rebase requested, not yet observed/merged; PR #24 may still **→ routed to TODO_LIST Release v5.2.0 + lint v0.5.0 readiness and triage (harvested 2026-12-09 14-20 report) section, the "Settle the four dependabot PRs (#33 glamour 2.1.0, #26 spinner group, #37 root lipgloss + pflag, #36 website starlight)" row**
   conflict after the `pnpm-lock.yaml` rewrite.
4. ~~**Living docs** — AGENTS.md + CHANGELOG updated; `TODO_LIST.md`,~~ done at `d9fba25`
   ~~`FEATURES.md`, `ROADMAP.md` untouched.~~
5. ~~**pkg.go.dev** — not fetched/verified for `v4.3.1`; the deprecation banner was~~ done — pkg.go.dev renders v4.3.1 with the Deprecated banner and v5.1.0 per the 11-08 archived report
   ~~not visually confirmed.~~
6. ~~**Website** — merged v5 docs are live in git but not deployed (see §4.1).~~ done at `a66a97e`
7. ~~**CHANGELOG for internal fixes** — the `go.sum`, drift-guard, and sub-module~~ done — the 5.1.0 and 5.2.0 cuts fed and drained Unreleased; CHANGELOG records the guard and pre-tag work
   ~~sync work exists only in commit messages, not in `[Unreleased]`.~~

---

## 7. (c) NOT STARTED

1. ~~`v5.1.0` — `master` is **42 commits** past `v5.0.0` (Builder mutex,~~ done at `671c128`
   ~~`WithStrictPositionalArgs`/`WithArgsPassthrough`, doctor/glamour doc fixes).~~
   ~~Nothing is published for them yet.~~
2. ~~Website guard fix and redeploy.~~ done — guard rewritten at 870bc1b; CI deploys green since run 43086278951
3. ~~CI coverage for `release/*` branches (the root cause of §4.2).~~ done at `870bc1b`
4. ~~Any automated pre-tag gate (script or workflow dispatch).~~ done at `6a7d83d`
5. Branch policy cleanup: delete/keep `v5-scaffold`, decide `release/v2.10`. **→ routed to ROADMAP Open Questions (owner decisions pending) section, the "**Branch policy:**" row**
6. ~~Status-report archival per `.docs-gates.json` cadence (20 unarchived / 45~~ done — archive-by-gate decision D3 recorded in AGENTS.md and the archived corpus grew accordingly
   ~~days) — now 21 unarchived.~~
7. ~~`go vet` in the quality gate (not included in `check-all`).~~ done at `870bc1b`
8. ~~Health-check coverage for the two eager DI services (samber-linter reports~~ done — resolved by R8 — the samber/do sites are accepted in the BuildFlow baseline and doctor is the health surface
   ~~1/3 = 33 %, at baseline — no regression, no improvement).~~

---

## 8. (e) What we should improve (process lessons)

1. ~~**Read the workflow before tagging.** Every release check is frozen into the~~ done at `6a7d83d`
   ~~tag. A 30-second read of `release.yml` would have saved a permanent red tag.~~
2. ~~**Green CI must exist on the exact commit being tagged.** "Locally green" is~~ done at `870bc1b`
   ~~not the same claim. Release branches had no CI at all — fix the trigger, not~~
   ~~the discipline.~~
3. ~~**A dependency bump is not done until the whole workspace is tidied.** One~~ done — check-all tidies all modules and the smoke workflow runs tidy in CI
   ~~commit touched the root `go.mod` and left four `go.sum` lines missing plus~~
   ~~seven sub-modules stale. Gate this in CI, not in a reviewer's memory.~~
4. ~~**Generated artifacts and formatters must agree by contract.** The drift~~ done at `695a204`
   ~~guard now normalizes table spacing; that contract belongs in AGENTS.md.~~
5. ~~**Notice the pattern, not just the symptom.** Three earlier v4 tags had the~~ done — the pattern check is now a standing sanity grep in the pre-tag script
   ~~same red release run — the failure was visible in `gh run list` from the~~
   ~~start.~~
6. ~~**Do not trust "the branch is fine" when the branch runs no CI.** Local~~ done at `870bc1b`
   ~~gates covered code, not workflows.~~
7. ~~**Prefer one clean final tag.** A workflow bug cost us an extra tag~~ done — the pre-tag gate caught two real problems before a tag per the 17-42 report
   ~~(`v4.3.0` + `v4.3.1`) on a line where one tag should have been enough.~~
8. ~~**Close the loop on the website.** A red deploy is a user-facing regression;~~ done at `a66a97e`
   ~~it should have been in scope the moment the merge triggered it.~~

---

## 9. (f) Up to 50 next steps

1. ~~Fix `website.yml` import-path guard: `/v4` → `/v5`, and allow historical~~ done at `870bc1b`
   ~~`/v3` mentions inside `changelog.mdx` (or match only import statements).~~
2. ~~Re-run the Website workflow and confirm the docs site deploys.~~ done — deploy run 43086278951 green with site smoke 30/30 per the 20-43 report
3. ~~Add a `Website` status note to AGENTS.md once green.~~ done at `f5602ee`
4. ~~Add `release/**` (or "all branches") to `ci.yml` triggers so release~~ done at `870bc1b`
   ~~branches are validated before tagging.~~
5. ~~Add a `workflow_dispatch` dry-run path to `release.yml` that runs tests+lint~~ done at `870bc1b`
   ~~without creating a release.~~
6. ~~Add a repo script `scripts/pre-tag-check.sh` that reads the release workflow~~ done at `6a7d83d`
   ~~and runs `check-all`.~~
7. ~~Cut `v5.1.0` (Builder concurrency fix + strict positional args options).~~ done at `671c128`
8. ~~Write the `v5.1.0` CHANGELOG section from `v5.0.0..master` (42 commits).~~ done at `671c128`
9. ~~Add `[Unreleased]` entries for the internal fixes landed in this merge.~~ done at `671c128`
10. ~~Add a unit test for `normalizeTableSpacing` (aligned vs unaligned input).~~ done — the spacing normalizer has unit tests for idempotence and aligned vs unaligned input
11. ~~Consider comparing the generated block against a formatter-normalized~~ **NOT-DO — the guard still compares spacing-normalized output only; the formatter-normalized golden was never built — needs a row if wanted.**
    ~~golden instead of only spacing normalization.~~
12. Decide `v5-scaffold`'s fate (delete local+remote, or repurpose as **→ routed to ROADMAP Open Questions (owner decisions pending) section, the "**Branch policy:**" row**
    `next`).
13. Decide `release/v2.10`'s fate (retire v2 the same way?). **→ routed to ROADMAP Open Questions (owner decisions pending) section, the "**Branch policy:**" row**
14. ~~Prune `/tmp/fix-master` worktree metadata (confirm it is abandoned first).~~ **NOT-DO — the worktree metadata is still prunable today and abandonment was never confirmed by the owner.**
15. Re-check Dependabot PRs #21/#22/#24 after the rebase request; merge or close. **→ routed to TODO_LIST Release v5.2.0 + lint v0.5.0 readiness and triage (harvested 2026-12-09 14-20 report) section, the "Settle the four dependabot PRs (#33 glamour 2.1.0, #26 spinner group, #37 root lipgloss + pflag, #36 website starlight)" row**
16. Decide whether `v4`'s sub-module `go.mod` pseudo pins get a hygiene commit **→ routed to ROADMAP Open Questions (owner decisions pending) section, the "**v4 frozen-branch hygiene:**" row**
    on the frozen branch.
17. ~~Run the `check-all` equivalents (dep tables, guide sync) on `release/v4`.~~ **NOT-DO — never run on the frozen line; folded into the v4 frozen-branch hygiene question on ROADMAP.**
18. ~~Add a `golangci-lint` args guard: grep workflows for `args: run` in CI.~~ done at `6a7d83d`
19. ~~Audit every workflow for other duplicated-subcommand arguments.~~ done at `315ce04`
20. ~~Move the shared lint step into a reusable workflow to prevent divergence.~~ done at `315ce04`
21. ~~Fetch pkg.go.dev for `v4.3.1` and `v5.0.0`; verify the deprecation banner.~~ done — pkg.go.dev renders v4.3.1 with the Deprecated banner and v5.1.0 per the 11-08 archived report
22. ~~Update `TODO_LIST.md` with the items in this report.~~ done at `d9fba25`
23. ~~Update `FEATURES.md` to mark v4 as retired / v5 as current.~~ done at `13a728e`
24. ~~Update `ROADMAP.md` with v6 candidates (middleware signature unification).~~ done — the v6 middleware-signature unification sits in ROADMAP as the open v6 row
25. ~~Archive status reports per `.docs-gates.json` cadence (now 21 unarchived).~~ done — archive-by-gate decision D3 recorded in AGENTS.md and the archived corpus grew accordingly
26. ~~Add `go vet ./...` (and `go mod verify`) to `check-all`.~~ done at `870bc1b`
27. ~~Decide on the 31 `file-size-check` findings (split files or raise the limit~~ done at `5627ca0`
    ~~with rationale).~~
28. ~~Raise samber-linter health coverage above 33 % (config + registry services).~~ done — resolved by R8 — the samber/do sites are accepted in the BuildFlow baseline
29. ~~Add a health check or an explicit `allow` rationale for both eager services.~~ done — the allow rationale is recorded in the AGENTS.md baseline rule and doctor is the health surface
30. ~~Document the generated-doc vs formatter contract in AGENTS.md.~~ done at `695a204`
31. ~~Document the v4 retirement runbook (branch, final tag, deprecation, release~~ done at `56f3f46`
    ~~page) for future majors.~~
32. ~~Add branch protection for `master` (required checks: CI, Sub-module Smoke,~~ done — branch and tag protection rulesets are active per the 17-30 report
    ~~Website when applicable).~~
33. ~~Add tag protection (no force-update, no deletion) — the v4.3.0 lesson.~~ done — the same rulesets cover tags per the 17-30 report
34. ~~Consider `CHANGELOG`-driven release notes instead of~~ done — decided by action — generate_release_notes stayed and the decision is struck in ROADMAP Open Questions
    ~~`generate_release_notes`.~~
35. ~~Verify the `v4.3.1` release body reads correctly (auto-generated).~~ done — verified via gh today — the body is the compare link from v4.3.0 to v4.3.1 and reads fine
36. ~~Add an explicit "latest" policy: the newest supported major should be~~ **NOT-DO — no written policy exists; the outcome holds today since v5.1.0 is Latest while the newer lint tag is not; needs a row.**
    ~~marked Latest, not the newest tag.~~
37. ~~Add a README link to `release/v4` for historical v4 users.~~ done at `883d2e4`
38. ~~Consider a `docs/DEPRECATION_POLICY.md` covering majors and sub-modules.~~ done at `b3b043a`
39. ~~Check that the website's v4→v5 migration guide resolves after deploy.~~ done — the migration guide is a pinned smoke route and went 200 in the deploy check
40. ~~Add a website banner or page stating v4 is retired.~~ done at `ba6a7a8`
41. ~~Verify `cmdguard-lint` CG002 still fires on v4 imports after the merge~~ done — CurrentMajor is v5 and CG002 flags v1-v4 imports per the FEATURES row and the lint release notes
    ~~(the fleet baseline moved to v5).~~
42. ~~Re-run the fleet consumer check if any project still pins `/v4`.~~ done — the fleet re-pinned 27 repos to v5.1.0 with a 26/26 sweep clean per the 17-30 report
43. ~~Ensure `go.work.sum` is not accidentally committed (it is gitignored).~~ done — gitignored in .gitignore and nothing under that path is tracked
44. ~~Confirm no `.crush/shell-output` artifacts leak into git.~~ done — gitignored and git ls-files shows zero tracked artifacts
45. Re-run `git town` compatibility check (branch/trunk config unchanged). **→ routed to ROADMAP Deferred from 2026-07-18 Audit Closure section, the "Verify `git-town.toml` + `library-policy.yaml`" row**
46. Consider deleting the `release/v2.10` remote branch if v2 is fully retired. **→ routed to ROADMAP Open Questions (owner decisions pending) section, the "**Branch policy:**" row**
47. ~~Add a test that sub-module `go.mod` files are tidy (currently only manual).~~ done — check-all tidies every module dir and the smoke workflow runs tidy in CI
48. ~~Add a CI job that builds with `GOWORK=off` explicitly to mirror consumers.~~ done at `eb8586a`
49. ~~Re-verify the `v5.0.0` release notes claim "check-all green" (true at tag).~~ done — the 17-30 report re-verified the v5.0.0 pin through proxy fetch, compile and link
50. ~~Schedule the next status report / docs-gates harvest.~~ done — three same-day follow-up reports were delivered the same evening

---

## 10. (g) Questions I cannot answer myself

1. ~~**Cut `v5.1.0` now?** `master` carries 42 commits past `v5.0.0`, including a~~ done at `671c128`
   ~~data-race fix in `Builder` and two new public options. Publishing is~~
   ~~irreversible, so I will not tag without your word.~~
2. **Branch policy:** should `v5-scaffold` be deleted now that it equals **→ routed to ROADMAP Open Questions (owner decisions pending) section, the "**Branch policy:**" row**
   `master`, and is `release/v2.10` still maintained or should v2 be retired the
   same way v4 just was?
3. **Website scope:** fix only the stale `/v4` guard, or also add a v4 **→ routed to ROADMAP Open Questions (owner decisions pending) section, the "**Website scope:**" row**
   retirement notice / make v5 the single documented line on the site?

---

## Appendix A — Commands that define the end state

```bash
git log --oneline -1 master                 # 359feb3
git log --oneline -1 release/v4             # d887363
git tag --points-at release/v4              # v4.3.1
git describe --tags --always master         # lint/v0.3.0-41-g359feb3
gh run list --branch master --limit 2       # CI + Sub-module Smoke: success
nix run .#check-all                         # All checks passed!
```

## Appendix B — Known reds

| Check                                                                                                           | Since                 | Cause                                                                             | Owner action                      |
| --------------------------------------------------------------------------------------------------------------- | --------------------- | --------------------------------------------------------------------------------- | --------------------------------- |
| ~~Website (master)~~ done — guard rewritten at 870bc1b to require v5 and exempt historical pages; deploys green | ~~2026-11-08~~        | ~~hard-coded `/v4` guard trips on a historical `/v3` mention in `changelog.mdx`~~ | ~~fix guard, redeploy~~           |
| ~~Release for tag `v4.3.0`~~ done — immutable forever; superseded by the green v4.3.1 run                       | ~~2026-11-11 07:37Z~~ | ~~`golangci-lint run run ./...` (workflow `args`)~~                               | ~~none — superseded by `v4.3.1`~~ |
