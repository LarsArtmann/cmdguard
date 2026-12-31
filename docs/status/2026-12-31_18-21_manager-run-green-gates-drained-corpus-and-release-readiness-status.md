# Status: manager run "all todos + all open issues + release" — gates green, corpus drained, release not yet cut

**Date:** 2026-12-31 18:21 CET
**Session scope:** the owner order "get all todos in your list done and fix all open GitHub issues; when all CHANGELOG and website files are updated, release a new version" — executed in manager mode (z.ai subagents, one item per prompt, at most two at once) across the contexts of 2026-12-29 to 2026-12-31. This report covers the 2026-12-30 23:45 to 2026-12-31 18:21 stretch; the durable state lives in `/home/lars/.cache/crush-cmdguard/go2/LEDGER.md`.

**Scope line (what this report verified vs not):** Every ✅ claim below was re-run by me this stretch (gates, tests, builds, website checks) or names the command and log file it came from. Claims marked "agent-reported" were written by a subagent and are listed under (b) until I re-run the gate. Nothing here was taken from a subagent report without a re-run except where explicitly marked.

**HEAD at report time:** `37d4c31` (auto-commit daemon head, 2026-12-31 18:10). Local `master` is **74 commits ahead of `origin/master`, 0 behind** — nothing was pushed this stretch (the last origin CI run seen was `a1548ec`, 2026-12-30T18:36Z, red on the `dogfood` job only). Working tree clean.

**Open on GitHub:** issues #40 #42 #43 #44 #45 (all closed-by-code, close comments drafted, waiting for the tags). No open pull requests.

---

## a) FULLY DONE

1. ✅ **`nix run .#check-all` is fully green** (`GOWORK=off`, 9m27s, log `go2/check-all-4.log`: "All checks passed!", rc=0) over all nine modules: build, test with race, lint, format, tidy. Two real breakages were found and fixed on the way:
   - `flake.nix` samber-linter step ran on `pkg/cmdguard/v5/...` and reported `health-coverage: 0/0 = 0% (baseline: 33%)` since the split moved the DI registrations into `core/`; it now runs `cd core && samber-linter ./... --baseline ../.samber-linter-baseline.json` and reads `1/3 = 33% (baseline: 33%)` (commit `d1f1dc9`).
   - `AGENTS.md` and `FEATURES.md` dependency tables were stale after the 2026-12-29 dependency bump; synced to go.mod truth (pflag v1.1.0, fang v2.1.0, go-output v0.39.1, glamour v2.1.0, lipgloss v2.1.1, OpenTelemetry v1.48.0, go-finding/toolsdk v1.16.0, go-linter-sdk v0.6.1); `bash scripts/check-dep-tables.sh` → `check-dep-tables OK` (commit `92f9229`).
