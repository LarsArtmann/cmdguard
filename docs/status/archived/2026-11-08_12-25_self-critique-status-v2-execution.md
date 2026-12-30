# Status Report — Self-Critique: the Pareto v2 Execution Session (What I Forgot, What Was Weak)

> **Live remainder:** archived 2026-12-30 (cadence: past the 45-day age limit). Every numbered
> item carries an inline verdict (annotation pass of 2026-12-30): 84 done with a landing commit,
> 4 won't-implement and 5 NOT-DO with their reasons; eleven items stay routed to living
> `TODO_LIST.md` and `ROADMAP.md` rows (the arrows name them).

**Date:** 2026-11-08 12:25 CET (Sunday)
**Scope:** THIS session only — the run that executed the 08:42 Pareto plan v2
(v5.0.0 release → delivery loop → R3–R9 → Tier D slices). Companion to the
12:00 closing report, which records WHAT shipped; this one records how well.
**Repo state:** `v5-scaffold` @ fdf7ec7, pushed, clean. Gates: check-all
END-TO-END green (7 groups incl. two new doc guards), docs-gates 5/5,
flake check green, website build green.

---

## a) FULLY DONE (verified, evidence on disk)

1. ~~**v5.0.0 released end-to-end.** Tag `v5.0.0` + 6 coordinated sub-module~~ done at `56fd69b`
   ~~tags (flightrecorder/v0.2.0, glamour·spinner·prompts·telemetry/v0.3.0,~~
   ~~schema/v0.1.0) — all proxy-served, all with GitHub release pages. Scratch~~
   ~~consumer built from the published tag and verified: build, `describe`~~
   ~~contract, batteries ON (doctor present), strict default (missing~~
   ~~`WithShort` fails `Build`), `WithoutBatteries` opt-out (doctor absent).~~
2. ~~**lint/v0.3.0 released** (CG002 CurrentMajor=v5), dogfooded on the v5~~ done at `8828d2f`
   ~~tree (0 findings) and erraudit (12 findings) BEFORE tagging.~~
3. ~~**check-all END-TO-END green on the final tree** — build + race tests ×8~~ done — check-all END-TO-END green on the final tree per the 12:00 closing report; coverage pinned in AGENTS.md (89.3/97.6/93.9)
   ~~modules + lint 0 issues ×8 + samber ratchet + format + workspace-aware~~
   ~~tidy ×8. Coverage re-measured and pinned in AGENTS.md: 89.3% core /~~
   ~~97.6% flightrecorder / 93.9% taskctl; 468 core test functions.~~
4. ~~**docs-gates 5/5 PASS** — including fixing two reds I created mid-session~~ done — battery 5/5 PASS per the 12:00 closing report final gates; the two mid-session reds were harvest annotations fixed same session
   ~~(audit-all harvest annotations on the two flip items; annotate spacing in~~
   ~~the plan file).~~
5. ~~**AGENTS.md v5 parity** (21 v4 refs → 5 legitimate historical ones) with~~ done — AGENTS parity landed at 56fd69b; SKILL rewrite at 0e424fd with source anchors re-verified
   ~~every status number re-measured, and **SKILL.md rewritten** with all~~
   ~~source-line anchors re-verified against the v5 tree (flags.go:102/118,~~
   ~~cli.go:278/290, cli_command.go:217, cli_accessors.go:108...).~~
6. ~~**CHANGELOG cut**: proper `[5.0.0]` section; the orphaned v4.x notes~~ done at `43106f0`
   ~~parked under a labeled `[Backfill]` rather than misattributed.~~
7. ~~**BuildFlow migrated to cmdguard v5** — discovered mid-bump that~~ done — BuildFlow v5 migration verified in the 12:00 report; pushes completed in the 2026-11-11 v4-retirement session; gate cleared 2026-12-08
   ~~BuildFlow itself is a v4 consumer; codemod + coordinated sibling pins +~~
   ~~flake input pinned to `lint/v0.3.0` ref + vendorHash cycle. internal/cli,~~
   ~~gomod-checker, tools/providers suites green; `docs --check` no drift;~~
   ~~nix binary builds and runs. Committed locally (push owner-gated).~~
8. ~~**erraudit PR #15 + timesheets PR #3** — both mechanical migrations,~~ done — both PRs opened with evidence blocks (12:00 report); executed evidence posted 2026-11-11 (A05)
   ~~full test suites green on the branches; erraudit's one BDD failure~~
   ~~worktree-verified as pre-existing on master (not codemod damage).~~
