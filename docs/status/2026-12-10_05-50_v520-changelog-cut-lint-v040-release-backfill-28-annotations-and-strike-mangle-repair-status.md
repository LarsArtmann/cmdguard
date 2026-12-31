# Status: v5.2.0 changelog cut, lint/v0.4.0 release backfill, 28 cross-repo annotations, and a strike mangle repaired (2026-12-10 05:50)

**Created:** 2026-12-10 05:50 CET · Crush (`glm-5.4`) session in manager mode under the plan
`docs/planning/2026-12-09_16-44_pareto-ship-v520-fleet-truth-and-backlog-zero.md` (28 tasks) ·
describes `git rev-parse --short HEAD` = `8a002e6` (tree clean at 05:39; this report is the
uncommitted edit of this pass).

**Updated:** 2026-12-10 06:05 CET, same session, after the first draft. The first draft left the
docs battery at 7/10: this report was the 24th unarchived report (cadence FAIL), its §f item 16
had no row to bind to (freshness FAIL), and the audit-all residual was 96 against a pin of 95.
The ritual that followed: all 19 ledger rows of the 2026-11-21_23-10 report carry inline verdicts
(eight done with evidence, one won't-implement, ten routed) and the file moved to
`docs/status/archived/` with its live-remainder banner; five TODO rows and one ROADMAP question
were harvested through the pre-flight, land, parity cycle (SU49 crm catalog gap, SU50 BuildFlow
lint pin, SU51 safe-strike hardening, SU52 nsfw BuildFlow step, SU53 pristine-help terminal guard,
ROADMAP Open Questions 8); `audit_max` moved from 95 to the measured residual 94. Section (d) 2
was corrected in the same pass: the `~~~~` shape was a second strike over already-struck lines,
not a formatter pass. Battery after the ritual: 10/10 PASS. Open TODO rows are now 44 (39 + 5).

**Scope line.** VERIFIED in this session, all from fresh command output: the repo state at
23:54 on 2026-12-09 (`git status` clean, `HEAD` = `4afc7e7`, `origin/master` = `37d01a2`, CI and
Sub-module Smoke Tests `success` on `37d01a2`, run `48403305005`); the v5.2.0 changelog cut
(`docs-gates freshness . --pre-flight` SAFE on the third wording, 24 candidate lines over 108
reports, log `~/.cache/crush-cmdguard/release/m2-preflight3.log`; `--land-parity` OK, 24 lines;
`dprint check CHANGELOG.md` exit 0; `docs-gates run .` 10/10 PASS under the system binary and
under `go run github.com/Artmann-Technologies/docs-gates/cmd/docs-gates@v0.6.0 run .`; daemon
commit `5f17deb`); the API facts behind the three new changelog bullets (read in
`pkg/cmdguard/v5/errors_exit_policy.go`, `cli.go:791` and `cli.go:802`, `pkg/testutil/*.go`,
`docs/EXIT_CODES.md`); the lint/v0.4.0 backfill (`gh release create lint/v0.4.0 --verify-tag
--latest=false`, tag commit `ff6913d`, page
<https://github.com/LarsArtmann/cmdguard/releases/tag/lint/v0.4.0>); the CV golden tests (five
passing runs of `go test ./internal/render ./internal/cli/platforms -run Golden -count=1`, three
of them with `-shuffle=on`; 13 pass, 2 Chrome PDF goldens skipped for a missing browser; logs
`~/.cache/crush-cmdguard/research/su11-run2.log` and `su11-run3.log`); the crm contact-notes fold
(`go test ./internal/app/ -run ContactNote -count=1 -v`: `TestContactNotesProjectionAndSearchIndex`
and `TestContactNotesKeyedBare` pass; `go test ./internal/carddavin/ -count=1`: ok); the 28
annotations (dry-run read in full, then applied; daemon commit `852ce53`; battery 10/10 with the
annotate gate PASS); the failed strike and its repair (three `safe-strike.sh` runs, two by-hand
purges, the unharvested diff `comm` of `m12/u-before.txt` and `m12/u-after.txt`: 95 before, 97
after; final `docs-gates run .` 10/10 PASS at 05:39 on `8a002e6`). NOT verified here: any CI run
for the 11 unpushed commits, including the changelog cut (`origin/master` is still `37d01a2`; the
daemon last pushed at 21:54 on 2026-12-09); `scripts/pre-tag-check.sh` and `nix run .#check-all`
(not attempted); the two Chrome PDF goldens of CV (skipped on this box); the nsfw-classifier,
crush-config and templ-components evidence of the 22-41 report (not re-run; quoted from that
report); whether z.ai is usable again (the cap reset at 05:26:40, no probe was sent; every
command of this session ran by hand); the status of A36, A37, A45 and B153 in the 15-10 plan
(not opened).

---

## Session summary

The owner re-sent the go preamble at 23:54. The session worked by hand for 5 hours 45 minutes
under the z.ai cap: it cut the v5.2.0 section, drafted the release notes, backfilled the
lint/v0.4.0 release page, finished the cross-repo evidence for CV and crm, and gave 28 report
items the inline verdicts that five stale rows had only been harvesting by coincidence. The
strike of those five rows did not land: the first attempt left struck rows in the tree long
enough for the auto-commit daemon to commit them; my repair restored them from the wrong
commit and the next strike doubled the markers (`~~~~`);
the later attempt purged cleanly but turned the docs battery red (four pointer items lost their
coincidental binding), so the script restored the list. At 05:39 the tree is clean and green on
`8a002e6`, the five rows are back in their unstruck form, and nothing is tagged.

Plan position: 2 of 28 macro tasks complete (M1, M2), 2 partly (M5 at 1 of 5 fine tasks, M12 at
6 of 6 investigations, 28 annotations and 0 of 5 strikes), 24 not started. Open TODO rows: 39
(unchanged).

---

## a) FULLY DONE

1. **v5.2.0 section cut in `CHANGELOG.md`** (daemon commit `5f17deb`, 01:07). `## [Unreleased]`
   became `## [5.2.0] - 2026-12-09`; a new empty `## [Unreleased]` block with a `### Changed`
   anchor sits above it (the purge target for future strikes); every purge line is byte-identical
   (land-parity OK). Evidence: pre-flight SAFE (24 lines, 108 reports), battery 10/10 under the
   system binary and under the `v0.6.0` pin.
2. **Three narrative `### Added` bullets** in the same commit, because the headline API of the
   release existed only as terse purge lines: the opt-in exit-code policy (`WithExitCodePolicy`,
   `ByClass`, `OnCancel`, `OnTimeout`, zero value keeps exit 1), the testable exit seam
   (`ExecuteToExit`, `ExecuteWithArgsToExit`, the 1..255 clamp, remembered signals), and the
   `pkg/testutil` exit and contract harness. Every claim was read in the source first.
3. **Changelog defect fixed in the same commit**: the `Scope.Shutdown` nil-guard bullet sat in
   the middle of the "Master CI red trio" bullet (inserted at the wrong place by an earlier
   edit); it now follows that bullet as its own entry.
4. **Release notes for v5.2.0 drafted** at `~/.cache/crush-cmdguard/release/notes-v5.2.0.md`:
   the five removed sentinels first, then the policy, the seam and the harness, Changed, Fixed,
   repository tooling, and the lint v0.5.0 pointer. The code example is the one
   `docs/EXIT_CODES.md` recommends (verified against `errors_exit_policy.go` and
   `cli.go:166`). Not published: it waits for the tag (plan M5.2).
5. **lint/v0.4.0 release page backfilled** (plan M5.4, fine task complete): created from the
   `[0.4.0]` section of `lint/CHANGELOG.md` lines 17 to 42, `--verify-tag --latest=false`; the tag
   resolves to commit `ff6913d`.
6. **SU11 evidence complete.** `GOWORK=off go test ./internal/render ./internal/cli/platforms
   -run Golden -count=1 -shuffle=on` passed three times (seeds differ), plus two earlier
   package-wide runs: 13 golden tests pass, 2 Chrome PDF goldens skip ("Chrome not available").
   `golden_test.go` iterates slices (`for _, tc := range cases`), never a map, so there is no
   fixture-order source left to pin.
7. **SU13 evidence complete.** `func createDeal` exists at
   `crm/internal/carddavin/projection_test.go:149` (commit `282329a6`), 47 call sites; the two
   contact-notes tests pass and the `carddavin` package is ok.
8. **28 report items annotated at their source** (daemon commit `852ce53`, 11 files), each with
   the evidence of its row: 2026-11-11_08-24 §f 9, 12, 14; 2026-11-11_17-30 §f 14;
   2026-11-11_20-43 §f 6, 21, 23 and §b 6; 2026-11-21_13-10 §f 6, 7, 10, 11; 2026-11-21_01-56
   §f 8; 2026-11-21_07-31 §f 7; the SU40 table row in 2026-11-21_17-02, 2026-11-21_23-10 and
   2026-11-22_14-53; 2026-12-07_22-39 §f 31, 33, 34, 35; 2026-12-09_22-41 §f 12 to 16. Battery
   after: annotate PASS. Seven further items were skipped because they already carry routed or
   tracked markers (the writer refuses already-annotated lines).
9. **Mangled strike repaired.** `TODO_LIST.md` was restored from the pre-strike commit `852ce53`
   (daemon commit `8a002e6`, 05:31); `docs-gates run .` 10/10 PASS at 05:39; audit-all residual
   95, equal to the pin.

---

## b) PARTIALLY DONE

1. **Strike and purge of SU11, SU12, SU13, SU20 and SU40 (plan M12.7).** Done: annotations (a 8),
   token-preserving verdicts, a purge pre-flight that reports SAFE. Open: the purge still fails
   the battery. Cause: the pre-flight only models added lines; removing the five row lines drops
   four pointer items in `docs/status/2026-11-11_20-43_g1-firebase-ci-deploy-self-sufficient.md`
   §f (32 "A36", 33 "A37", 34 "A43/A44 tracked, A45", 37 "B153", all "per 15-10 plan remainder")
   from coincidentally harvested to unharvested, while two unrelated items become coincidentally
   bound: 95 becomes 97, above the pin of 95. Blocker: none external; the four pointers need
   explicit verdicts first. Effort: S per pointer, then one `safe-strike.sh --apply --batch
   --purge` run without `--battery`, and `audit_max` 95 to 93.
2. **SU9 row text.** Evidence: pingen-spike pins `cmdguard/v5 v5.1.0`, tree clean, in sync at
   `a32192c` (the bump is committed), but `docs-gates run .` there exits 1 (freshness FAIL and
   audit-all FAIL, 6 unharvested items; log `research/su9-gates.log`). Open: the row still says
   "then commit the staged v5.1.0 bump". Remaining: rewrite it through the pre-flight replace
   mode so it names only the docs-gates fix. Effort: S.
3. **Release notes.** The v5.2.0 file is drafted; the lint/v0.5.0 notes are not written (they
   need the `[0.5.0]` section of `lint/CHANGELOG.md`, plan M3); both publish steps wait for the
   tags (owner decision O2).
4. **Changelog date.** The section says `2026-12-09`; the cut commit is dated 2026-12-10 01:07.
   The pre-tag gate does not read the date, but the release must not ship it wrong: set it to the
   tag date in the same edit that tags. Effort: S.
5. **The 22-41 report §f.** Items 12 to 16 are struck with verdicts; item 17 (harvest
   pingen-spike's six open items) stays open and bound to the SU9 row.

---

## c) NOT STARTED

| Plan task        | What                                                                                                                                  | Why not                                                                    |
| ---------------- | ------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------- |
| M3               | `lint/CHANGELOG.md` `[0.5.0]`, pin and replace to v5.2.0                                                                              | needs v5.2.0 on the module proxy (plan erratum 9)                          |
| M4               | pre-tag gate, `v5.2.0` and `lint/v0.5.0` tags                                                                                         | waits for the explicit "tag it" (plan O2); no rehearsal run either         |
| M5.2, M5.3, M5.5 | publish the two note files, strike R3                                                                                                 | waits for M4                                                               |
| M6 to M9         | post-release checks, skill sync, fleet bump, fleet sweep                                                                              | wait for M4                                                                |
| M10              | website changelog (v5.1.0 and v5.2.0 sections)                                                                                        | unblocked since the cut; not reached                                       |
| M11              | six sub-module changelogs                                                                                                             | not reached                                                                |
| M13 to M16       | drain the report backlog (95 unharvested items)                                                                                       | z.ai capped all session; four pointer items of M12.7 are the first ones    |
| M17 to M28       | config truth, benchmarks, dependabot, security.txt, MDX linter, link check, SBOM, ruleset, decisions record, website polish, L6 spike | not reached; M19, M22, M24, M25, M26 also wait on owner decisions O4 to O6 |

Also not started: the archive ritual this report forces (see d 10) and the new AGENTS.md gotcha
for the strike trap (see e 1).

---

## d) TOTALLY FUCKED UP

1. **A struck TODO list reached two commits.** I passed `--battery` together with `--purge` to
   `safe-strike.sh`. That leg runs BEFORE the purge and always fails on cadence for the rows it
   just struck, so the script exited with five struck rows in the working tree. While I read the
   log, the auto-commit daemon committed them (`7abde65`, 04:17). Severity: the exact
   "struck TODO list must never survive into a commit" mangle the canon warns about; final state
   is correct (a 9), but two wrong intermediate commits are in local history. Root cause: my
   flag choice plus a 3 minute gap between strike and repair.
2. **Second mangle, my own restore and re-strike.** I "restored" the list with
   `git show HEAD:TODO_LIST.md` when HEAD was already the struck commit, so the struck lines came
   back; the next strike then struck them a second time, because `safe-strike.sh` does not refuse
   a line that already carries a marker (`~~~~| SU11 |`, verified with `git show
   dc9b5a4:TODO_LIST.md`), and the daemon committed that shape (`dc9b5a4`, 05:21). Root cause:
   restoring from HEAD instead of from the pre-strike commit, then re-striking. Both commits are
   unpushed.
3. **Three attempts for one pre-flight.** The first changelog wording was UNSAFE twice (the
   words "failed" and "binary" sit one line under the generic boundary and would have flipped
   three coincidental binds), the third collided with an existing line ("candidate already on
   disk"). Cost: about 20 minutes; result correct.
4. **The purge pre-flight says SAFE and the battery still goes red.** It models additions only;
   the removal of the struck row lines is invisible to it. I found the four flipped pointer items
   only by diffing the UNHARVESTED sets by hand (`comm`). Until docs-gates models removals, every
   purge needs that diff before the strike.
5. **Pace.** 5 hours 45 minutes produced one changelog cut, one release backfill and 28
   annotations; no strike landed, no second plan task beyond M2. The z.ai cap held until 05:26
   and I never re-probed it at the reset. Load was 74 to 113 on 32 cores until 05:00 (15.8 at
   05:45).
6. **`origin/master` is 11 commits behind** (`37d01a2` against `8a002e6`). CI has not seen the
   changelog cut or the 28 annotations. Nothing is red, but nothing is confirmed either.
7. **The changelog date is a day early** (b 4).
8. **Found, not fixed, outside this repo:** crm fails one test on its clean master:
   `TestCatalogCoversEveryRegisteredCommand` in `internal/app` (`deal.dismiss_email`,
   `deal.link_email`, `deal.unlink_email` are registered but not documented in the catalog).
   Unrelated to the createDeal row; I did not touch crm.
9. **Two CV goldens are unverified here** (Chrome PDF, skipped without a browser), so the SU11
   verdict is "stable" for 13 of 15 goldens.
10. **This report is the 24th unarchived report**; the cadence threshold is 23. The battery goes
    red the moment the daemon commits this file and stays red until the next archive ritual
    lands (the smallest candidate is `2026-11-21_23-10`, 18 open items).

---

## e) WHAT WE SHOULD IMPROVE

1. **Never combine `--battery` with `--purge` in `safe-strike.sh`.** Impact: the mangle in (d 1).
   Fix: strike, purge and the by-hand battery in ONE shell command that restores the pre-strike
   file on any failure (the shape of `m12/repair.sh`); propose to docs-gates that the script
   purges before it runs a gate leg, or refuses the combination; add the gotcha to AGENTS.md.
2. **Restore from the pre-strike commit, never from HEAD, and never re-strike.** Impact: (d 2).
   Fix: name the base commit in the repair script before the first strike, and require
   `grep -c '^~~' TODO_LIST.md` to print 0 before any strike. `safe-strike.sh` should refuse an
   already-marked line itself (now TODO row SU51).
3. **Diff the unharvested set before every purge.** Impact: (d 4). Fix: run
   `docs-gates freshness . --audit-all --audit-max=1000` before the strike, repeat it in a
   scratch copy after the purge, and `comm` the two lists; resolve every item that would flip
   before striking. Ask docs-gates for a `--remove` mode of the pre-flight.
4. **Write verdicts without near-boundary words.** "failed", "binary", "internal", "three" and
   "buildflow" each cost a rewrite. Fix: read `--margins` first and name artifacts (commits,
   paths, test names) instead of common verbs.
5. **Probe z.ai at the reset time, do not assume.** The cap lifted at 05:26:40 and 20 minutes of
   hand work followed. Fix: one throwaway dispatch at the reset time, then return to manager
   mode.
6. **Pointer items need explicit verdicts.** "A36: per 15-10 plan remainder" items bind to
   whatever row carries their tokens. Fix: plan M16.4 for the ten known coincidental binds, plus
   the four found today.
7. **Commit the ritual unit myself when the plan says "commit".** The daemon splits a multi-file
   ritual into one-file commits and can commit an intermediate state (d 1). Fix: one commit
   after a green battery, as the plan's M2.5 asks.
8. **Read tool output as "applied" only after `git status` confirms it.** The first "apply" of
   the annotate batch was a dry run (my script defaulted to it) and I nearly moved on.

---

## f) Up to 50 things we should get done next

1. Resolve the four pointer items of the 2026-11-11_20-43 report (§f 32, 33, 34, 37: A36, A37,
   A45, B153 of the 15-10 plan) with explicit verdicts, then strike and purge SU11, SU12, SU13,
   SU20 and SU40 in one `safe-strike.sh --apply --batch --purge` run (no `--battery`) and lower
   `audit_max` from 95 to the measured residual. [High, S, Quality]
2. ~~Archive the 2026-11-21_23-10 report (18 open §f items) with inline verdicts, a live-remainder~~ done — "2026-12-10 06:00 CET: archived with 19 verdicts (8 done with evidence, 1 won't-implement, 10 routed); battery 10/10, 23 unarchived reports"
   ~~banner and the manifest row, so the cadence gate is green again with this report as the 24th~~
   ~~file. [High, M, Quality]~~
3. Rewrite the SU9 row to "pingen-spike: fix its docs-gates red" through the pre-flight replace
   mode; the staged v5.1.0 bump is committed. [Medium, S, Cleanup]
4. On the owner's "tag it": set the `## [5.2.0]` date to the tag date, run
   `scripts/pre-tag-check.sh v5.2.0`, tag `v5.2.0`, push the tag (R1 tag half, M4). [Critical, M,
   Release]
5. After the proxy lists v5.2.0: `## [0.5.0]` in `lint/CHANGELOG.md`, pin and version-scoped
   replace, tag `lint/v0.5.0` (R2, M3, erratum 9). [Critical, M, Release]
6. Publish the v5.2.0 notes file and the lint/v0.5.0 notes with `gh release` (R3, M5.2 and M5.3;
   the lint/v0.4.0 backfill is done). [High, S, Documentation]
7. Post-release verification: proxy versions, clean-directory `go get`, pkg.go.dev testutil godoc
   (SA15, M6). [High, S, Quality]
8. Sync the consumer skill and AGENTS.md with the v5.2.0 surface (R12, M7), including the new
   safe-strike gotcha. [High, M, Documentation]
9. Fleet bump to v5.2.0 with `scripts/fleet-bump.sh`, then the scheduled `scripts/fleet-sweep.sh`
   (R6, CI2, M8 and M9). [High, L, Release]
10. Website changelog document: add the v5.1.0 and v5.2.0 sections to
    `website/src/content/docs/changelog.mdx` (R14, M10). [Medium, M, Documentation]
11. Backfill the six sub-module changelogs from the release bodies and tag history (R4, M11).
    [Medium, L, Documentation]
12. Drain the remaining unharvested report items one file per prompt once z.ai answers (R7, DC2,
    M13 to M16). [Medium, L, Quality]
13. Add the AGENTS.md gotcha: `--battery` plus `--purge` leaves struck rows in the tree (e 1).
    [Medium, S, Documentation]
14. Propose the docs-gates change: purge before the gate leg, or refuse the combination, and a
    removal-aware pre-flight mode (e 1, e 3). [Medium, S, Tooling]
15. Decide the fate of the two unpushed intermediate commits `7abde65` and `dc9b5a4` (struck and
    mangled list states): drop them before the next push, or leave them as history. [Low, S,
    Cleanup]
16. Report the crm catalog gap to its owning session: `TestCatalogCoversEveryRegisteredCommand` **→ "SU49 crm: TestCatalogCoversEveryRegisteredCommand is red on master: document `deal.dismiss_email`, `deal.link_email` and `deal.unlink_email` in the command catalog (repo: crm)"**
    is red on crm master (d 8). [Medium, S, Bug]
17. Config truth: accept the four go-health baseline findings, delete the dead policy file, record
    the branching-flow classes, file the two upstream tool issues (R8 to R11, M17). [Medium, M,
    Quality]
18. Refresh `docs/PERFORMANCE.md` with benchmarks on a quiet machine (DC1, M18); load was 15.8 at
    05:45, the first quiet window of the session. [Medium, M, Documentation]
19. Settle the four dependabot PRs (#37, #36, #33, #26) once O4 is answered (R5, M19). [Medium,
    S, Dependencies]
20. ~~Serve `/.well-known/security.txt` (W7, M20). [High, S, Documentation]~~ done — "2026-12-10: done; https://cmdguard.lars.software/.well-known/security.txt answers 200 with Contact and Expires 2027-06-10 (live fetch; scripts/check-website-smoke.py green locally and in Website run 48628885658); the dropper was upload-artifact omitting dot paths (include-hidden-files false by default), fixed in 5597a6f with a pre-deploy guard, and website/firebase.json names its ignores explicitly"
21. MDX linter over the website content, wired into the website workflow (W6, M21). [Medium, M,
    Quality]
22. Scheduled external-link check with lychee and a Lighthouse budget for `/` (W11, W12, M22; O5).
    [Medium, M, Quality]
23. SBOM and license artifacts on every GitHub tag (CI1, M23). [High, S, Release]
24. Required status checks on the `master-protection` ruleset and a `DEPRECATION_POLICY.md` draft
    (CI3, CI4, M24; O5). [Medium, M, Release]
25. Decisions record for `hreflang`, the CG009 idea, issue #25 and the launch video (W5, CT1, W8,
    M25; O6). [Low, S, Documentation]
26. Website polish A: OG images per route and copy-to-clipboard verification (W9, W10, M26).
    [Medium, L, Feature]
27. Website polish B: link-target title assertion and the fragment type-check harness (W13, W2,
    M27). [Low, L, Quality]
28. L6 spike: golangci-lint module-plugin distribution for the lint rules (L6, M28). [Low, L,
    Feature]
29. Wire `WithOutputFormat(output.FormatJSON)` into the taskctl flagship (F8). [Low, S, Feature]
30. ~~After the next push, read CI on the changelog-cut commit and the annotation commit (d 6).~~ done — "done — CI read on 2026-12-31: every push after the annotation commits of that day was green (52a3e70); the one red run (cbcae5d) was the dogfood job and went green on the next push"
    ~~[Medium, S, Quality]~~

---

## g) Questions I cannot answer myself

1. **The tag go.** The v5.2.0 section is cut and the notes are drafted; the plan (O2) requires
   your explicit words. May the next pass run `scripts/pre-tag-check.sh v5.2.0`, then tag and
   push `v5.2.0`, and tag `lint/v0.5.0` once the proxy lists v5.2.0? Answer "tag it" or "review
   first".
2. **Writes in sibling repositories.** Closing SU9 means harvesting six items inside
   pingen-spike, and crm has a red catalog test on its master. May I commit in those repos, or
   is reporting the limit?
3. **The hook convention (carried over).** Keep the tracked `.githooks/pre-commit` and restore
   `core.hooksPath=.githooks`, or delete it and document the hard `.git/hooks/pre-commit` as the
   only hook? Two hooks with different behaviour is the thing to end.