2. ✅ **Full BuildFlow run** (`GOWORK=off buildflow`, `go2/buildflow-full-2.log`): `228 success, 0 failed, 0 skipped`, exit 69 only for the documented warning families beyond the baseline. The workspace-mode run (`go2/buildflow-full-1.log`) had exactly one failing step (`test-race`: the JSON Lines test) — fixed under item 4. `vulnix` is a noop (`✔ vulnix 0ms`): the flake ships no package, so there is no store path to scan — this is the evidence the `2026-12-16_13-37` report's vulnix item needed.
3. ✅ **The JSON Lines split brain is fixed at the root.** `TestOutputResult_TableOnlyFormats_RejectAnyData/jsonl` was red in every workspace-mode run and green under `GOWORK=off`: go-output's `serialization` module registers an arbitrary-data renderer for `jsonl` since v0.39.0, the sibling `go-output` checkout in the untracked `go.work` has it, cmdguard's root go.mod resolves `v0.38.7` through `samber-do-auditlog`, and `go mod tidy` reverts any attempt to pin the sub-module. `pkg/cmdguard/v5/output_test.go` now probes `output.RegisteredUnknownFormats()` (`TestOutputResult_AnyData_JSONL` pins both sides); docs state the version-dependent truth (`output.go` comment, `AGENTS.md` "A go-output root bump does not move its sub-modules", `guides/rich-output.mdx`). Verified in both modes: workspace-mode root `go test -race` green (`go2/verify-jsonl.log`), `GOWORK=off` green inside check-all.
4. ✅ **New tests** (`core/cli_output_reuse_test.go`, commit `e9728aa`): `TestOutputFlagAcrossRepeatedExecutes` (four runs on one CLI: yaml → default json → `-o table` → default again) and `TestOutputFlagInvalidValueJSONEnvelope` (`ErrUnsupportedFormat` + envelope `error_code == "unsupported_format"`); closes the open test gap of the 2026-11-02_08-40 report.
5. ✅ **Website and skill truth pass.** `guides/lint.mdx` lists all eleven rules (CG010–CG012 marked "since lint v0.5.0", suppression stacking, exit codes); `api-reference.mdx` dates `ExecuteToExit`, `ExecuteWithArgsToExit` and `WithExitCodePolicy` as "(since v5.2.0)" and the lint cell says "CG001-CG012"; `guides/sub-modules.mdx` carries the three new rule rows plus a link to the lint guide; `.agents/skills/cmdguard/SKILL.md` carries a compiled wiring example for `glamour`, `prompts`, `spinner` and `telemetry` (compiled and vetted in `go2/scratch/skillwiring`, fan-out guard `OK: 59 skill symlink(s)`, commit `da56077`). Re-verified after the last edit (`go2/verify-jsonl.log`): `check-guide-sync` OK (71 fragments, 15 programs), `pnpm build` 29 pages, `lint:md` 0 issues, `check-website-links` OK.
6. ✅ **Four status reports drained and archived by the ritual** (annotate → gates green → `git mv` → manifest → README table): `2026-11-11_08-24` (68 done / 7 routed / 23 NOT-DO), `2026-11-11_09-14` (82 + 34 rows done / 11 routed / 5 NOT-DO), `2026-11-11_17-30` (74 / 10 / 29), `2026-11-11_20-43` (55 / 15). Live reports went from 19 to 15 (limit 23).
7. ✅ **Near-bar blockers for the CHANGELOG pre-flight cleared:** 17 report items that would flip on the release bullet lines carry evidence-backed verdicts (hashes verified as ancestors of HEAD, CI reads, tool facts), plus 5 marginal items this very hour whose only distinctive tokens my new TODO and ROADMAP lines would have genericized (`2026-12-07_22-39` #10, `2026-12-16_03-05` #18, `archived/2026-10-10_02-01` §f #6, `archived/2026-11-02_03-07` #24, `archived/2026-11-11_14-57` #42). `docs-gates annotate .` → `133 file(s), 4369 struck item(s), 0 finding(s)` CLEAN (one INFO line in `archived/2026-11-08_08-32:68`, pre-existing, not a failure).
8. ✅ **114 doubled verdict prefixes normalized** (`done — "done at …"` written by earlier drain agents) in four files by regex, plus my own first 13; hash verdicts normalized to `done at \`<hash>\``.
9. ✅ **SEC1 read-only fleet scan done:** 23 of 302 fleet repositories reference service-account material in workflows (cmdguard is the only one on WIF). List in `go2/sec1-audit.txt`.
10. ✅ **Close comments for #40 #42 #43 #44 #45 drafted and fact-checked** (`docs/drafts/2026-12-31_issue-close-comments-v520.md`): signatures, test names and the guide anchor verified against the tree.
11. ✅ **CHANGELOG batch assembled** (`go2/scratch/changelog_batch.py`, `--print`/`--apply`, not applied): root, core, lint, four sub-modules, README; 93 candidate lines after adding this stretch's five bullets.
12. ✅ **Housekeeping:** the stale `/tmp/fix-master` worktree entry (commit `71f7ecf`, an ancestor of master, directory gone) is pruned; `git worktree list` shows the main checkout only.

---

## b) PARTIALLY DONE

1. 🟡 **TODO and ROADMAP additions are written but not landed.** CI5 (samber-linter CI leg), L7 (trace Builder-API handlers for CG011/CG012), SA16 (re-run `art-dupl --semantic` after the split), SA17 (drop the inert `GOEXPERIMENT=jsonv2` setting); ROADMAP Open Questions 3 and 4 struck with evidence, 10 (launch video) and 11 (lint distribution shape) added. The first `docs-freshness --pre-flight` run was UNSAFE (5 would-drift items) and the tool refuses to judge lines already on disk, so the edits sit in `go2/TODO_LIST.after.md` and `go2/ROADMAP.after.md`; the five items are now verdicted, the pre-flight re-run and the re-apply are the next step.
2. 🟡 **`2026-11-11_17-42` is drained (agent-reported 86/86: 63 done / 5 routed / 18 NOT-DO) but not verified by me and not archived.** It is the one report that keeps `docs-gates cadence` red (50 days old). The ritual (gates → `git mv` → manifest → README) is pending.
3. 🟡 **`2026-12-08_23-47` is drained (agent-reported 45 done / 5 routed / 5 NOT-DO), not re-verified by me.** Not overdue (23 days); it may stay live.
4. 🟡 **The docs battery is green except `cadence`:** `docs-gates run .` (`go2/battery-0245.log`) fails only on `cadence` (17-42). After the 17-42 archive the battery should be green and the `dogfood` CI job should go green on the next push. audit-all: 82 unharvested against the pin 93.
5. 🟡 **Release not cut.** Order: land the TODO/ROADMAP additions → CHANGELOG batch through the pre-flight and `--apply` → `website/src/content/docs/changelog.mdx` → strike and purge the done TODO rows → full gates (`GOWORK=off nix run .#check-all`, `nix flake check`, website suite, `scripts/pre-tag-check.sh v5.2.0`) → tag `core/v0.1.0` → tag `v5.2.0` → `lint/v0.5.0` → GitHub Releases → close the five issues → `scripts/fleet-bump.sh v5.2.0`.
6. 🟡 **The "needs a TODO row or owner decision" lists of the drains are triaged only in part:** L7, CI5, SA16, SA17 and ROADMAP 10/11 are written; the rest (banner href to the v4.3.1 page, smoke banner assertion, lint `--explain`, fleet-wide `cmdguard/v4` string audit, check-all caching, a report-even-if-interrupted prompt rule, an AGENTS.md size discipline) are recorded in the drain verdicts as NOT-DO or open prose without a row.

---

## c) NOT STARTED

1. ⬜ Push of local `master` (74 commits ahead; the release needs the CI evidence a push produces).
2. ⬜ The release itself: `core/v0.1.0`, `v5.2.0`, `lint/v0.5.0` tags, GitHub Release pages, closing #40 #42 #43 #44 #45 with the drafted comments, `scripts/fleet-bump.sh v5.2.0`.
3. ⬜ Applying the CHANGELOG batch to `CHANGELOG.md`, `core/CHANGELOG.md`, `lint/CHANGELOG.md`, the four sub-module changelogs and the README version line; the website `changelog.mdx` entry.
4. ⬜ TODO strike and purge ritual for the done rows (F8, W2, W6, W9, W10, W11, C2, R1–R4, R8–R12, CI1–CI4, SA15 after the tag).
5. ⬜ Draining `2026-12-07_22-39` (agent-reported 37 bare items) and lowering `audit_max` from 93 to the residual.
6. ⬜ Writing the SEC1 audit up as `docs/reviews/2026-12-31_fleet-cloud-key-ci-audit.md`.
7. ⬜ A workspace-mode full BuildFlow re-run to confirm the jsonl fix turned that run green too (the workspace-mode root tests are green; the full pipeline was not re-run).

---

## d) TOTALLY FUCKED UP

1. ❌ **Five subagent deaths on one day.** The z.ai 5-hour cap hit twice (resets 02:24 and 12:42 CET), the local provider proxy was down for hours (`dial tcp 127.0.0.1:8107: connection refused`), and one agent died on "step limit" because my prompt told it the reports live under `docs/status/ (not archived/)` while 6 of its 12 files sat under `docs/status/archived/`. Lesson: exact absolute paths per file, never a directory hint.
2. ❌ **I wrote the TODO and ROADMAP edits before running the pre-flight.** The tool refuses to judge lines already on disk ("flip hides as SAFE"); I had to restore the files and redo it. The documented ritual says pre-flight FIRST.
3. ❌ **`go get` for eleven go-output sub-modules before understanding the module graph.** `go mod tidy` reverted it; one wasted cycle and a go.mod/go.sum round trip that the daemon swept into commits.
4. ❌ **My AGENTS.md gotcha bullet tripped the annotate gate** (`F/spacing` at `AGENTS.md:395`: a backtick-closing code span followed directly by a letter). Caught by a sibling agent's gate run, fixed within minutes, but the repo-wide gate was FAIL for about an hour.
5. ❌ **The verdict prefix trap.** The annotate tool always writes `done — "<verdict>"`, so my hash verdicts landed as `done — "done at …"`; 114 older lines from previous agents had the same doubling. Normalized by regex; a helper script should exist instead of hand normalization.
6. ❌ **Two check-all runs before the green one were red for three different reasons** (workspace-mode jsonl, samber-linter on the wrapper package, stale dependency tables) under a machine load of 23–170 — a 22-second cached run, a 26-minute run, then the 9m27s green. The samber-linter break had sat on `master` since the 2026-12-16 split for every host that has the tool on PATH.
7. ❌ **The session context overflowed twice**; each restart cost roughly an hour of re-orientation that the LEDGER and the checkpoint only partly saved.

---

## e) WHAT WE SHOULD IMPROVE

1. **A `go2/scratch/land.py` helper for living-doc edits:** write-after-judge in one command (restore → pre-flight → apply → `dprint fmt` → `--land-parity`), so the pre-flight-first rule is mechanical.
2. **A verdict normalizer** (strip doubled done-wrappers, rewrite hash verdicts to the canonical done-at-hash form) as a script in `go2/scratch/`, run after every annotate call.
3. **An AGENTS.md decision line:** "Pre-flight before writing; the tool refuses a tree that already carries the candidate lines."
4. **CI leg for samber-linter** (CI5): the health-coverage ratchet currently depends on a host PATH.
5. **Subagent prompt rules:** absolute paths per file, "skip items already struck", batch size ≤ 12 files, and a "report even if interrupted" closing rule.
6. **Provider capacity:** the z.ai cap makes manager mode run in two-hour bursts; the work that needs no agent (gates, changelog, ritual) should always be queued first for the solo windows.
7. **The untracked `go.work` carries another session's sibling `use` lines** (go-output + 13 sub-modules), which made workspace-mode runs differ from `GOWORK=off`/CI for two weeks. The registry-probing test removed the symptom; the split itself remains and will bite the next registry-dependent assertion.
8. **AGENTS.md is 548 lines** (was 512 at the 2026-12-08 report): every gotcha added needs one removed or merged (D13 says trims come from prose).

---

## f) NEXT 50 (most are the release cluster; HARVEST with routing rigor)

**Living-doc landing (next 30 minutes):**

1. Re-run `docs-freshness . --pre-flight` on the saved TODO and ROADMAP additions (the five would-drift items now carry verdicts), apply them, `dprint fmt`, confirm `--land-parity`: CI5, L7, SA16, SA17, ROADMAP 3/4/10/11 **→ routed to TODO_LIST Drain backlog section, the "Drain the `audit_max` pin: give every remaining unresolved report item an evidence-backed verdict" row**
2. Verify the `2026-11-11_17-42` drain with the annotate gates, then archive it by the ritual; this turns `cadence` and the `dogfood` CI job green **→ routed to TODO_LIST Drain backlog section, the "Drain the `audit_max` pin: give every remaining unresolved report item an evidence-backed verdict" row**
3. Drain `2026-12-07_22-39` (37 bare items) with one agent prompt, then lower `audit_max` to the residual **→ routed to TODO_LIST Drain backlog section, the "Drain the `audit_max` pin: give every remaining unresolved report item an evidence-backed verdict" row**
4. Re-run `PERFORMANCE.md` benchmarks on a quiet machine once the load drops below 30 **→ routed to TODO_LIST Drain backlog section, the "`PERFORMANCE.md` freshness pass post-v5: re-run the benchmarks on a quiet machine" row**

**CHANGELOG and website:**

5. Pre-flight the 93-line CHANGELOG batch, `--apply`, re-run the battery **→ routed to TODO_LIST Release v5.2.0 + lint v0.5.0 readiness and triage section, the "Cut `## [5.2.0]` in the root `CHANGELOG.md`" row**
6. Add the v5.2.0 section to `website/src/content/docs/changelog.mdx` **→ routed to TODO_LIST Release v5.2.0 + lint v0.5.0 readiness and triage section, the "`website/src/content/docs/changelog.mdx`: carry the newer release notes after each cut" row**
7. Final SKILL.md and contributor-guide pass over the v5.2.0 surface **→ routed to TODO_LIST Release v5.2.0 + lint v0.5.0 readiness and triage section, the "Sync the consumer skill and the contributor guide with the v5.2.0 surface" row**

**TODO strike and purge:**

8. Strike and purge the done rows in one commit: F8, W2, W6, W9, W10, W11, C2, R4, R8, R9, R10, R11 **→ routed to TODO_LIST Drain backlog section, the "Drain the `audit_max` pin: give every remaining unresolved report item an evidence-backed verdict" row**
9. Decide W5 (hreflang), W12 (Lighthouse budget) and W13 (link-target titles): do, or strike as won't **→ routed to TODO_LIST Website Follow-ups section, the "Settle the `hreflang`/locale question" row**
10. Decide W8 (launch video) — now also ROADMAP Open Question 10 **→ routed to TODO_LIST Website Follow-ups section, the "Produce the HyperFrames launch video and embed it above the fold" row**

**Release:**

11. Full gate run before tagging: `GOWORK=off nix run .#check-all`, `nix flake check`, website suite, `scripts/pre-tag-check.sh v5.2.0` **→ routed to TODO_LIST Release v5.2.0 + lint v0.5.0 readiness and triage section, the "Cut `## [5.2.0]` in the root `CHANGELOG.md`" row**
12. Tag `core/v0.1.0` first (date its CHANGELOG section) **→ routed to TODO_LIST Core Module Split Release Prep section, the "Tag `core v0.1.0` BEFORE the root's next publish" row**
13. Run the website guide sync over the split once more after the tag **→ routed to TODO_LIST Core Module Split Release Prep section, the "Run the website guide sync over the split (two-profile section)" row**
14. Tag `v5.2.0` and confirm the Release workflow **→ routed to TODO_LIST Release v5.2.0 + lint v0.5.0 readiness and triage section, the "Cut `## [5.2.0]` in the root `CHANGELOG.md`" row**
15. Put `lint/go.mod` into release shape and tag `lint/v0.5.0` **→ routed to TODO_LIST Release v5.2.0 + lint v0.5.0 readiness and triage section, the "Cut `[0.5.0]` in `lint/CHANGELOG.md` and tag `lint/v0.5.0`" row**
16. Publish the GitHub Release pages (including the missing `lint/v0.4.0`) **→ routed to TODO_LIST Release v5.2.0 + lint v0.5.0 readiness and triage section, the "Publish release notes as GitHub Releases" row**
17. Close #40 #42 #43 #44 #45 with the drafted comments **→ routed to TODO_LIST Release v5.2.0 + lint v0.5.0 readiness and triage section, the "Publish release notes as GitHub Releases" row**
18. Run `scripts/fleet-bump.sh v5.2.0` and refresh the stale v5.1.0 wording **→ routed to TODO_LIST Release v5.2.0 + lint v0.5.0 readiness and triage section, the "After the tag: run `scripts/fleet-bump.sh v5.2.0`" row**
19. Bump the BuildFlow cmdguard-lint provider pin once `lint/v0.5.0` is on the proxy **→ routed to TODO_LIST Session follow-ups section, the "BuildFlow: bump the cmdguard-lint provider pin past `v0.3.0`" row**
20. Confirm pkg.go.dev renders the `pkg/testutil` godoc after the tag **→ routed to TODO_LIST Quality-gate findings ledger section, the "After the next root tag: confirm pkg.go.dev renders the testutil godoc" row**

**Cross-repo session follow-ups:**

21. pingen-spike docs-gates red **→ routed to TODO_LIST Session follow-ups section, the "pingen-spike: fix its docs-gates red" row**
22. crm catalog test red on master **→ routed to TODO_LIST Session follow-ups section, the "crm: `TestCatalogCoversEveryRegisteredCommand` is red on master" row**
23. docs-gates `safe-strike.sh` hardening **→ routed to TODO_LIST Session follow-ups section, the "docs-gates: harden `safe-strike.sh`" row**
24. nsfw-classifier BuildFlow step **→ routed to TODO_LIST Session follow-ups section, the "nsfw-classifier: name and fix the BuildFlow step that fails there" row**
25. Pristine-help double-styling guard **→ routed to TODO_LIST Session follow-ups section, the "Pristine-help: guard the live cobra help fields against double-styling" row**

**Larger tracks:**

26. Write the SEC1 fleet audit review (23 repositories with service-account material in CI) **→ routed to TODO_LIST Harvested section, the "Audit the fleet repos for long-lived cloud keys in CI and apply the WIF playbook where found" row**
27. Apply the WIF playbook repository by repository **→ routed to TODO_LIST Harvested section, the "Audit the fleet repos for long-lived cloud keys in CI and apply the WIF playbook where found" row**
28. cmdguard-lint as a golangci-lint module plugin spike **→ routed to TODO_LIST Lint Sub-Module section, the "golangci-lint module-plugin distribution layer" row**

---

## g) QUESTIONS I CANNOT FIGURE OUT MYSELF

1. **Provider for the remaining agent work:** the z.ai five-hour cap killed agents twice today and the local proxy was down for hours. May I move subagents to another provider for the drain and release work, or do I stay on z.ai and accept the two-hour bursts?
2. **Pushing master:** local `master` is 74 commits ahead of `origin/master` and the daemon has not pushed since 2026-12-30 18:36Z. Do you want me to push `master` myself before tagging (the release gates need the CI evidence a push produces), or is pushing reserved for the daemon?
3. **SEC1 rollout:** 23 fleet repositories still deploy with long-lived Firebase service-account keys (list in `go2/sec1-audit.txt`). Rolling WIF out across them needs a service account and a custom role per project — is that mine to apply, or yours?