9. ~~**Two new quality gates written AND wired into `check-all`**:~~ done — check-guide-sync at 15b04be and check-dep-tables at fba9a1f; both wired into flake check-all and still green
   ~~`check-guide-sync.sh` (docs/website/hero-code current-major consistency)~~
   ~~and `check-dep-tables.sh` (AGENTS.md dep tables derived from go.mod).~~
   ~~The sync guard caught a real QUICKSTART gap on its first run.~~
10. ~~**Codemod round-trip proof**: `docs/migration_v4_v5/roundtrip.sh` +~~ done at `c13c484`
    ~~`_fixture` — a v4.2.1 consumer builds from the proxy, migrates, pins,~~
    ~~compiles, runs (batteries ON), lints CG002-clean. The script also~~
    ~~encodes the `v5 v4.2.1` version-pairing gotcha every real migration hit.~~
11. ~~**Correctness batch (R4)**: `WithStrictPositionalArgs()` /~~ done at `e3f80dd`
    ~~`WithArgsPassthrough()` shipped with tests; Builder made~~
    ~~concurrency-safe (mutex) with race tests (same-name → duplicate~~
    ~~detection on concurrent queues; unique-name → all attach); sequential~~
    ~~`ExecuteWithArgs` × cancelled runs race-clean. All `-race` green, lint 0.~~
12. ~~**Hardening batch (R5)**: koanf empty/missing → `ErrConfigFileNotFound`~~ done — ErrConfigFileNotFound contract pinned in core tests (empty LoadedPath named); WithoutBatteries describe tree, doctor shape and flightrecorder snapshot per the 12:00 report
    ~~- empty `LoadedPath` contract named; `WithoutBatteries` describe tree~~
    ~~pinned reduced vs batteries-ON; doctor zero-services all-green shape;~~
    ~~flightrecorder error-snapshot survives Execute's context teardown~~
    ~~(real `.trace` asserted, `Stop()` awaited, singleton-clean).~~
13. ~~**Security (R7)**: `toolchain go1.27.3` pinned in root go.mod;~~ done at `593f95e`
    ~~**govulncheck under 1.27.3 = ZERO vulnerabilities** (was 6 stdlib).~~
14. ~~**Truth pass (R8)**: P6/P10/P11 struck with shipped-where evidence; H9~~ done — H9 closed with dot/blank-import fixtures (lint/crossfile_imports_test.go); gap pinned as H9b; the stale 2026-10-02 report annotated
    ~~closed with dot/blank-import fixtures that **found a real gap**~~
    ~~(dot-imported bare constructors untraced — pinned, filed as H9b);~~
    ~~2026-10-02 report annotated with its v5 resolution.~~
15. ~~**R9 + Tier D**: hero-code.ts de-v4'd + guarded; 11 missing sub-module~~ done at `6e2bd5d`
    ~~release pages created; SECURITY.md v5-supported table;~~
    ~~`docs/MIGRATION_RUNBOOK.md` (from 3 real migrations); QUICKSTART Builder~~
    ~~section; config-explain discoverability (README + website);~~
    ~~COMPARISON.md pass 1; samber-linter hw-5 inline suppressions with~~
    ~~reasons; HTFC verdicts recorded in go-composable-business-types;~~
    ~~sub-modules reset to the documented dev shape (GOWORK=off verified ×7);~~
    ~~website builds 22 pages; closing report written and everything pushed.~~
16. ~~**README/website de-v4**: stability note, measured coverage, batteries~~ done — README stability note, coverage, batteries rows and the website quick-start and installation rewritten to v5 (12:00 report; same-day commits)
    ~~rows marked default-ON with `Without*` opt-outs, `RegisterTypeCodec`,~~
    ~~compile-verified Builder example; website quick-start + installation~~
    ~~rewritten (they taught v4 with pointer-flag code that never compiled).~~

## b) PARTIALLY DONE

1. ~~**New public API is stranded untagged.** `WithStrictPositionalArgs` /~~ done — stranded no more: the v5.1.0 tag 671c128 carries both options plus Builder thread-safety (proxy and pkg.go.dev verified)
   ~~`WithArgsPassthrough` landed AFTER the v5.0.0 tag — no consumer can~~
   ~~`go get` them. No v5.0.1/v5.1.0 cut; not mentioned in the closing report.~~
2. ~~**CHANGELOG stops at `[5.0.0]`.** Everything R3–R9 (new options, Builder~~ done — CHANGELOG now carries [5.1.0] and [5.2.0] sections cut from Unreleased at each release
   ~~thread-safety, guards, runbook, toolchain pin, SECURITY.md) is~~
   ~~unrecorded — `[Unreleased]` was left empty placeholder-only. Discipline~~
   ~~break against go-release Phase 2's "keep feeding Unreleased".~~
