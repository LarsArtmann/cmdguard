# Status: Manager-mode start of the Pareto plan, quality battery green, cross-repo evidence, and a strike-order lesson (2026-12-09 22:41)

**Created:** 2026-12-09 22:41 CET · Crush (`glm-5.4`) session in manager mode under the plan
`docs/planning/2026-12-09_16-44_pareto-ship-v520-fleet-truth-and-backlog-zero.md` (28 tasks) ·
describes `git rev-parse --short HEAD` = `37d01a2` (tree clean when the report was started; the
report, two plan errata and one AGENTS.md bullet are the uncommitted edits of this pass).

**Updated:** 2026-12-09 23:35 CET, same session, after the first draft. The first draft left the
docs battery at 9/10: this report was the 24th unarchived report and tripped the cadence gate
(threshold 23). The archive ritual followed: all ten §f items of the 2026-11-20_20-15 report carry
inline verdicts (nine struck with evidence, one routed), the file moved to `docs/status/archived/`
with its live-remainder banner, one TODO row was added for the routed suggestion (Delivery
Follow-ups F8, `output.FormatJSON` in the taskctl flagship), and `audit_max` moved from 97 to the
measured residual 95. Battery after the ritual: 10/10 PASS under the system binary. The daemon
committed the pieces as `2a9c850` (plan errata), `dc00289` (AGENTS.md bullet), `d6e7ee7` (first
draft of this report) and `7416645` (archive); `origin/master` was still `37d01a2` at 23:31, so
no CI run has seen the 9/10 state. Open TODO rows are now 39.

**Scope line.** VERIFIED in this session, all from fresh command output: the repo state at 20:32
(`git status` clean, `HEAD` equal to `origin/master` = `d3b1715`, CI and Sub-module Smoke Tests
`success` on that commit, read from `gh run list --branch master --limit 8`); the M1 quality
battery, four commands run one after another by `~/.cache/crush-cmdguard/m1/run.sh` between 20:46
and 20:51 (`golangci-lint run ./...` in the root module: exit 0, 0 issues; the same in `lint/`:
exit 0, 0 issues; `go test ./... -count=1` in `lint/`: exit 0, 3 packages ok; `go test ./...
-count=1 -timeout 120s -race` in the root module: exit 0, 7 packages ok; logs in
`~/.cache/crush-cmdguard/m1/`); the strike and purge of R13 and SA8 (`safe-strike.sh --apply
--batch --purge`, then `docs-gates purge . --apply`, exit 0) and the docs battery before and after
the two report annotations (`docs-gates run .`: FAIL at freshness and audit-all, then 10/10 PASS;
logs `battery1.log` and `battery2.log`); the replayed residual (`docs-gates freshness .
--audit-all --audit-max=97`: 97 unharvested, exactly at the pin); the module shape at the past
releases (`git show lint/v0.4.0:lint/go.mod`, `git show v5.1.0:lint/go.mod`); five sibling-repo
investigations by read-only z.ai agents, each with the commands named in (a) and (b); CI on the tip
at 22:41 (`37d01a2`: CI and Sub-module Smoke Tests `success`; no run exists for `d380528` because
the daemon pushed both commits together). NOT verified here: any full `buildflow` run on today's
tree (the 16:32 run quoted in the R13 verdict is the previous context's run on `89f65a6`; only
docs changed since); `scripts/pre-tag-check.sh` and `nix run .#check-all` (not attempted; the box
load was 82 to 113 on 32 cores all session); the docs battery under the CI pin
`docs-gates@v0.6.0` (only the system binary ran locally; the CI success on `37d01a2` is the pin
evidence); the apidiff file and the consumer grep cited in the SA8 verdict (both from the previous
context, not re-run); the stability of the CV render-goldens tests across three runs (the agent
died on the z.ai cap after one passing run); which session spent the z.ai budget (invisible from
here).

---

## Session summary

