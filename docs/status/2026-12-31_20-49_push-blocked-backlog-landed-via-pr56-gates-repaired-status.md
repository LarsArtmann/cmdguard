# Status: Push-Blocked Master Backlog Landed via PR #56, Gates Repaired, Master Realigned

**Date:** 2026-12-31 20:49 CET
**Session scope:** the owner's `git sync` rejection (`remote: 6 of 6 required status checks are expected`, push declined) and the FIX directive. One session: diagnose the rejection, repair every gate it exposed, land the 75-commit auto-commit-daemon backlog through a pull request, and realign local master. Everything below was re-run or read from the tools this session; nothing is agent-reported.

**HEAD at report time:** `f0cbb64` (PR #56 squash, "Land the blocked master backlog: JSONL fix, gates repair, docs drain (#56)"). Local `master` == `origin/master`, working tree clean except this report file (the daemon will commit it; it rides the next flush). Origin moved `a1548ec → f0cbb64`; the squash carries 78 commits of content: the 75-commit backlog, 3 mid-session daemon commits, and the 2 session commits (`acdde84` docs ritual, `2f41d1a` domutils override).

---

## a) FULLY DONE

1. ✅ **Rejection fully diagnosed.** `gh api repos/LarsArtmann/cmdguard/rulesets/27045498`: `master-protection`, enforcement active, rules `deletion` + `non_fast_forward` + `required_status_checks`, target `~DEFAULT_BRANCH`, **`bypass_actors` empty** — no actor (admins included) can push master without the six checks passing on that exact commit. The AGENTS.md "direct pushes are not gated" note was factually wrong; replaced in `f0cbb64` with the verified rule plus the PR-based flush procedure. (Second ruleset: `tag-protection` 27045499, tags only — not involved.)
2. ✅ **The 75-commit backlog landed via PR #56**, squash-merged at `f0cbb64`. Content: the JSON Lines any-data split-brain fix (`TestOutputResult_AnyData_JSONL` probing the go-output registry), the `flake.nix` samber-linter step moved to `core/`, new repeated-Execute output reuse tests (`core/cli_output_reuse_test.go`), dependency-table sync, website guides + consumer SKILL.md truth pass, four reports archived, corpus drain, and the 2026-12-31_18-21 status report itself.
3. ✅ **All 18 PR checks SUCCESS** (verified post-merge via `statusCheckRollup`): `test (1.27)`, `lint / lint`, `nix-check`, `gowork-off`, `branded-ID gate`, `dogfood` all pass — this also confirms the 18-21 report's b4 prediction that dogfood goes green once 17-42 is archived.
4. ✅ **docs-gates battery 10/10 green locally before the merge**: freshness, audit-all (82 against the pin 93), annotate (0 findings), routing, cadence, stub, citations, stamps, vocabulary, agents.
5. ✅ **Annotate gate repaired — root cause found.** The 2026-12-31_18-21 report carried two `F/spacing: space stripped around inline code` findings. Line 61: a code span directly followed by a letter (removed the literal). Line 71: the invalid escaped-backtick span (`` `done at \`<hash>\`` ``) — per the 2026-12-08 AGENTS.md lesson dprint pairs the backticks shifted by one and strips the space around every later code span on that line, i.e. **the formatter was re-creating the exact defect the gate flagged**; the hook diff proved it (my fixed space was re-removed by `dprint-format:repair` inside the pre-commit lane). The line was rewritten span-free and is stable under `dprint check`.
6. ✅ **Cadence gate repaired.** The drained 2026-11-11_17-42 report (86/86 verdicted, annotation gates clean) archived: `> **Live remainder:**` banner naming its living rows (SU9, SU11–SU14, Website W6, ROADMAP Open Questions), `git mv` to `docs/status/archived/`, manifest row + "2026-12-31 archive batch" section in `archived/README.md`. Live reports 15 (limit 23); oldest now 2026-11-20_12-29.
7. ✅ **pnpm-audit commit blocker cleared.** `domutils@3.2.2` (via css-select@6 ← svgo@4.1.0 ← astro@7.5.3) sits in two error-severity advisories patched in ≥4.0.3 — these findings made the BuildFlow pre-commit findings gate refuse EVERY commit (error severity, and pre-commit auto-enables `--fix`, which ignores baseline accepts). Override `domutils: ^4.0.3` added to `website/pnpm-workspace.yaml` (the pnpm-v11-blessed location — the package.json `pnpm.overrides` form is ignored), resolved to 4.1.2. Verified: `pnpm build` 29 pages OK, `astro check` 0 errors, `pnpm audit --prod` 0 high (5 moderate remain).
8. ✅ **Master realigned and cleaned.** `git reset --mixed origin/master`, residue stashed (`stash@{0}`, labeled), stale branch `chore/land-blocked-master-backlog` deleted (tip `2f41d1a`; recoverable via `git fetch origin pull/56/head`), git-town runstate cleared (`git town status reset`), `git town status` clean, `git status` clean on `## master...origin/master`.

## b) PARTIALLY DONE

1. 🟡 **Merge-method and auto-merge decisions are mine, not pinned.** PR #56 merged by squash (78 commit messages were all "chore: auto-commit"), and repo-wide auto-merge is disabled — I used a polling watcher instead of flipping the setting (owner decision). Neither the squash preference nor the flush procedure beyond the AGENTS.md note is mechanized.
2. 🟡 **The lockfile churn of `2f41d1a` verified behaviorally only** (build + astro check + audit): `pnpm-lock.yaml` moved 55 lines and I did not diff it semantically for unrelated re-resolutions (the earlier no-op `pnpm update domutils` attempt also re-resolved 500+ packages in place).

## c) NOT STARTED

1. ⬜ **The v5.2.0 release cutover is now UNBLOCKED** (the 18-21 report's c2–c4 + b5): CHANGELOG batch apply → website changelog → TODO strike/purge ritual → full gates → tags `core/v0.1.0`, `v5.2.0`, `lint/v0.5.0` → GitHub Releases → close #40 #42–#45 with the drafted comments → `scripts/fleet-bump.sh v5.2.0`.
2. ⬜ TODO/ROADMAP additions landing (18-21 b1: `docs-freshness --pre-flight` first, then re-apply `go2/TODO_LIST.after.md` + `go2/ROADMAP.after.md`).
3. ⬜ Next cadence pressure: 2026-11-20_12-29 breaches the 45-day age limit on ~2027-01-04 — drain + archive it before dogfood flips red again.
4. ⬜ Drain 2026-12-07_22-39 (37 bare items) and ratchet `audit_max` 93 → residual.
5. ⬜ SEC1 fleet audit write-up (18-21 c6).
6. ⬜ AGENTS.md gotcha additions from this session (see e1–e3) and mechanization of the flush loop.

## d) TOTALLY FUCKED UP

1. ❌ **Missed the documented root cause on the first pass.** The 2026-12-08 AGENTS.md lesson DESCRIBES the exact mechanism (escaped backticks → shifted pairing → stripped spaces) for line 71, and I had the lesson in context; I still burned a commit cycle on a plain-space fix that dprint immediately reverted inside the hook's `--fix` pass. Two refused commits where one informed edit would have done.
2. ❌ **Untested assumption about the checker.** I wrapped the line-61 example in a double-backtick span because that satisfies DPRINT — but never tested whether the ANNOTATE checker parses double-backtick spans the same way. It does not (still `F/spacing`). The checker and the formatter disagree about markdown span syntax, and I discovered that empirically at commit-refusal time instead of with a 1-second `docs-gates annotate` probe — and then reproduced the same flag inside this very report while documenting the lesson.
3. ❌ **Chose the branch-switch realignment path my own note warns about.** `git switch master` (still at the old 75-ahead head) materialized the stale pre-fix tree into the working tree, and the auto-commit daemon swept the REVERSED fix-delta onto master as four commits within minutes. The AGENTS.md procedure I wrote earlier the same session lists `git branch -f master origin/master` from the branch — the path that never touches the worktree — as the first option. I used the second option and hit every downstream trap: the sweep, a blocked `git restore` (the git-guard hook, which I should have anticipated), and an extra cycle to unwind. Cost: 4 orphaned daemon commits (reflog-only) and a stash of worthless residue.
4. ❌ **No pre-flight of the full commit gate.** I checked docs-gates early but never ran the BuildFlow pre-commit lane (or the two findings-gate steps it fails on) before editing — pnpm-audit's error findings surfaced only at the first commit refusal, after the manifest and mv work was already staged.
5. ❌ **Accepted a green merge without reading the full check list.** The merge succeeded within minutes and my checks snapshot was `head -12`-truncated exactly where `test (1.27)` would have been; I flagged the worry mentally, then resolved it only after the merge (all 18 checks SUCCESS — benign, but the observation should have preceded the merge, not followed it).

## e) WHAT WE SHOULD IMPROVE

1. **Record the span-parser divergence:** annotate's checker and dprint disagree on double-backtick spans; the only shape BOTH accept is no risky span at all (plain prose, or a double-backtick span with no adjacent non-space inside — line 61's shape failed). One AGENTS.md line would have saved two cycles.
2. **Mechanize the flush loop** (`scripts/flush-master-backlog.sh` or a git-town alias): branch from master → push → PR → merge on green → `git branch -f master origin/master` FROM THE BRANCH (never switch first) → delete branch → `git town status reset`. Today's manual dance hit every trap once.
3. **Daemon awareness of the push wall:** the daemon keeps committing to a local master that cannot push; without mechanization every daemon burst recreates today's situation (see g2 for the owner decision).
4. **Pre-flight the findings gates** (`buildflow -s pnpm-audit`, `-s docs-gates`) the way doc edits pre-flight `docs-freshness` — gate failures should surface before the first refusal, not at it.
5. **Read the FULL check list** (`gh pr checks` untruncated) before declaring a merge understood; `head -12` cut the list exactly where the informative check sat.

## f) NEXT (up to 50, in impact order within what this session surfaced)

1. Cut the v5.2.0 release (c1 above) — the biggest unblocked chunk; the push was its listed blocker.
2. Drain + archive 2026-11-20_12-29 before 2027-01-04 (dogfood goes red otherwise).
3. Land the TODO/ROADMAP additions via the pre-flight ritual (18-21 b1).
4. Drain 2026-12-07_22-39; ratchet `audit_max` 93 → residual.
5. Write the SEC1 review doc (the fleet cloud-keys CI audit). **→ tracked in TODO_LIST SEC1 ("Audit the fleet repos for long-lived cloud keys in CI and apply the WIF playbook where found")**
6. Script the flush loop (e2) and delete the stash@{0} residue afterwards. <!-- fresh:skip: session mechanics owned by e2/c6 of this report, needs no TODO row -->
9. Decide the daemon strategy (g2). <!-- fresh:skip: owner question, asked in g2 -->
7. AGENTS.md: add e1 (span-parser divergence), the switch-then-sweep trap (d3), and the git-guard `git restore` block (stash is the recoverable path) — then trim prose per D13 (the file crossed 548 lines and this session added to it).
8. Decide + enable repo auto-merge (g1).
9. Decide the daemon strategy (g2). <!-- fresh:skip: owner question, asked in g2 -->
10. Pin the canonical merge method for flush PRs (g3).
11. Diff the pnpm-lock.yaml churn of squash commit 2f41d1a semantically for unrelated re-resolutions. <!-- fresh:skip: one-command hygiene task from b2, re-checked before the release gates -->
12. Remove the domutils override when svgo/astro ship css-select@7 (domutils ^4) natively — a range-violating pin with a removal condition that should live in a TODO row.
13. Remaining pnpm-audit moderates (KaTeX, css-what, postcss-selector-parser, node-semver): bump as patched versions enter the ranges.
14. Annotate the 18-21 report's c1 (push) with the PR #56 outcome — young file, gates don't demand it, but the item is resolved.
15. Confirm the local docs-gates binary version matches the CI `go run @v0.6.0` pin (one command; a split makes CI/local judge the corpus differently).
16. Re-run `git sync` on master once to prove the flow is healthy again end-to-end.
17. Investigate the `DontMergeMeYet` check seen on PR #56 (pass, 0s, "Ready to merge") — what sets it, and should it be in the required set?
18. Sweep stash@{1} "Git Town WIP" (pre-existing, unexamined). <!-- fresh:skip: stash hygiene note, recoverable content already superseded -->
19. After the release tags: close #40 #42–#45 with the drafted comments in `docs/drafts/2026-12-31_issue-close-comments-v520.md`.
20. Fleet bump `scripts/fleet-bump.sh v5.2.0` after the tags.

## g) QUESTIONS FOR THE OWNER

1. **Auto-merge:** may I enable repo-wide auto-merge (`allow_auto_merge`) so flush PRs self-merge when the required checks pass? (I merged #56 with a polling watcher because the setting is off and it is a repo setting, not mine to flip.)
2. **Daemon strategy under the push wall:** (a) keep the daemon committing to local master and flush via scripted PRs, (b) repoint the daemon at a side branch/worktree collected by a human PR, or (c) add a bypass actor to the master-protection ruleset for a dedicated pusher identity (an IAM change on the ruleset)?
3. **Merge method:** is squash the canonical method for backlog-flush PRs (I chose it because 78 commit messages were "chore: auto-commit N file(s)"), and should AGENTS.md pin it so the next flush does not have to decide?