3. ~~**New options are undocumented in consumer docs.** SKILL.md, README's~~ done — both options documented in the README options table, the AGENTS.md Args gotcha (matrix pinned by cli_args_strict_test) and the shell-completion guide (A24)
   ~~CLI-options table, and AGENTS.md's Args gotcha were all written BEFORE~~
   ~~R4 and never gained the two new options. Public API without docs.~~
4. ~~**PR evidence contains unverified claims.** erraudit #15 claims~~ done — A05 executed evidence posted on both PRs 2026-11-11: erraudit 0 findings exit 0; timesheets 1 CG003 suppressed with reason, exit 0 at ce35390
   ~~"CG002 findings on this branch: 0" and timesheets #3 claims~~
   ~~"cmdguard-lint v0.3.0 on this branch: 0 findings" — neither linter was~~
   ~~actually run on those branches (the claims are logically implied by the~~
   ~~codemod rewrite, but not executed). That violates the verify-before-~~
   ~~filing discipline I apply to everyone else's claims.~~
5. ~~**CI never checked.** All verification was local. GitHub Actions on the~~ done — CI checked 2026-11-11: master legs green after each push; mid-session reds triaged and fixed; branch and tag rulesets active
   ~~v5-scaffold pushes, on both fleet PRs (erraudit's will likely be red —~~
   ~~the pre-existing BDD failure), and the website deploy workflow: status~~
   ~~unknown.~~
6. ~~**Fan-out verification skipped.** SKILL.md is consumed through the~~ done — fan-out verified 2026-11-21: check-skill-fanout green, 54 symlinks, no store pins (2026-11-21_13-10 report)
   ~~`~/.config/crush/skills/cmdguard` symlink; per the AGENTS.md norm I~~
   ~~should have verified the delivering layer after rewriting it~~
   ~~(`check-skill-fanout.sh` + read through the link). Not done.~~
7. ~~**Strict-args is mechanism-only.** The default flip is owner-gated~~ done — answered by shipping the opt-in in v5.1.0; the hard default flip stays owner-gated (ROADMAP Core Library bullet struck SHIPPED for the mechanism)
   ~~(guardrail #1) — correct call, but it means the footgun still exists by~~
   ~~default until an owner decision; only the opt-in exists.~~
8. ~~**samber-linter goal only half-met.** hw-5 suppressions added with~~ done — R6 satisfied via inline hw-5 rationales; the 1/3 coverage counter documented as tool design (12:00 and 17:30 reports); floor ambition not pursued
   ~~reasons, but the coverage counter is unchanged (1/3, framework~~
   ~~internals still listed as "uncovered") — suppressions gate findings,~~
   ~~not the ratchet math. The "floor measures domain services" ambition is~~
   ~~not achieved; it is a tool limitation I chose to document rather than~~
   ~~work around.~~
9. **COMPARISON.md audit is pass 1 of 3.** Date + v5-era sample + batteries **→ routed to ROADMAP Raw Ideas, the Port docs/COMPARISON.md to the website row**
   note only; the per-framework claim table (stars, feature rows) was not
   re-verified.
10. ~~**Website guide ports: 2 of ~16 pages** (quick-start, installation).~~ done — all ~16 pages ported in the 2026-11-11 website launch (01-33 report); guides/ carries the full v5 set
    ~~Fourteen guides (type-safe-flags, DI, error-handling, lifecycle,~~
    ~~sub-modules, custom-types, middleware, ...) are still v4-era prose.~~
11. ~~**BuildFlow migration unverified by its whole-repo lanes.** The~~ done — BuildFlow gate cleared 2026-12-08: full buildflow runs green including the golangci lane (2026-12-08 report)
    ~~pre-commit advisory skips golangci-lint (blocklisted lane) and its~~
    ~~full check-all; the migrated internal/cli files were built and tested~~
    ~~but not linted by BuildFlow's golangci config.~~
12. ~~**toolchain directive only in root go.mod.** Sub-modules still say~~ **Won't implement — superseded 2026-11-15 at 4e17924: toolchain pins dropped repo-wide; flake go_1_27 on PATH satisfies the directive (flake.nix).**
    ~~`go 1.27` with no toolchain floor; a per-module govulncheck would still~~
    ~~scan under the local 1.27.0 stdlib.~~
13. ~~**Toolchain verification used `GOTOOLCHAIN=go1.27.3 go run ...`** —~~ done — resolved: flake pins go_1_27 so a local-toolchain scan reproduces (flake.nix:30,43); A26 verdict 6/7 cleared at 1.27.3, GO-2026-6859 residual tracked in the 2026-11-11 20:43 report
    ~~i.e. the zero-vuln result depends on the toolchain being downloaded~~
    ~~on demand; a fresh environment with GOTOOLCHAIN=local would not~~
    ~~reproduce it until nixpkgs' go_1_27 is actually ≥ 1.27.3 (I did not~~
    ~~re-verify the nixpkgs version claim this session).~~