The owner's go ("get this all done! You are the manager, not a worker") started the 16:44 plan at
20:32. In about 85 minutes the session finished M1 (the quality battery), collected evidence for
five of the six M12 cross-repo rows, recorded the SA8 verdict and purged R13 and SA8. It struck
before annotating, which turned the docs battery red for 18 minutes in local history. Two of seven
agents died on the z.ai 5-hour cap. Nothing of the release is cut or tagged: the root changelog
still says `[Unreleased]`. At about 21:50 the owner asked for this report and for a wait.

Plan position: 1 of 28 macro tasks complete (M1), 2 partly (M2 at 1 of 5 fine tasks, M12 at 5 of
6 investigations and 0 of 6 strikes), 25 not started. Open TODO rows: 39 (40, minus R13 and SA8, plus F8).

---

## a) FULLY DONE

1. **Orientation.** `HEAD` = `origin/master` = `d3b1715` at 20:32, tree clean; CI and Sub-module
   Smoke Tests `success` on `d3b1715` and on `be9b01a` (the two commits of the previous context).
2. **M1.2 to M1.4: the quality battery on today's tree (row R13).** Exit codes 0, 0, 0, 0: root
   `golangci-lint` 0 issues; `lint/` `golangci-lint` 0 issues; `lint/` tests ok for
   `lint`, `lint/cmd/cmdguard-lint` and `lint/provider`; root `go test -race` ok for 7 packages
   (4m47s wall at load 95 to 100). Run by a script file because the tool shell rejects the grouped
   form. Evidence: `~/.cache/crush-cmdguard/m1/exitcodes` and the four logs.
3. **M1.5 and M2.1: R13 and SA8 struck, purged, and their bound items annotated.** The purge
   wrote two bullets into the `[Unreleased]` Changed list (commit `d380528`, 21:36): the SA8
   verdict (v5.2.0 minor) and the R13 exit codes. The two report items the rows had bound were
   then annotated as done (commit `37d01a2`, 21:54): this corpus's 14-20 report item 29 and the
   2026-12-07_22-39 report item 29. Battery after the annotations: 10/10 PASS.
4. **M12 evidence for SU13 (crm): the row is done.** `func createDeal` is defined at
   `crm/internal/carddavin/projection_test.go:149`, (re)added by `282329a6` (2026-10-30);
   `GOEXPERIMENT=jsonv2 go vet ./internal/httpapi/...` exit 0, so the affected httpapi test
   packages compile; tree clean. The row is not struck yet.
5. **M12 evidence for SU20 (crush-config): the row is done.** The secret-quoting lesson sits at
   `references/lessons.md:2145` to 2147, committed as `3711b1e` (2026-11-21), on
   `origin/master`; tree clean and in sync. The row is not struck yet.
6. **M12 evidence for SU12 (nsfw-classifier): the test passes.**
   `TestContainerHealthCheckJoinsAllFailures` (`internal/app/app_test.go:281`) passed three
   consecutive runs (`-count=1 -v -run`, exit 0 each, 0.00s); tree unchanged. The row is not
   struck yet.
7. **M12 evidence for SU40 (templ-components): nothing blocks a commit there.**
   `buildflow --build-mode pre-commit` exit 0 in 1m07s (a performance-budget warning only); 30
   detect-only findings (4 warnings, 26 info), all accepted: `.buildflow-baseline.json` holds 55
   entries (54 file-size-check, 1 binary-check) plus the docs-gates rule accepts; tree unchanged
   (0 dirty files before and after). The row is not struck yet.
8. **Plan errata 9 and 10 (uncommitted at report time).** Erratum 9 corrects the release order
   for lint; erratum 10 records the annotate-before-strike rule. Both in the 16:44 plan, with an
   "Updated (2)" stamp.
9. **AGENTS.md: one gotcha added (uncommitted at report time).** "Annotate before strike" under
   the docs-gates adoption conventions: the order for every strike and why.
