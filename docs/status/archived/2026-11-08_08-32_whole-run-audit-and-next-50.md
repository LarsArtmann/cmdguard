# Full Status — Whole-List Run: Done, Partial, Missed, Fucked-Up (2026-11-08 08:32)

> **Live remainder:** archived 2026-12-30 (cadence: past the 45-day age limit). Every numbered
> item carries an inline verdict (annotation pass of 2026-12-30): 69 done with a landing commit,
> 6 NOT-DO with their reasons; two items stay routed to living `TODO_LIST.md` rows ("golangci-lint
> module-plugin distribution layer" (L6) and "PERFORMANCE.md freshness pass post-v5" (DC1)).

> **What this is.** The comprehensive post-run report the run itself owes you:
> everything fully done, partially done, not started, genuinely fucked up,
> what to improve, and the ranked next list. Companion to
> [08-04_whole-list-execution-v5-verified.md](2026-11-08_08-04_whole-list-execution-v5-verified.md)
> (the closing report — this one is the honest audit OF that run).
> Branch: `v5-scaffold` (local, unpushed). Everything below is from this
> session's run only.

---

## a) FULLY DONE (verified this session)

1. ~~**Scaffold reds closed** — ERROR_REFERENCE regenerated (v5/TypeCodec~~ done — landed at `56fd69b` and held: the generated reference is byte-pinned today by the sentinel-count tripwire (CHANGELOG [5.2.0])
   ~~drift), lint `walk_test` v5 expectations, `TestHuhPrompter_*` renames.~~
2. ~~**Default flips ON with opt-outs (B1.4–B1.6)** — strict validation,~~ done — landed at `56fd69b`; CHANGELOG [5.0.0] pins the flips and core/cli_defaults_matrix_test.go still pins the full matrix
   ~~signal handling + graceful DI shutdown, strict config keys, batteries~~
   ~~bundle; `Without*` × 6 + `WithBatteries()` restore, all pinned by~~
   ~~`cli_defaults_matrix_test.go`.~~
3. ~~**Two root-cause bugs fixed** — stale cobra subcommand ctx across~~ done — landed at `56fd69b`; CHANGELOG [5.0.0] carries both fixes (graceful-shutdown semantics, repeated-Execute invariants) and AGENTS.md Key Gotchas documents both today
   ~~executions (`CLI.execCtx` + per-Execute flowCtx rebuild) and per-execution~~
   ~~DI shutdown (now signal-path-only). Both have contract tests; AGENTS.md~~
   ~~documents both gotchas.~~
4. ~~**Builder (B1.3/M12)** — `Builder[T]` + `Add`/`AddParent`/`Try`/`Check`/~~ done — landed at `56fd69b` (CHANGELOG [5.0.0] Builder registration); examples/taskctl still builds on it
   ~~`Build`; taskctl migrated (error ladder gone), same suite green.~~
5. ~~**B1.11 + C4** — dead `TODO(v5)` godox exclusion removed; all dead~~ done — landed at `56fd69b`; the CHANGELOG [5.0.0] Fixed block records the exclusion cleanup and the lint CurrentMajor v5 flip
   ~~`pkg/cmdguard/v2/*` exclusions removed; v4 lint-config paths → v5;~~
   ~~ireturn allow-list `TypeCodec`.~~
6. ~~**B2 codemod + migration guide** — `docs/migration_v4_v5/codemod.sh`~~ done — codemod plus guide live in docs/migration_v4_v5/ (CHANGELOG [5.0.0] Migration kit), hardened by the round-trip harness at `c13c484`
   ~~(paths, aliases, renames, manual-follow-up flags) +~~
   ~~`docs/MIGRATION_v4_v5.md`; **erraudit dry-run: full suite green against~~
   ~~local v5**; timesheets committed-HEAD cmd packages green.~~
7. ~~**Tier C complete** — C1 (via dry-runs), C2 (QUICKSTART + TUTORIAL → v5~~ done — each strand landed in v5.0.0 (CHANGELOG [5.0.0]: QUICKSTART/TUTORIAL teach v5, the empty-config startup crash is fixed, samber baseline ratchet) and the guide guard is mechanized at `15b04be`
   ~~with batteries/describe/hints/runtime-tag sections), C3 (koanf edge tests:~~
   ~~TOML datetimes, YAML anchors/merge, int-vs-float64, empty files — found~~
   ~~and FIXED the empty-JSON startup crash), C4, C5/C6 (verified covered by~~
   ~~construction), C7 (samber-linter baseline committed + check-all ratchet),~~
   ~~C8 (CLI dedupe + Scope delegation), C9 (drift tests run in CI), C10~~
   ~~(cancellation tests + `do.HealthcheckerWithContext` guard for CLI).~~
8. ~~**Tier D bounded slices** — D18 (README/doc.go healthcheck text), D19~~ done — outcomes recorded and durable: 11 missing sub-module release pages plus the SECURITY.md v5 table (2026-11-08_12-25 report a15); the v4.0.0 and v4.0.1 pages still serve (gh release view, 2026-12-30)
   ~~(already real), D22 (GH release pages v4.0.0 + v4.0.1 created), D26~~
   ~~(nixpkgs go 1.27.3 — already satisfied), D33 (gopls verdict recorded),~~
   ~~D34 (git-town values recorded), D38 (svg fresh + examples/README loop),~~
   ~~D39 (00-11 HTML archived).~~
9. ~~**Docs purge ritual** — 43 struck rows removed from TODO_LIST, substance~~ done — the purge trail is preserved as the Housekeeping purge lines in CHANGELOG (CHANGELOG.md:535) and the TODO_LIST rows were re-annotated the same day
   ~~preserved in CHANGELOG `[Unreleased] → Housekeeping`; 8 TODO_LIST rows~~
   ~~annotated with fresh evidence.~~
10. ~~**CG002 corpus re-verify (corrected run)** — erraudit 12×CG002,~~ done — re-dogfooded on the final tree before tagging lint/v0.3.0 (v5 tree 0 findings, erraudit 12, timesheets 15 plus the known CG003; 2026-11-08_12-25 report a2)
    ~~timesheets 15×CG002 + 1×CG003 (known TP), gsl/bf clean, probe fires:~~
    ~~zero false positives with `CurrentMajor = "v5"`.~~

## b) PARTIALLY DONE

1. ~~**AGENTS.md parity** — gotchas/nolints updated (3 surgical spots) but the~~ done — landed at `0e424fd` that morning (21 v4 refs down to 5 legitimate historical ones; 2026-11-08_12-25 report a5) and owner decision D13 keeps the file load-bearing (AGENTS.md:287)
   ~~file still carries **21 `v4` references** (Quick Start, structure tree,~~
   ~~test counts, coverage %) — it describes the v4 tree while the branch is~~
   ~~v5. Future sessions get partial lies.~~
2. ~~**Docs vs website split-brain** — `docs/QUICKSTART.md`/`TUTORIAL.md` now~~ done — landed at `15b04be` (first website v5 rewrite) and completed by the 2026-11-11 launch: 16 pages teach v5, live at cmdguard.lars.software (2026-11-11_01-33 report); the guide-sync gate holds the pair
   ~~teach v5; the **website copies** (`website/src/content/.../quick-start.mdx`~~
   ~~etc.) still teach v4. Intentionally left (M16) but the disagreement is~~
   ~~now live inside one repo.~~
3. ~~**samber-linter CI** — wired into flake `check-all` with the committed~~ **NOT-DO — still open and deliberate: the CI legs carry plain build/test/race plus the flake check, none runs the samber step (checked 2026-12-30); needs a TODO row — proposal: a samber-linter leg in ci.yml off the flake dev shell.**
   ~~baseline (33% floor), but with presence-detection: **GitHub Actions has no~~
   ~~samber-linter step** (not a flake input; CI doesn't run check-all).~~
4. ~~**`-race` coverage of the newest tests** — the race battery ran BEFORE~~ done — closed by the end-of-day rerun: check-all carries the full race suite across all 8 modules on the final tree (2026-11-08_12-00 report final gates; re-proven 2026-11-11 17:30 A01)
   ~~Builder/koanf/shutdown-redesign landed; the final battery ran plain tests.~~
   ~~New code (Builder, execCtx change, shutdown redesign, koanf loader skip)~~
   ~~has never raced. (See d2.)~~
5. ~~**`check-all` end-to-end** — I ran its components (build/test/lint/flake/~~ done — ran for real the same day: check-all end-to-end green on the final tree before the v5.0.0 tag, workspace-aware tidy leg included (2026-11-08_12-00 report R1)
   ~~docs-gates) manually but never `nix run .#check-all` itself, which adds~~
   ~~the workspace-aware `go mod tidy` gate. go.sum drift from the daemon is~~
   ~~therefore unverified.~~
6. ~~**lint module on the branch** — `CurrentMajor = "v5"` works and the~~ done — done that day: lint/v0.3.0 tagged and proxy-served on release shape (2026-11-08_12-00 report R2); the loop repeated for lint/v0.4.0 on 2026-11-21
   ~~corpus re-verified, but the lint go.mod is in dev shape (unversioned~~
   ~~replace); the release-shape + re-release + BuildFlow bump loop for a~~
   ~~`lint/v0.3.0` (tracking v5) has not started.~~
7. ~~**CG002 dogfood binary** — the fleet re-verify used a binary built early~~ done — moot — the fresh build was re-dogfooded before the lint/v0.3.0 tag (2026-11-08_12-25 report a2) and every later lint release repeats the dogfood
   ~~in the session; later lint changes (none behavioral) mean the recorded~~
   ~~run is from a slightly stale build.~~

## c) NOT STARTED (open by design or deferral)

1. ~~**v5.0.0 release itself** — tag, GH release, proxy verify, publish-shape~~ done — shipped at `56fd69b` that afternoon: tag plus 6 coordinated sub-module tags proxy-served, GH release published, scratch consumer verified, real sibling pins, BuildFlow migrated, fleet migrations opened as PRs (2026-11-08_12-00 report R1/R2)
   ~~go.mods (real pin + version-scoped replaces per the 2026-11-02 playbook),~~
   ~~BuildFlow consumer bump, fleet migration (real repos, not /tmp dry-runs).~~
2. ~~**Website v4 → v5 sweep (M16)** — ~100 non-Go v4 references in~~ done — the full website port landed 2026-11-11 (14 guides plus 6 new pages, 120 v4 occurrences cleared, live at cmdguard.lars.software; 2026-11-11_01-33 report)
   ~~`website/`, plus README residuals I did not sweep (I only fixed two~~
   ~~healthcheck lines + flipped code samples in passing).~~
3. ~~**Website guide ports, marketing bundle, doc-CI guards, FR enhancement~~ done — landed in slices: guide ports and site launch 2026-11-11 (2026-11-11_01-33), site CI deploy 2026-11-11_20-43, marketing surface via the 41-review adoption overhaul in CHANGELOG [5.2.0]; the residue lives in the TODO_LIST Website Follow-ups rows
   ~~batch, misc harvest** — untouched (Tier D pull-based by plan).~~
4. ~~**ROADMAP candidates never written down** — NewApp-on-Builder signature~~ done — both candidates written into ROADMAP Raw Ideas (ROADMAP.md:172 NewApp-on-Builder; ROADMAP.md:178 strict positional-args, shipped riding v5.1.0)
   ~~question; strict-args default for subcommands (the silent-positional-arg~~
   ~~footgun I hit myself). Said "ROADMAP candidate" twice, added nothing.~~
5. ~~**L6 Analyzer-bridge spike** — untouched (explicitly do-not-half-ship).~~ **NOT-DO — deliberately unstarted (do-not-half-ship), still tracked in the living lint row.** **→ routed to TODO_LIST.md Lint Sub-Module (`lint/`) section, the "golangci-lint module-plugin distribution layer" row**
6. ~~**S2 beyond the check** — toolchain is already 1.27.3; nothing to do, but~~ done — verified current: no incident-era pin comment remains in flake.nix (the go_1_27 wrap comment at flake.nix:40-44 is current); the nixpkgs bump deferral is recorded in the 2026-11-11_17-30 report A26
   ~~the nixpkgs pin comment in flake.nix still references the older incident~~
   ~~unchanged.~~

## d) TOTALLY FUCKED UP (honest list)

1. ~~**Forgot item 14 of the 03:56 report's own next-steps: update~~ done — rewritten at `0e424fd` the same morning with source anchors re-verified against the v5 tree (2026-11-08_12-25 report a5), later pinned by the sentinel-count tripwire (CHANGELOG [5.2.0])
   ~~`.agents/skills/cmdguard/SKILL.md` for v5.** It still carries 12 `v4`~~
   ~~references and source-line-anchored flag-scoping docs that now rot. I~~
   ~~READ that list at session start and executed items 1–13 but skipped 14~~
   ~~without a trace.~~
2. ~~**The final battery dropped `-race`.** I added Builder, the execCtx~~ done — corrected the same day — the closing battery became check-all end-to-end including the full race suite across all 8 modules (2026-11-08_12-00 report final gates)
   ~~change, the shutdown redesign, and the koanf skip AFTER the only race~~
   ~~run of the session. "All green" in the closing report is true for the~~
   ~~plain suite but oversells the concurrency verification.~~
3. ~~**Never ran the actual hard wall.** `nix run .#check-all` (which includes~~ done — check-all ran end-to-end green on the final tree before the tag (2026-11-08_12-00 report R1) and scripts/pre-tag-check.sh now enforces the release battery per tag (CHANGELOG [5.2.0])
   ~~the workspace-aware tidy gate) was not executed end-to-end; I~~
   ~~recomposed it from parts and called it a battery. The pre-commit wall~~
   ~~would have been the authority.~~
4. ~~**CHANGELOG staleness I read and ignored** — line 38 of the Unreleased~~ done — fixed — the regen path names pkg/cmdguard/v5 today (CHANGELOG.md:439); no v4 test path remains in the file
   ~~block still says `go test ./pkg/cmdguard/v4 -run~~
   ~~TestErrorReferenceDoc…`; on this branch that path does not exist. I~~
   ~~looked right at that block (several times, for the purge entry) and left~~
   ~~it.~~
5. ~~**"ROADMAP candidate" said, never done** — twice I flagged a ROADMAP~~ done — both bullets written into ROADMAP Raw Ideas (ROADMAP.md:172 and 178)
   ~~addition (NewApp-on-Builder, strict-args default) and moved on without~~
   ~~writing a line. The memory rule says write it at the moment of discovery.~~
6. ~~**Wasted a full corpus run on a bad invocation** — the first CG002~~ done — ticketed and shipped — WithStrictPositionalArgs plus WithArgsPassthrough in v5.1.0 (CHANGELOG [5.1.0]); the silent default flip stays deliberately owner-gated (core/cli_args_strict_test.go:80 pins the passthrough default)
   ~~fleet pass linted cmdguard itself because the CLI silently ignored a~~
   ~~positional arg (`--dir` required). I nearly recorded "0 findings, no~~
   ~~FP" as a PASS before probing. The silent-acceptance is itself a UX bug I~~
   ~~noted but did not ticket anywhere durable.~~
7. ~~**grep hygiene** — one unscoped `grep -rn Healthcheck` walked the entire~~ **NOT-DO — process slip with no repo artifact to change; the lesson stands recorded here: scope every recursive grep before it runs.**
   ~~tree including `website/node_modules` and dumped a huge blob into~~
   ~~context. Costly, avoidable, self-inflicted.~~

## e) WHAT WE SHOULD IMPROVE

1. ~~**Run the authoritative gate, not a recomposition of it.** If~~ done — adopted — check-all end-to-end is the closing battery since that day (2026-11-08_12-00 final gates) and scripts/pre-tag-check.sh re-runs the release gates per tag (CHANGELOG [5.2.0])
   ~~`check-all` is the wall, the final battery should BE `nix run~~
   ~~.#check-all` (+ docs-gates), not a hand-picked subset.~~
2. ~~**Race-last rule**: any session that adds concurrency-adjacent code~~ done — structural — check-all carries the race suite across all modules so the closing battery always races the final tree (AGENTS.md test commands; 2026-11-11_17-30 report A01)
   ~~should end with `-race` after the last code change, not reuse an earlier~~
   ~~green run.~~
3. ~~**Checklist inheritance**: when resuming a prior report's numbered~~ **NOT-DO — never durably encoded; needs a TODO row — proposal: one AGENTS.md session-ritual line requiring every numbered next-step of a resumed report to enter the todo tool.**
   ~~next-steps, carry EVERY number into the todo tool, not the ones that look~~
   ~~big (item 14 was small and got dropped exactly because it looked small).~~
4. ~~**"ROADMAP candidate" is not a write operation** — add the bullet or do~~ done — honored that day — both ROADMAP bullets written (ROADMAP.md:172, 178) and every later owner decision encoded in the AGENTS.md Owner decisions section
   ~~not use the phrase.~~
5. ~~**Codemod should be validated by round-trip**: run codemod → build →~~ done — landed at `c13c484` — docs/migration_v4_v5/roundtrip.sh plus fixture: a v4.2.1 consumer migrates, compiles, runs, lints clean against the published v5
   ~~`cmdguard-lint` on the result (it would have caught the~~
   ~~`pkg/cmdguard/v4` straggler BEFORE I built, not after).~~
6. ~~**Silent positional args**: cmdguard subcommands should default to~~ done — shipped as the opt-in pair in v5.1.0 (CHANGELOG [5.1.0]); the hard default flip is pinned as deliberately not flipped (core/cli_args_strict_test.go:80) and stays a ROADMAP idea
   ~~`WithExactArgs`/arg-count validation unless opted out — the footgun cost~~
   ~~me a wasted fleet pass and would cost consumers worse.~~
7. ~~**docs/ vs website/ drift needs a guard**: same-name guides in two trees~~ done — landed at `15b04be` — scripts/check-guide-sync.sh, since rebuilt on the 6-leg check-docs-api.py truth gate (flake.nix)
   ~~with no sync check is the next silent-drift class (stale-ref guard bundle~~
   ~~already routes this — prioritize it).~~
8. ~~**AGENTS.md is load-bearing**: on a branch that changes the module path,~~ done — landed at `0e424fd` — AGENTS.md rewritten the same morning, and owner decision D13 locks it load-bearing (AGENTS.md:287)
   ~~AGENTS.md parity is not "docs later" — it is the context every future~~
   ~~session reads. Do it in the same commit as the rename, not after.~~

## f) NEXT 50 (ranked, ≤12-min slices unless noted)

**Release-critical (v5.0.0)**

1. ~~Fix CHANGELOG Unreleased stale regen path (`v4` → `v5`) (2m).~~ done — landed — the Unreleased block was cut into the [5.0.0] section at `43106f0` and the regen path names pkg/cmdguard/v5 today (CHANGELOG.md:439)
2. ~~AGENTS.md full v5 parity pass: paths, tree, counts, coverage %, module~~ done — landed at `0e424fd` that morning — full v5 parity (21 v4 refs down to 5 legitimate historical; 2026-11-08_12-25 report a5)
   ~~table (30m).~~
3. ~~`.agents/skills/cmdguard/SKILL.md` v5 update: import path, renames,~~ done — landed at `0e424fd` — import path, renames, flips, re-anchored source lines (2026-11-08_12-25 report a5); later pinned by the sentinel-count tripwire (CHANGELOG [5.2.0])
   ~~flips, flag-scoping source lines (30m).~~
4. ~~Add 2 ROADMAP bullets: NewApp-on-Builder; strict positional-args default~~ done — both bullets in ROADMAP Raw Ideas (ROADMAP.md:172, 178)
   ~~(5m).~~
5. ~~Run `nix run .#check-all` end-to-end; fix whatever the tidy gate finds~~ done — end-to-end green on the final tree before the tag, tidy leg included (2026-11-08_12-00 report R1)
   ~~(15m).~~
6. ~~Full `-race` battery on the final tree (including Builder/koanf/shutdown)~~ done — full race battery across all 8 modules inside check-all on the final tree (2026-11-08_12-00 final gates)
   ~~(10m).~~
7. ~~Publish-shape `go.mod` files for root + 7 sub-modules (real pin + version-~~ done — landed at `56fd69b` — real sibling pins on the tag commit plus coordinated sub-module tags (schema/v0.1.0 first tag), all proxy-served (2026-11-08_12-00 R1); shape re-verified from a scratch consumer 2026-11-11 (17-30 report a6)
   ~~scoped replaces) (20m).~~
8. ~~Tag `v5.0.0` annotated; push; proxy-verify via scratch consumer (15m).~~ done — landed at `56fd69b` — annotated tag pushed and proxy-verified through a scratch consumer: build, describe contract, batteries ON, opt-out (2026-11-08_12-00 R1)
9. ~~GH release page v5.0.0 from MIGRATION + CHANGELOG (10m).~~ done — GH release page v5.0.0 published with the migration guide as notes, marked latest (2026-11-08_12-00 R1; gh release view 2026-12-30)
10. ~~Re-release `lint/v0.3.0` with release-shape go.mod (CurrentMajor=v5~~ done — lint/v0.3.0 tagged, proxy-served, released; CurrentMajor v5 dogfooded on the v5 tree and erraudit before tagging (2026-11-08_12-00 R2)
    ~~already in) (20m).~~
11. ~~BuildFlow: bump cmdguard input + lint require; vendorHash; wiring tests;~~ done — BuildFlow migrated to v5 (codemod, v5.0.0 pins, flake input pinned to lint/v0.3.0, vendorHash cycle, suites green) and pushed 2026-11-11 (2026-11-08_12-00 R2 plus its owner-gated queue item 1)
    ~~`docs --check`; fleet smoke (40m).~~
12. ~~Fleet migration for real: erraudit + timesheets codemod → PRs (60m).~~ done — erraudit PR #15 and timesheets PR #3 opened 2026-11-08 (docs/MIGRATION_RUNBOOK.md), then the fleet-wide v5.1.0 bump pushed 27 repos (2026-11-11_17-30 report a11)
13. ~~`submodule-smoke.yml` sanity: workflow paths vs branch layout (10m).~~ done at `3c4d64d` (`.github/workflows/submodule-smoke.yml`: the external-resolve job pins the `cmdguard/v5` replace/require — landed 06:19 the same morning, before this report; the `glamour, prompts, spinner, telemetry` matrix matches the root layout; re-checked today with zero stale `cmdguard/v4` refs under `.github/`, and the job was green on master per docs/status/2026-11-21_07-31 line 5)
14. ~~Push decision for `v5-scaffold` branch + BuildFlow local commits~~ done — landed at `359feb3` — v5-scaffold pushed and fast-forwarded to master 2026-11-11 with the BuildFlow commits; the residual branch-fate question lives in ROADMAP Open Questions
    ~~(owner-gated) (5m).~~

**Correctness / hardening**
15. ~~Ticket + implement strict positional-args default for cmdguard~~ done — shipped as the opt-in mechanism in v5.1.0 (CHANGELOG [5.1.0] WithStrictPositionalArgs/WithArgsPassthrough); the default flip stays owner-gated and pinned (core/cli_args_strict_test.go:80)
~~subcommands (the silent-ignore footgun) (30m).~~
16. ~~Race-stress test for `Builder` (parallel Add from goroutines) (20m).~~ done at `e3f80dd` (`TestBuilder_ConcurrentAdds_AreRaceFree`: 16 goroutines x 8 parallel `Add` + `Check` on one `Builder`, then `Build`; pkg/cmdguard/v5/cli_args_strict_test.go:107)
17. ~~Race test for repeated `ExecuteWithArgs` + signal-cancel interleaving~~ done — landed at `e3f80dd` — TestRepeatedExecute_InterleavedSignalCancel_IsRaceFree (core/cli_args_strict_test.go:195) races repeated ExecuteWithArgs against signal cancel
~~(20m).~~
18. ~~`KoanfLoader.LoadedPath` after empty-file skip: assert it stays empty~~ done — landed at `e72651f` — TestKoanfLoader_LoadedPath_EmptyFileIsAbsent asserts LoadedPath stays empty across empty, whitespace-only, and missing files (pkg/cmdguard/v5/cli_hardening_test.go:15)
~~(5m).~~
19. ~~Samber-linter: suppression/config for framework-internal services so the~~ done — landed at `6e2bd5d` — hw-5 inline suppressions with reasons on the two ProvideValue sites (core/cli.go:278, 296); the domain-services-only floor is a documented tool limitation (2026-11-08_12-25 report b8)
~~baseline measures domain services, not `*T`/FlagRegistry (15m).~~
20. ~~Wire samber-linter into GitHub Actions (needs flake input or install~~ **NOT-DO — open, nothing replaced it — the CI legs carry no samber step (checked 2026-12-30); needs a TODO row — proposal: a samber-linter leg in ci.yml off the flake dev shell.**
~~step) (30m).~~
21. ~~`describe` golden: review the FULL regenerated diff (I reviewed ~60 of 108 lines) (10m).~~ done at `6284090`: golden re-pinned, guarded by `TestDescribe_GoldenFixtureByteStable`
22. ~~Add `WithConfigExplainCommand` mention to QUICKSTART config section~~ **NOT-DO — open bounded work — the QUICKSTART still carries no explain mention (grep 2026-12-30); the pointer exists in README and the website config-files guide; needs a TODO row — proposal: one config-explain paragraph in the QUICKSTART config section.**
~~(10m).~~
23. ~~Codemod round-trip test: fixture tree → codemod → build+lint green~~ done — landed at `c13c484` — docs/migration_v4_v5/roundtrip.sh plus the roundtrip fixture: migrate, compile, run, lint clean
~~(30m).~~
24. ~~`codemod.sh`: `chmod +x` + shellcheck pass (5m).~~ done — docs/migration_v4_v5/codemod.sh is mode 100755 and shellcheck reports nothing (2026-12-08)
25. ~~Bounded-args footgun in dogfood CLI: add arg validators to~~ **NOT-DO — open bounded work — the dogfood lint and rules commands carry no arg validators (lint/cmd/cmdguard-lint/main.go, checked 2026-12-30); needs a TODO row — proposal: WithStrictPositionalArgs on both dogfood commands.**
~~`lint`/`rules` commands (10m).~~

**Docs / drift guards**
26. ~~Website QUICKSTART/TUTORIAL v5 rewrite (M16 first slices) (2×12m).~~ done — landed at `15b04be` — quick-start and installation rewritten to v5; the full 14-guide port followed 2026-11-11 (2026-11-11_01-33 report)
27. ~~Stale-ref guard: docs/ vs website/ same-name-guide sync check (30m).~~ done at `15b04be` (`scripts/check-guide-sync.sh`, the docs-vs-website guide guard of plan R3.4; since rebuilt on the 6-leg `scripts/check-docs-api.py` truth gate, wired at flake.nix:186)
28. ~~README full v5 sweep (I only touched 2 lines + samples in passing) (30m).~~ done at `900fbf6` (README.md: stability note moved to v5.0.0, features-table rows flipped to default-ON, `RegisterTypeCodec`, CLI-options table, Builder example; only two historical `v4` mentions remain)
29. ~~COMPARISON.md v4-claims audit (H6/D21) (30m).~~ done at `6e2bd5d` (docs/COMPARISON.md: header re-dated 2026-11-08 with the v5 default-ON note and the `v4.NewCommand` sample fixed to v5 — pass 1 of 3; no `v4` string left in the file)
30. ~~PERFORMANCE.md freshness check post-v5 (12m).~~ **NOT-DO — open work, tracked in the living drain row.** **→ routed to TODO_LIST.md Drain backlog (2026-12-08) section, the "PERFORMANCE.md freshness pass post-v5: re-run the benchmarks on a quiet machine" row**
31. ~~`docs/QUICKSTART.md`: Builder section (the ladder-free shape) (15m).~~ done — landed at `6212376` — the QUICKSTART Builder section landed with the truth-in-docs parity pass (CHANGELOG [5.0.0] teach-v5 note)
32. ~~Annotate the 08-04 closing report §d residue into TODO_LIST rows~~ done — the 08-04 closing report is fully annotated (23 struck markers, zero unharvested findings for it in the freshness replay); residue resolved in-report with shipped-where evidence
~~(10m).~~

**Fleet / consumers**
33. ~~go-structure-linter + branching-flow: confirm they do NOT import~~ done — evidence recorded in the 2026-11-08_12-00 report R2 fleet smoke (go-structure-linter 0, BuildFlow 0), re-swept 26/26 clean on 2026-11-11 (2026-11-11_17-30 report a12)
~~cmdguard (they showed no imports) — record the evidence in TODO_LIST~~
~~(10m).~~
34. ~~erraudit PR with codemod applied once v5.0.0 is proxy-verified (30m).~~ NOT-DO — erraudit-repo work (the PR lives in that repo; nothing lands in cmdguard): opened there 2026-11-08 as erraudit PR #15 with the codemod applied (docs/MIGRATION_RUNBOOK.md:5; docs/status/2026-11-08_12-25_self-critique-status-v2-execution.md line 41)
35. ~~timesheets: hold until owner resolves `internal/parser` WIP; leave a~~ done — hold lifted: the parser work had resolved, timesheets PR #3 opened 2026-11-08 (2026-11-08_12-00 report R2)
~~note in its TODO_LIST (5m).~~
36. ~~BuildFlow: decide lint/v0.3.0 tracking vs staying on v0.2.1 until v5~~ done — decision executed: the BuildFlow flake input pinned to the lint/v0.3.0 ref during the migration (2026-11-08_12-00 report R2); the later pin bump is TODO_LIST SU50
~~ships (decision memo, 10m).~~

**Quality / coverage**
37. ~~`koanf_loader.go` empty-skip: unit test whitespace-only files (spaces/~~ done — landed at `e72651f` — the whitespace-only case rides TestKoanfLoader_LoadedPath_EmptyFileIsAbsent (pkg/cmdguard/v5/cli_hardening_test.go:24)
~~newlines) explicitly (5m).~~
38. ~~Coverage: bring `lint` walk.go dot/blank-import arms to green (H9/D23~~ done — H9 closed with dot and blank-import fixtures (2026-11-08_12-25 report a14); the fixtures exposed the dot-import blind spot, pinned as a known limitation in lint/crossfile_test.go
~~fixture) (30m).~~
39. ~~Flightrecorder: test that slow-capture survives Execute return explicitly (the WithoutCancel fix) (15m).~~ done at `e72651f` (`flightrecorder/capture_survives_test.go`: `TestMiddleware_ErrorCaptureSurvivesExecuteReturn` cancels the run context as `ExecuteWithArgs` returns and asserts the `.trace` snapshot still lands)
40. ~~`describe` contract: fixture with `WithoutBatteries()` to pin the reduced tree (10m).~~ done at `e72651f` (`TestWithoutBatteries_DescribeTreeIsReduced`)
41. ~~Doctor: pin `0 passed, 0 failed` shape for a `WithoutBatteries` +~~ done — landed at `e72651f` — TestDoctor_NoServicesAndNoChecks_IsEmptyResult (pkg/cmdguard/v5/cli_hardening_test.go:90)
~~no-services CLI (10m).~~

**Owner-gated / decisions**
42. ~~v4/v5 branch policy: does master stay v4-maintenance or fast-forward?~~ done — resolved 2026-11-11: master fast-forwarded to v5-scaffold (359feb3), so master is the v5 line; v4 frozen on release/v4 with v4.3.1 final (AGENTS.md:9)
~~(docs/ROADMAP note, 5m)~~
~~43. `go install …/cmdguard-lint@vX` impossibility: pick the fix path~~ done — shape resolved keep-the-pattern: consumers run go run …/lint/cmd/cmdguard-lint@vX (docs/MIGRATION_RUNBOOK.md:79; the 2026-11-08_03-56 report g2 verdict)
(strip replaces at release vs install-script) (decision, 15m).
~~44. Schema sub-module: re-confirm hold-until-v5.0.0 decision (5m).~~ done — overtaken: the schema/ sub-module shipped in the v5 era (AGENTS.md sub-module table); the hold decision is moot
45. ~~Purge cadence: archive the 2026-10-02 batch (37 days old, threshold 45)~~ done — the 2026-10-02 batch sits in docs/status/archived/ with its v5-resolution annotations (2026-11-08_12-25 report a14)
~~proactively (20m).~~
46. ~~ROADMAP quarterly trim calendar note (D40) (5m).~~ done — AGENTS.md carries the "ROADMAP gets a quarterly trim (D40)" bullet in its docs-gates adoption section (2026-12-08)
47. ~~CT3: link config-explain demo from README + website (20m).~~ done at `ba6a7a8` (README.md links examples/config-explain/ since 2026-11-11 and website/src/content/docs/guides/config-files.mdx carries the Config Explain section)
48. ~~H4: website hero-code sync guard (30m).~~ done — implemented as check_hero_single_source in scripts/check-docs-api.py (hero renders heroCode from src/data/hero-code.ts; guide-sync gate leg)
49. ~~H6: COMPARISON.md header date + prose pass 1 of 3 (20m).~~ done — landed at `6e2bd5d` — pass 1 of 3: header re-dated, v5-era sample fixed, no v4 string left in docs/COMPARISON.md
50. ~~Write the Fleet Migration runbook (consumers × codemod × lint ratchet)~~ done — landed at `6e2bd5d` — docs/MIGRATION_RUNBOOK.md written from the day’s three real migrations
~~as a single doc (30m).~~

## g) THREE QUESTIONS I CANNOT ANSWER MYSELF

1. ~~**Branch & release policy for v5.0.0:** do I tag v5.0.0 directly from the~~ done — answered and executed 2026-11-11 — master fast-forwarded to v5-scaffold (359feb3), v5.0.0 is GitHub Latest from master, and v4 retired as the frozen release/v4 line at v4.3.1 (AGENTS.md:9; the 2026-11-11_09-14 report)
   ~~`v5-scaffold` branch (master stays v4-maintenance), or land~~
   ~~`v5-scaffold` → master first and tag from master? This determines the~~
   ~~publish-shape go.mod targets, the GH release "latest" flag, and whether~~
   ~~BuildFlow's cmdguard input should track master or the branch.~~
2. ~~**BuildFlow push + fleet timing:** may I push the two local BuildFlow~~ done — answered by the execute-the-whole-list directive and executed 2026-11-11 — the local BuildFlow commits pushed with the fast-forward, the fleet migrated immediately (PRs #15/#3, then the 27-repo v5.1.0 bump); encoded in the AGENTS.md Owner decisions section
   ~~commits (`b6ef3f608`, `136e53a49` — lint/v0.2.1 bump, verified green)?~~
   ~~And do you want the fleet (erraudit/timesheets) migrated to v5 as soon~~
   ~~as v5.0.0 is proxy-verified, or held until a soak period passes?~~
3. ~~**AGENTS.md / website v4→v5 rewrite timing:** should I do the full~~ done — executed rather than lockstep — AGENTS.md parity landed 2026-11-08 (0e424fd) and the website port 2026-11-11 (live site); the mid-state the question worried about no longer exists
   ~~AGENTS.md + website v4 sweep NOW (docs briefly "ahead" of the released~~
   ~~tag, since v5.0.0 isn't tagged yet), or keep docs in lockstep with the~~
   ~~release (sweep lands in the same change as the v5.0.0 tag)? The repo~~
   ~~currently sits in the inconsistent middle (QUICKSTART/TUTORIAL done,~~
   ~~AGENTS/website not).~~

---

_Run totals: ~2h active, 10/10 todo items closed, 2 real production bugs
found and fixed at root cause, 1 consumer-repo startup crash found and
fixed, 6 forgotten/missed items confessed in §d. All gates green at close:
tests (root+7), lint ×8, flake check, docs-gates 5/5._