14. ~~**HTFC repo commit (D43) is local-only** — go-composable-business-types~~ done — pushed: go-composable-business-types origin/master sits at 14830d6, same as local HEAD, HTFC verdict note included
    ~~got the verdict note but I did not push that repo (not authorized this~~
    ~~session).~~
15. ~~**Hero snippet not compile-verified.** The README/SKILL snippets were~~ done — hero now single-sourced from hero-code.ts with a server-side highlighter plus a guide-sync leg; website build green (2026-11-11 01:33 report)
    ~~built and executed against the published tag; the new hero-code.ts~~
    ~~(Provide/Invoke/Scope shape) was eyeballed and website-built only.~~

## c) NOT STARTED (deliberate pulls not taken)

1. ~~Website guide ports ×14 (D36 cluster).~~ done — all 14 guides ported in the 2026-11-11 launch (guides/ carries type-safe-flags through migrating-from-cobra)
2. ~~Launch marketing & infra bundle body (D37): logo, OG image, Lighthouse~~ done — OG images per route and favicon landed in website/public/og; SECURITY.md table done release day; logo/FUNDING/CITATION/Lighthouse remainder lives in ROADMAP and TODO_LIST W12
   ~~pass, FUNDING, CITATION, lastmod, blog/Awesome/wiki, badges sweep —~~
   ~~only SECURITY.md's version table was touched.~~
3. ~~Doc-CI guards bundle (D38): check-dep-versions, semver check, godoclint~~ done — landed in pieces: dep-tables guard, pre-tag semver coherence check, markdownlint and lychee CI legs, per-push docs battery; the STATUS index is routed to its ROADMAP bullet; godoclint remains an idea
   ~~CI leg, markdownlint, lychee, STATUS index (my two guards were extra,~~
   ~~not this bundle).~~
4. L6 golangci module-plugin (gated on the Analyzer-bridge spike). **→ routed to TODO_LIST Lint Sub-Module section, the golangci-lint module-plugin distribution layer row**
5. FR enhancement batch (30 ROADMAP bullets) and misc harvest — pull-based, **→ routed to ROADMAP Flight Recorder Enhancements section, the enhancement-batch bullets**
   no consumer demand signal yet.
6. ~~D44 owner-gated items: branch policy execution, BuildFlow push, fleet~~ done — all three resolved 2026-11-11: master fast-forward at 359feb3, BuildFlow push completed, fleet soak via the 26/26 fleet sweep
   ~~soak. Blocked on answers, correctly not started.~~
7. ~~pkg.go.dev page verification for v5 (proxy .info was checked; the~~ done — pkg.go.dev renders v5.1.0 (and v4.3.1 with Deprecated banner) per the 17:30 report
   ~~rendered godoc page was not).~~
8. ~~Any fuzz-target execution or benchmark run around the release (counts~~ done — benchmarks now run per push in CI (ci.yml benchmark job); fuzz stays manual-only per the ROADMAP CI-fuzzing idea
   ~~verified, runtimes not).~~
9. ~~H9b fix (dot-import constructor tracing) — found, pinned, filed, not~~ done — H9b closed 2026-11-11: dot-imported bare constructors traced, gap test flipped to expect CG003 (17:30 report; shipped in lint v0.4.0)
   ~~fixed (Low, non-idiomatic pattern).~~

## d) TOTALLY FUCKED UP

Nothing shipped is broken — the release itself is solid and verified from
the published tag. But three things deserve the harsh label:

1. ~~**I repeated a confessed mistake.** The 08:32 audit explicitly confessed~~ done — lesson landed: the AGENTS.md lint section carries the Invocation gotcha and D13 keeps it load-bearing; a positional invocation now hard-fails (TestPositionalDirectoryIsRejectedInsteadOfIgnored)
   ~~"wasted fleet pass on bad CLI invocation" for cmdguard-lint — and in R2.3~~
   ~~I AGAIN ran `cmdguard-lint .` / `cmdguard-lint <path>` before discovering~~
   ~~(again) that the directory is the `--dir` FLAG of the `lint` subcommand.~~
   ~~The fix only became durable because the runbook now documents it; it~~
   ~~should have been in AGENTS.md's lint section since the audit. Memory~~
   ~~discipline failure: the lesson existed in a report, not in the context~~
   ~~that gets loaded.~~