10. **Worker discipline held.** Seven agents, Z.ai only, one item per prompt, a 5-line report
    each; five returned usable evidence, two died on the cap (see (d)).
11. **Archive ritual, forced by this report (23:05 to 23:20).** Every §f item of
    `docs/status/2026-11-20_20-15_todo-list-execution-ci-repair-and-archive-batch-status.md` now
    carries an inline verdict: items 1 and 7 `done at` `a2cc4b3` and `f8bf40b`, items 2 to 6 and 9
    struck with the evidence checked in this session, item 8 NOT-DO as a duplicate of row R12,
    item 10 routed to the new TODO row F8. Gates before the move: `docs-gates rows --strict` and
    `rows --bare` clean. The file sits in `docs/status/archived/` with a live-remainder banner.
    Side effect: row F8 also binds two older open items (2026-11-21_01-56 item 11,
    2026-11-21_07-31 item 19), so the residual fell from 97 to 95 and `audit_max` follows.

---

## b) PARTIALLY DONE

1. **M2, the v5.2.0 cut: 1 of 5 fine tasks.** Done: M2.1, the SA8 verdict is recorded and the row
   purged. Open: M2.2 (highlights block), M2.3 (rename the heading, pre-flight, land-parity),
   M2.4 (battery, dprint check), M2.5 (commit, read CI). Blocker: the owner's wait; the cut must
   carry the tag day's date, so it belongs right before the tag. Effort: S (40 min).
2. **M12, the stale cross-repo rows: 5 of 6 investigated, 0 of 6 struck.** SU12, SU13, SU20 and
   SU40 carry evidence (a 4 to a 7); SU9 and SU11 are in (b) 3 and (b) 4. Open: M12.7, the four
   strikes (annotate the bound items first), each with its hash in the verdict. Blocker: the
   owner's wait. Effort: S (15 min).
3. **SU9 (pingen-spike): the bump half is done, the docs-gates half is not.** The pin is
   `cmdguard/v5 v5.1.0` (`go.mod:6`), tree clean, master in sync with origin, HEAD `a32192c`.
   `docs-gates run .` there exits 1: freshness FAIL and audit-all FAIL, 6 unharvested open items
   (first finding: `docs/status/2026-12-02_05-31_buildflow-remediation-and-error-family-model-status.md:122`).
   Fix: a harvest in that repo (route the six items into its TODO_LIST or ROADMAP). Effort: M.
4. **SU11 (CV): one of three runs, no verdict.** The agent found the golden tests in
   `internal/render` and `internal/cli/platforms` and ran them once (ok, 1.795s and 0.032s), then
   died on the z.ai cap. Two runs are missing, so "stable x3" is not shown. The tree there has
   114 dirty files that belong to the owner. Effort: S (10 min).
5. **M5.1, the curated v5.2.0 release notes: not written.** The GLM-5.4 agent read the changelog
   and the exit-code contract (32 tool calls) and died before writing
   `~/.cache/crush-cmdguard/release/notes-v5.2.0.md`; the directory holds only the apidiff file.
   Nothing wrong landed anywhere. Effort: M (30 min by hand).

---

## c) NOT STARTED