2. ~~**Unverified claims written into two PR bodies** ("0 findings on this~~ done — closed by A05: executed evidence posted on both PRs 2026-11-11 (erraudit 0 findings; timesheets 1 suppressed finding, exit 0)
   ~~branch"). The statements are almost certainly true (the codemod rewrote~~
   ~~every import), but I did not run the linter on the branches before~~
   ~~asserting results. Evidence-block discipline collapses if the evidence~~
   ~~is inferred rather than executed.~~
3. ~~**Sequencing debt from the release cut.** Tagging at R1 was right (the~~ done — closed by the v5.1.0 cut (671c128) carrying options and docs, and the Unreleased discipline held through [5.2.0]
   ~~1% ships first), but I then built R4–R9 on top without (a) a follow-up~~
   ~~tag plan for the new public API, (b) feeding `[Unreleased]`, or (c)~~
   ~~updating the three consumer-facing docs for the new options. The result:~~
   ~~the tree's best work is invisible to consumers until someone remembers~~
   ~~to cut v5.1.0.~~

## e) WHAT WE SHOULD IMPROVE

1. ~~**Verify-by-execution for my own claims** — run the exact command before~~ done — applied: A05 executed evidence posted on both fleet PRs; assertion discipline recorded in the 2026-11-11 17:42 report
   ~~writing its result into any PR/report ("verified" means executed, not~~
   ~~inferred).~~
2. ~~**Post-push CI discipline** — every push/PR gets a `gh run watch`/status~~ done — applied: CI sweep, reusable lint workflow and branch/tag rulesets landed 2026-11-11 (17:30 report)
   ~~check; local batteries are necessary, not sufficient.~~
3. ~~**Durable lessons land in AGENTS.md, not reports.** The lint invocation~~ done — landed: the lint --dir gotcha in the AGENTS.md lint section; codemod version-pairing and templ traps in MIGRATION_v4_v5 Known traps; the flightrecorder contract in the AGENTS.md flightrecorder section
   ~~gotcha, the codemod version-pairing gotcha, and the~~
   ~~`WithFlightRecorder[T]` type-param gotcha all cost me a wasted pass each~~
   ~~and none are in the project memory file yet.~~
4. ~~**Keep `[Unreleased]` fed continuously** — every added API/behavior~~ done — applied: Unreleased fed and cut at v5.1.0 and v5.2.0; the SU1 row drained
   ~~writes its CHANGELOG line at the moment of the change, not at the next~~
   ~~release cut.~~
5. ~~**Tag or hold: decide API-vs-tag sequencing upfront** — if work continues~~ done — mechanized: scripts/pre-tag-check.sh (870bc1b) refuses unpushed HEAD and missing CHANGELOG sections; live-proven twice
   ~~past a tag, either cut a patch/minor promptly or keep new API behind an~~
   ~~internal branch.~~
6. ~~**Use the question tool for owner gates** instead of burying them in §g~~ done — applied: owner decisions recorded as D1-D14 in AGENTS.md; later sessions ran explicit owner-decision batches (2026-11-21 23:10 report)
   ~~sections of reports — the three open questions have now waited across~~
   ~~two reports.~~
7. ~~**Load the skill/fan-out checklist when touching SKILL.md** — repo edit +~~ done — applied: fan-out verified 2026-11-21 (check-skill-fanout green, 54 symlinks); the SU3 row drained
   ~~fan-out verification + guard script is a 3-step dance I did 1 of 3 of.~~
8. ~~**Extend new gates when writing them** — check-guide-sync already covers~~ done — applied: guide-sync grew to 6 legs including the hero single-source check (2026-11-21 13:10 report)
   ~~hero-code; the same treatment for website guides (D38 bundle) is now~~
   ~~cheap because the harness exists.~~

## f) NEXT — up to 50 things

**Fleet / release follow-through (highest leverage)**

1. ~~Merge or iterate erraudit PR #15 (CI status check first).~~ done — iterated: executed evidence posted as follow-up (0 findings, exit 0; A05); branch pushed at 197c0ad1
2. ~~Merge or iterate timesheets PR #3 (same).~~ done — iterated: A05 evidence posted (1 CG003 suppressed with reason directive, lint exit 0 at ce35390)
3. ~~Cut **v5.1.0** carrying the new options + Builder thread-safety + R3–R9~~ done at `671c128`
   ~~docs (publish-shape go.mods again, tag, proxy verify, release).~~
4. ~~Get owner answer: **flip the strict positional-args default** in v5.x —~~ done — answered: the opt-in shipped and tagged in v5.1.0; the default flip stays owner-gated and unrequested
   ~~mechanism + tests already shipped; flip is one line + one matrix row.~~
5. ~~Push BuildFlow's local v5-migration commits (§g2) and watch its CI.~~ done — pushed with the 2026-11-11 v4-retirement session; BuildFlow gate cleared 2026-12-08 with full green runs
6. ~~Check `gh run` status for cmdguard v5-scaffold pushes; fix any red legs.~~ done — CI legs green after each push; mid-session reds triaged and fixed (17:30 report)
7. ~~Verify the website deploy workflow picked up the v5 pages.~~ done — website live with smoke 30/30 (17:30 report); the CI deploy was made self-sufficient in the 20:43 report
8. ~~Verify pkg.go.dev renders the v5 package page (fetch + sanity-read).~~ done — pkg.go.dev renders v5.1.0 (17:30 report)
9. ~~Feed CHANGELOG `[Unreleased]` with the R3–R9 entries (item b2).~~ done — Unreleased fed and cut as [5.1.0]; later as [5.2.0]
10. ~~Document `WithStrictPositionalArgs`/`WithArgsPassthrough` in SKILL.md,~~ done — the README options table and AGENTS.md Args gotcha carry both options; shell-completion guide example added (A24)
    ~~README options table, AGENTS.md Args gotcha (item b3).~~
11. ~~Verify the SKILL.md fan-out link still resolves and serves the new~~ done — fan-out green 2026-11-21 (54 symlinks, no store pins); the SU3 row drained
    ~~content (`check-skill-fanout.sh` + read through the link) (item b6).~~
12. ~~Run cmdguard-lint v0.3.0 on the erraudit and timesheets branches and~~ done — real numbers posted as PR follow-ups (A05: 0 findings and 1 suppressed finding)
    ~~paste the real numbers into the PRs as follow-up comments (item b4).~~
13. ~~Run BuildFlow's full `nix run .#check-all` (golangci lane included) on~~ done — BuildFlow gate cleared 2026-12-08 with full buildflow runs green (12-08 report)
    ~~the migrated tree (item b11).~~
14. ~~Extend `toolchain go1.27.3` to the 7 sub-module go.mods (item b12).~~ **Won't implement — superseded at 4e17924 (2026-11-15): toolchain pins dropped repo-wide; flake go_1_27 satisfies the directive.**
15. ~~Add the cmdguard-lint `lint --dir` invocation gotcha to AGENTS.md lint~~ done — the Invocation gotcha sits in the AGENTS.md lint section; strict positional rejection pinned by a test
    ~~section (item e3, debt from the audit + this session).~~
16. ~~Record the codemod `v5 v4.2.1` pairing gotcha in AGENTS.md migration~~ done — version-pairing and templ traps recorded in MIGRATION_v4_v5 Known traps (A27)
    ~~section (it is in the runbook only today).~~
17. ~~Record the `WithFlightRecorder[T]` config-type-parameter gotcha in~~ done — the AGENTS.md flightrecorder section carries the WithFlightRecorder[T] contract
    ~~AGENTS.md flightrecorder section.~~
18. ~~Add a BuildFlow note about its repo-local `.cache/go-mod` stale-~~ **NOT-DO — the adjacent templ stale-pin trap is documented in MIGRATION_v4_v5 Known traps; the .cache/go-mod note itself was never harvested and has no row.**
    ~~extraction hazard (audit-log v0.12.1 templ mismatch).~~
19. ~~Re-verify nixpkgs `go_1_27` is ≥ 1.27.3 and note it in AGENTS.md so the~~ done — flake pins go_1_27 on PATH so a local-toolchain scan reproduces; the GO-2026-6859 residual is tracked in the 2026-11-11 20:43 report
    ~~govulncheck zero-vuln claim is reproducible with GOTOOLCHAIN=local.~~
20. ~~Compile-check the hero-code.ts snippet against the published tag~~ done — the hero is single-sourced from hero-code.ts with a server-side highlighter; the copy button cannot drift (01-33 report)
    ~~(scratch consumer) and assert it in a tiny test or the sync guard.~~