1. **M3 to M6 (lint 0.5.0 cut, pre-tag gate and tags, release pages, post-release verification).**
   Planned as the rest of the release lane. Not started because the cut (M2) waits for the owner
   and because M3 must follow the `v5.2.0` tag (erratum 9). Priority: highest (the plan's 1% tier).
2. **M7 to M11 (skill and AGENTS sync, fleet bump, fleet sweep, website changelog, sub-module
   changelogs).** Not started: four of the five need the version to exist; M11 needs nothing but
   was kept out of the release window so no half-written file could be swept into a tagged commit.
   Priority: high (the 4% tier).
3. **M13 to M16 (the report drain).** Not started: every item is delegated work and z.ai is capped
   until 2026-12-10 05:26:40. Priority: medium (the 20% tier).
4. **M17 to M19 (config truth, `PERFORMANCE.md`, dependabot PRs).** Not started: owner's wait. M18
   also needs a load average under 8; the box sat at 82 to 113. Priority: medium.
5. **M20 to M28 (security.txt, MDX linter, link check and Lighthouse, SBOM, ruleset and
   deprecation policy, decisions record, website polish A and B, the L6 spike).** Not started:
   owner's wait; four of them need an owner decision (plan O4 to O6). Priority: low (the tail).

---

## d) TOTALLY FUCKED UP!

1. **I struck before I annotated, and the docs battery was red for 18 minutes.** Purging R13 and
   SA8 removed the wording that two report items were bound by; `docs-gates run .` then failed at
   freshness (1 unharvested item in the newest report) and audit-all (99 against the pin 97). The
   daemon committed that state as `d380528` at 21:36; `37d01a2` (21:54) fixed it. Severity: medium
   (a red battery inside local history; CI never ran on `d380528`, and the tip is green). Root
   cause: my order; erratum 8 of the plan predicted exactly this and I did not apply it.
   Mitigation: done (the two annotations); prevention: erratum 10 and the AGENTS.md bullet.
2. **Two struck rows sat uncommitted in `TODO_LIST.md` for a few minutes.** The first purge was
   refused: my SA8 verdict used the words "references" and "decide", which would have flipped item
   21 of the 2026-11-08_03-56 report to drift ("WOULD-DRIFT"). `safe-strike` had already written
   the strikes, so the file held two struck rows until the reworded purge landed (before 21:36).
   Severity: low (no hook pass and no daemon sweep hit that window; `grep -c '~~' TODO_LIST.md`
   is 0). Root cause: no pre-flight of the verdict words before the strike.
3. **The plan's release order cannot work as written for lint.** M3 puts the `v5.2.0` pin into
   `lint/go.mod` before M4 tags, and M4.4 wants both tags on one HEAD. `lint/go.sum` cannot hold
   checksums for a version the proxy has not indexed, and CI's `GOWORK=off` smoke job for `lint/`
   would be red until the tag exists. Precedent: `lint/v0.4.0` is `ff6913d`, its own later commit
   with the real `v5.1.0` pin and the version-scoped replace, while `v5.1.0` is `671c128`.
   Severity: high for the release (it would have produced a red CI run on the release commit or a
   tag with a broken `go.sum`). Root cause: the plan was written from the root module's point of
   view. Mitigation: erratum 9; the order is now cut, tag `v5.2.0`, proxy, lint commit, tag
   `lint/v0.5.0`.
4. **`scripts/pre-tag-check.sh` has no mode for a sub-module tag.** It accepts `vX.Y.Z` only and
   reads the root changelog, so `lint/v0.5.0` has no scripted gate. Severity: low (a manual list
   works once). Mitigation: gate the lint tag by hand with the same commands.
5. **z.ai hit its 5-hour cap at about 21:30; two agents died; no probe was sent first.** The
   release-notes agent (GLM-5.4) and the CV agent (flash) both ended with "Usage limit reached
   for 5 hour. Your limit will reset at 2026-12-10 05:26:40". I dispatched four agents at 20:47
   and three more at 21:05 without the probe dispatch the plan requires (M13.1, guardrail 6).
   Severity: high for throughput (no delegated work is possible for about seven hours, and the
   instruction says Z.ai only). Root cause: my dispatch discipline; the share of this session in
   the budget is unknown.
6. **The daemon split one ritual into two heuristic commits.** `d380528` ("chore: auto-commit 2
   changed file(s)") holds the strike and purge, `37d01a2` the two annotations. The evidence
   lives in the purge bullets and the annotations, not in commit messages. Severity: low.
   Root cause: I did not commit the verified unit myself after the first green battery.
7. **The SA8 verdict is an inference, not a literal owner answer.** "v5.2.0 minor" is the plan's
   recommendation, executed on "get this all done!". It now sits in a pushed changelog bullet.
   Severity: low while the changelog is unreleased (the bullet can be reworded before the cut).
   Mitigation: question 1 in (g).
8. **The box is overloaded.** Load average 82 to 113 on 32 cores for the whole session (95 when
   the battery started). The pre-tag gate's full mode and the M18 benchmarks are not realistic
   on it. Root cause: outside this session.
9. **This report itself tripped the cadence gate on its first draft.** A 24th unarchived report
   against the threshold 23: `docs-gates run .` came back 9/10 (cadence FAIL) at 22:50, and the
   daemon committed that draft as `d6e7ee7` at 22:54. Severity: low (origin was still at
   `37d01a2`, so CI never ran on it; fixed at 23:20). Root cause: I wrote the report without
   checking the unarchived count first. Mitigation: the archive ritual in (a) 11.

---

## e) WHAT WE SHOULD IMPROVE!

1. **Strike order.** Impact: a red battery and a mangle-prone intermediate, twice in one pass.
   Fix (recorded in AGENTS.md now): annotate the bound report items, pre-flight the verdict
   words, strike and purge, battery, one commit at once.
2. **Pre-flight the verdict words before striking.** `docs-gates freshness . --margins` names the
   tokens at the generic boundary; a verdict that adds one flips an item. Impact: the refused
   purge in (d) 2. Fix: draft the purge bullet and pipe it through `--pre-flight` first.
3. **Commit the verified unit myself.** The daemon commits within minutes and splits logical
   changes. Impact: (d) 1 and (d) 6. Fix: after a green battery, commit the ritual in the same
   minute with a message that carries the evidence.
4. **Probe z.ai before every wave, and name the fallback.** Impact: (d) 5. Fix: one cheap
   read-only dispatch first (the plan already says so for M13; make it hold for every wave), and
   a written rule for what the manager may execute by hand while the pool is capped.
5. **Write release orders from the dependent module's point of view.** Impact: (d) 3. Fix: for a
   multi-module release, check the sub-module's `go.mod` and `go.sum` at the previous tags before
   planning the order (two `git show` commands).
6. **Gate sub-module tags with a script.** Impact: (d) 4. Fix: a `--module lint` mode in
   `scripts/pre-tag-check.sh` (tag pattern, changelog path, module directory).
7. **Seed agents only with verified facts.** My release-notes prompt listed "likely candidates"
   (error hints, an ANSI-free contract, deterministic `--output` help) from memory. Nothing
   landed, but a wrong seed can become a wrong release note. Fix: point the agent at the source
   section and let it list the entries itself.
8. **Tool-shell habits.** `rm -f` is blocked by a hook and the shell rejects a grouped
   `{ ...; ( ... ); }` command; a script file in `~/.cache/crush-cmdguard/` runs fine. Impact:
   two lost minutes. Fix: write multi-stage commands as script files from the start.

---

## f) UP TO 50 THINGS TO GET DONE NEXT (brainstorm — most are fuel)

Release lane, in the corrected order (erratum 9 of the plan):

1. Cut `## [5.2.0]` in the root `CHANGELOG.md`: rename the Unreleased heading, keep every purge
   line byte-identical, date it the tag day (R1). [Critical, S, Release]
2. Write the curated release notes for `v5.2.0` by hand from the `[5.2.0]` section, the five
   removed sentinels first (R3). [Critical, M, Documentation]
3. Run `scripts/pre-tag-check.sh v5.2.0` to "ALL PRE-TAG CHECKS PASSED", then tag `v5.2.0` from a
   pushed, CI-green commit (R1). [Critical, M, Release]
4. Post-release verification: proxy versions, clean-directory `go get`, pkg.go.dev renders the
   testutil godoc (SA15). [High, S, Release]
5. After the proxy lists v5.2.0: cut `[0.5.0]` in `lint/CHANGELOG.md`, set the core `v5.2.0`
   require pin and the version-scoped replace, tidy, CI green, tag `lint/v0.5.0` (R2).
   [Critical, M, Release]
6. Publish release notes as GitHub Releases: the missing `lint/v0.4.0` page, plus curated notes
   for `v5.2.0` and `lint/v0.5.0` (R3). [High, S, Release]

Usable where it is read:

7. Sync the consumer skill and the contributor guide with the v5.2.0 surface: `ExitCodePolicy`,
   `WithExitCodePolicy`, `ExecuteToExit`, the `pkg/testutil` exit assertions, version wording
   (R12). [High, M, Documentation]
8. Fleet bump: run `scripts/fleet-bump.sh v5.2.0` and classify every FAIL and SKIP (R6).
   [High, L, Fleet]
9. `scripts/fleet-sweep.sh`: update the stale v5.1.0 wording, then run it as a scheduled CI job
   (R6, CI2). [Medium, M, Quality]
10. `website/src/content/docs/changelog.mdx`: carry the v5.1.0 and v5.2.0 release notes (the site
    document stops at v5.0.0) (R14). [Medium, S, Documentation]
11. Backfill sub-module changelogs: `glamour/CHANGELOG.md` and `prompts/CHANGELOG.md` are
    untouched templates, and flightrecorder, spinner, telemetry and schema have no changelog
    file (R4). [Medium, M, Documentation]

Backlog truth:

12. ~~crm: strike the row now that the missing `createDeal` test helper is restored (`282329a6`)~~ done — "2026-12-10: crm commit 282329a6 restores func createDeal (internal/carddavin/projection_test.go:149); TestContactNotesProjectionAndSearchIndex and TestContactNotesKeyedBare pass and internal/carddavin is ok"
    ~~and the contact-notes httpapi tests vet clean (SU13). [Medium, S, Cleanup]~~
13. ~~crush-config: strike the row, the GitHub-Actions secret-quoting lesson is committed at~~ done — "2026-12-10: crush-config commit 3711b1e (2026-11-21) carries the secret-quoting lesson in references/lessons.md:2145-2147, on origin/master"
    ~~`3711b1e` in `references/lessons.md` (SU20). [Medium, S, Cleanup]~~
14. ~~nsfw-classifier: strike the row, `TestContainerHealthCheckJoinsAllFailures` passes three~~ done — "2026-12-10: nsfw-classifier TestContainerHealthCheckJoinsAllFailures (internal/app/app_test.go:281) passed three consecutive runs with exit 0"
    ~~times, so the single-cause `oops.Join` fix holds (SU12). [Medium, S, Cleanup]~~
15. ~~templ-components: strike the row, the 55 pre-commit-blocking findings are baselined and the~~ done — "2026-12-10: templ-components baselined the 55 findings in .buildflow-baseline.json (54 file-size-check, 1 binary-check) plus the docs-gates rule accept; buildflow --build-mode pre-commit exits 0 in 1m07s, so commits need no --no-verify (branch integrate/open-work)"
    ~~repo is committable (SU40). [Medium, S, Cleanup]~~
16. ~~CV: pin render-goldens determinism with two more stable runs of the golden tests (SU11).~~ done — "2026-12-10: CV render goldens stable across five runs of internal/render and internal/cli/platforms, three of them with -shuffle=on (13 pass, 2 Chrome PDF goldens skipped: no browser); the golden tests iterate slices, not maps"
    ~~[Low, S, Quality]~~
17. pingen-spike: harvest its six unharvested open items so its docs-gates run is green, then
    close the row (SU9). [Medium, M, Documentation]
18. Settle the four dependabot PRs (#33 glamour 2.1.0, #26 spinner group, #37 root lipgloss +
    pflag, #36 website starlight) (R5). [Medium, M, Cleanup]
19. Drain the remaining unharvested report items with one report file per agent prompt, one probe
    dispatch first, after 05:26, then lower `audit_max` to the residual (R7, DC2). [Medium, L,
    Documentation]
20. Resolve the go-health companion finding: accept the four exact finding ids in the baseline
    (R8). [Low, S, Quality]
21. Delete the dead policy file `library-policy.yaml` (R9). [Low, S, Cleanup]
22. Record the reviewed branching-flow classes as deliberate non-fixes in the contributor guide
    (R10). [Low, M, Documentation]
23. File the two upstream tool issues: BuildFlow module-inventory and the pytest zero-tests
    banner (R11). [Low, S, Quality]
24. `PERFORMANCE.md` freshness pass post-v5: re-run the benchmarks on a quiet machine (DC1).
    [Low, L, Documentation]

Tail:

25. ~~Serve `/.well-known/security.txt` with the ignore exception and the `Expires` tripwire (W7).~~ done — "2026-12-10: done; https://cmdguard.lars.software/.well-known/security.txt answers 200 with Contact and Expires 2027-06-10 (live fetch; scripts/check-website-smoke.py green locally and in Website run 48628885658); the dropper was upload-artifact omitting dot paths (include-hidden-files false by default), fixed in 5597a6f with a pre-deploy guard, and website/firebase.json names its ignores explicitly"
    ~~[Medium, S, Feature]~~
26. ~~Add a markdown/MDX linter over `src/**/*.mdx` (W6). [Medium, M, Quality]~~ done — "done at `7db6635` — .github/workflows/website.yml runs pnpm run lint:md"
27. Schedule external-link checking (not per PR) with lychee (W11). [Medium, M, Quality]
28. Add a Lighthouse budget for LCP/CLS on `/` (W12). [Low, M, Quality]
29. Attach an SBOM and license artifact to every GitHub tag (CI1). [Medium, M, Release]
30. Add required status checks to the `master-protection` ruleset (CI3). [Medium, S, Quality]
31. Draft `DEPRECATION_POLICY.md` (CI4). [Low, M, Documentation]
32. Settle the `hreflang`/locale question: add it only if a second language is planned (W5).
    [Low, S, Documentation]
33. Produce the HyperFrames launch video and embed it above the fold (W8). [Low, L, Feature]
34. cmdguard-lint CG009 idea: scope it in the lint backlog before building (CT1). [Low, S,
    Quality]
35. Issue #25 (slim root profile): triage comment plus a ROADMAP entry with the acceptance test.
    [Low, S, Documentation]
36. Add OG images per route, title plus one-line summary (W9). [Low, L, Feature]
37. Add copy-to-clipboard verification for every code block (W10). [Low, M, Quality]
38. Assert that every internal link target has a title and description (W13). [Low, S, Quality]
39. Fragment-level type-check harness for docs snippets (W2). [Low, M, Quality]
40. golangci-lint module-plugin distribution layer, time-boxed spike (L6). [Low, L, Feature]

---

## g) Questions I cannot figure out myself

1. **The tag go.** Your last two instructions pull opposite ways: "THEN WAIT FOR INSTRUCTIONS!"
   and, right after it, "Keep going until everything works". I stopped after this report and cut
   nothing. May the next pass cut the changelog and push `v5.2.0` and `lint/v0.5.0` once
   `scripts/pre-tag-check.sh` is green, or do you want to read the cut changelog and the release
   notes first? Answer "tag it" or "review first".
2. **Workers under the z.ai cap.** z.ai answers "Usage limit reached for 5 hour" until
   2026-12-10 05:26:40, and dispatch is restricted to Z.ai. Until then, may the manager execute
   file-level items by hand (as on 2026-12-09 at 14:20), or should every delegated item wait for
   the reset? I cannot see whether this session's seven dispatches or another session spent the
   budget.
3. **Hook convention (carried over, unanswered).** This clone has no `core.hooksPath`, so the
   tracked `.githooks/pre-commit` is inert and the hard `.git/hooks/pre-commit` runs on every
   commit. Restore `core.hooksPath=.githooks`, or delete the tracked advisory hook and document
   the hard one as the only hook? Both change your git config or a tracked file, so I did not
   pick.