21. ~~Soak the fleet: after PR merges, run cmdguard-lint on erraudit +~~ done — fleet sweep 26/26 vet and lint clean at the v5.1.0 heads (17:30 report; verdicts doc in docs/planning)
    ~~timesheets at their new heads (the plan's fleet-soak gate).~~
22. ~~Check whether go-cqrs-lite / branching-flow / other Lars repos import~~ done — fleet inventory extended — 27 repos bumped, 26 swept (17:30 report)
    ~~cmdguard (extend the fleet inventory beyond the 4 smoke targets).~~

**Docs truth (trust)**
23. ~~Website guide ports: type-safe-flags, dependency-injection, error-~~ done — all 14 guides ported in the 2026-11-11 launch (01-33 report)
~~handling, lifecycle, sub-modules, custom-types, middleware,~~
~~config-files, rich-output, flow-context, shell-completion, audit-log,~~
~~plugins, migrating-from-cobra (14 pages, one slice each).~~
24. ~~Extend check-guide-sync mappings as pages are ported (per-page pairs).~~ done — guide-sync green at 6 legs including the hero check (2026-11-21 13:10 report)
25. COMPARISON.md pass 2: re-verify the claims table (stars, feature rows) **→ routed to ROADMAP Raw Ideas, the Port docs/COMPARISON.md to the website row**
against current upstreams.
26. COMPARISON.md pass 3: add v5-defaults column notes (batteries ON). **→ routed to ROADMAP Raw Ideas, the Port docs/COMPARISON.md to the website row**
27. ~~api-reference.mdx: sample-code audit (it was only link-fixed).~~ done — verified 2026-11-11: zero v4-era idioms in api-reference.mdx (254 lines; grep clean for v4/SetConfig/CommandInfo/TypeHandler)
28. ~~Website changelog.mdx: add the v5.0.0 section (currently ends at v4).~~ done — website changelog.mdx carries v5.0.0 and v5.1.0 sections (changelog.mdx:9,31); the next cut is tracked by the R14 row
29. ~~Feed FEATURES.md: new v5 facts (Builder, flips, new options, guards).~~ done — FEATURES.md carries the v5 surface (rebuilt 2026-11-11; SU2-class refresh continued)
30. ~~Docs: mark MIGRATION_v4_v5.md as also covered by MIGRATION_RUNBOOK.md~~ **done 2026-12-30 — the guide now opens with a pointer to docs/MIGRATION_RUNBOOK.md (cross-link added, both directions covered).**
~~(link both directions).~~
31. ~~Add SECURITY.md to the website (rendered page + related-tools link).~~ **NOT-DO — never rendered as a website page; the contact surface shipped as .well-known/security.txt instead (2026-12-10).**
32. ~~pkg/version: consider stamping `Version` from the tag in release builds~~ **Won't implement — considered and declined: the VCS-stamp design stands (pkg/version precedence chain); nothing injects a tag string today.**
~~(today it reports VCS short-rev; the tag exists but is unused at~~
~~runtime).~~

**Quality / hardening leftovers**
33. ~~H9b: trace dot-imported bare constructors in cmdguard-lint (fixture~~ done — H9b closed 2026-11-11 (dot-import tracing, gap test flipped); shipped in lint v0.4.0
~~already pins the flip).~~
34. Fuzz smoke: run each of the 7 fuzz targets for 30s around the release. **→ routed to ROADMAP Flight Recorder Enhancements section, the CI fuzzing row**
35. Benchmarks: run the 26 benchmarks on the v5 tree, record a baseline **→ routed to TODO_LIST Drain backlog section, the PERFORMANCE.md freshness pass post-v5: re-run the benchmarks on a quiet machine row**
(post-flip perf numbers exist nowhere).
36. ~~Race-test the sub-modules' middleware under repeated Execute (only~~ **NOT-DO — never pulled; the per-push race battery covers middleware tests, but no dedicated repeated-Execute middleware race test exists — needs a row.**
~~flightrecorder got the survives-Execute test).~~
37. ~~`WithoutBatteries` doctor-absence is tested; add the consumer-wins~~ **NOT-DO — never added; no doctor or version collision matrix rows exist in AGENTS.md or the core tests — needs a row.**
~~matrix row for `doctor`/`version` name collisions under batteries.~~
38. ~~Samber-linter: propose upstream coverage-counter honoring of~~ **Won't implement — declined: the counter design is documented as a tool limitation instead (12:00 and 17:30 reports); no upstream proposal opened.**
~~suppressions (or a `--coverage-exclude` flag) so the floor can measure~~
~~domain services (R6.5's blocked ambition).~~
39. ~~Wire `check-dep-tables.sh` + `check-guide-sync.sh` into the GitHub CI~~ done — both guards run in CI via the nix-check job (flake check executes check-all including guide-sync and dep-tables); the per-push docs battery also runs
~~lint leg too (currently check-all only).~~
40. ~~Root go.mod: consider whether the release-shape sibling pins should be~~ **Won't implement — superseded by D12 (keep real sibling pins; documented deviation in AGENTS.md) plus pre-tag-check.sh mechanizing the release ritual.**
~~re-cut per release automatically (script the publish-shape dance to~~
~~kill the manual multi-step ritual).~~

**Growth / Tier D pulls**
41. ~~SECURITY.md rendered on the website + SECURITY.md contact policy review.~~ done — the contact surface shipped as .well-known/security.txt (2026-12-10); the SECURITY.md v5 table is in place since release day
42. ~~Logo + OG image (D37 headline items).~~ done — per-route OG images shipped in website/public/og plus favicon.svg; a dedicated shield logo remains a ROADMAP idea
43. FUNDING.yml + CITATION.cff (D37). **→ routed to ROADMAP, the .github/FUNDING.yml row in the early-July harvest cluster (CITATION.cff bullet adjacent)**
44. Lighthouse pass on the deployed site (D37). **→ routed to TODO_LIST Website Follow-ups section, the W12 row**
45. ~~check-dep-versions guard (D38 first slice — flags stale `// indirect`~~ done — landed as scripts/check-dep-tables.sh (go.mod-derived tables) at fba9a1f, wired into check-all; templ trap documented
~~pins like the auditlog/templ class that bit BuildFlow today).~~
46. ~~Semver-tag consistency guard (D38: tag ↔ CHANGELOG section ↔ release~~ done — scripts/pre-tag-check.sh (870bc1b) enforces tag and CHANGELOG coherence pre-tag; live-proven twice
~~page existence in one check — H7 would have been automated).~~
47. ~~markdownlint + lychee CI legs (D38).~~ done — lychee legs in links.yml; markdownlint-cli2 rules in the website workflow
48. STATUS index page for docs/status (D38). **→ routed to ROADMAP, the docs/STATUS.md index row in the early-July harvest cluster**
49. L6 Analyzer-bridge spike study (gate for the golangci module-plugin — **→ routed to TODO_LIST Lint Sub-Module section, the golangci-lint module-plugin distribution layer row**
read go-humanize-linter's `lint/plugin/` first; do not half-ship).
50. ~~Owner-decision batch (D44): branch policy, BuildFlow push, strict-args~~ done — owner batch executed 2026-11-11 (branch policy and BuildFlow push resolved; strict-args mechanism shipped in v5.1.0; decisions D1-D14 in AGENTS.md)
~~default, CHANGELOG backfill fold — one answer unblocks four items.~~

## g) QUESTIONS (I cannot figure these out myself)

1. ~~**Branch policy for v5:** master still carries the v4 line. Should~~ done — answered 2026-11-11: master fast-forwarded to v5-scaffold (359feb3); the residual branch-fate note moved to ROADMAP Open Questions
   ~~`v5-scaffold` become the new master (fast-forward/merge), or does v5~~
   ~~development continue on this branch indefinitely with master frozen at~~
   ~~v4.2.1? This decides where v5.1.0 tags from and whether the fleet PRs'~~
   ~~base branches are even right.~~
2. ~~**BuildFlow push authorization:** the v5-migration commits are local~~ done — answered 2026-11-11: the BuildFlow migration was pushed (queue item struck in the 12:00 report; the owner execute-directive lifted the gate)
   ~~(through 789625788 + tidy settlements). Push directly to BuildFlow~~
   ~~master now, or hold for your review? (§g2 from the 08:32 audit is still~~
   ~~unanswered.)~~
3. ~~**Strict positional-args default:** may I flip leaf commands to reject~~ done — answered: shipped as opt-in in v5.1.0; the default stays passthrough (owner-gated)
   ~~undeclared positionals BY DEFAULT in the next v5.x (with~~
   ~~`WithArgsPassthrough()` as the opt-out), or does the default stay~~
   ~~passthrough? The mechanism, opt-out, and pinning tests are already~~
   ~~shipped — this is purely the owner call the guardrail requires.~~

---

**Wait state:** per instruction — report written, work paused. The three §g
questions above are the only things blocking the next block of work (items
1–5 and 50 in the f-list).
