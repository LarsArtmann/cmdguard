# Status Report — Tier A Releases + v5 Scaffold (2026-11-08 03:56)

> **Live remainder:** archived 2026-12-29 (cadence: past the 45-day age limit). Every numbered
> item carries an inline verdict (annotation pass of 2026-12-29): 57 done with a landing commit,
> 3 won't-implement and 3 NOT-DO with their reasons; one item stays routed to the
> `TODO_LIST.md` row "golangci-lint module-plugin distribution layer" (L6).

> **Session scope:** execute the Pareto plan
> ([2026-11-08_02-32](../planning/2026-11-08_02-32_pareto-post-sweep-execution-plan.md))
> top-down: Tier A (ship lint releases + BuildFlow bump + W1), then Tier B
> (the v5 break, scaffold phase). This report covers exactly that run.

**State at writing:** branch `v5-scaffold` (branched from `master` @
`2feec6f`), daemon-committed `5fbdb20` (405 files), a handful of post-daemon
edits uncommitted, 2 known red tests (both understood, fixes queued — see b).

---

## a) FULLY DONE (verified)

### Tier A — the 1% (lint releases + fleet)

1. ~~**`lint/v0.2.0` shipped end-to-end.** Publish shape restored in~~ done — "tag lint/v0.2.0 exists; lint/CHANGELOG [0.2.0] and root CHANGELOG [lint/v0.2.0] record the release at HEAD"
   ~~`lint/go.mod` (real pin `cmdguard/v4 v4.2.1` + version-scoped~~
   ~~`replace … => ../`; GOWORK=off build+vet green). New~~
   ~~`lint/CHANGELOG.md` (0.1.0 backfilled from the GH release + 0.2.0). Root~~
   ~~CHANGELOG `## [lint/v0.2.0]` section cut (Unreleased lint bullets moved~~
   ~~in). Full lint suite + dogfood green (8 rules load, 0 findings on~~
   ~~cmdguard itself). Annotated tag → pushed → proxy-verified via scratch~~
   ~~consumer (`go get` OK) → [GH release published](https://github.com/LarsArtmann/cmdguard/releases/tag/lint/v0.2.0).~~
2. ~~**Master CI un-red BEFORE the tag push (go-release Phase 4.4).** Three red~~ done at `4557e93`
   ~~workflows found on master (pre-dating this session): (a) 8 lint issues in~~
   ~~the new sentinel-reference files — fixed for real (`fmt.Fprintf`, dead~~
   ~~assignment removed, golines applied, reasoned inline nolints); (b) website~~
   ~~lockfile drift — `pnpm-lock.yaml` regenerated, verified with~~
   ~~`--frozen-lockfile` + full astro build (22 pages); (c) same lint job as~~
   ~~(a). Commit `4557e93` + AGENTS.md ledger note for the two new inline~~
   ~~nolints (sentinelFacts `funlen,maintidx`; `referenceClassOrder`~~
   ~~`gochecknoglobals`).~~
3. ~~**`lint/v0.2.1` shipped (bonus, the session's biggest catch).** Verifying~~ done — "tag lint/v0.2.1 exists; lint/CHANGELOG [0.2.1] documents the selectorExprOf fix and the regression tests"
   ~~v0.2.0 with a generic-shaped probe (`v4.NewCLI[Config](…)`) exposed that~~
   ~~**every rule (CG001–CG008) and the cross-file tracing were blind to~~
   ~~generic instantiations** — cmdguard's recommended entry points. Fixed via~~
   ~~one `selectorExprOf` helper unwrapping `IndexExpr`/`IndexListExpr` at all~~
   ~~four extraction sites; regression tests added~~
   ~~(`generic_instantiation_test.go`: single/two type params, cross-file~~
   ~~constructor union, non-generic forms). Dogfooding the fix immediately~~
   ~~caught a real, previously invisible CG008 in `examples/config-explain`~~
   ~~(fixed: `WithCLIVersion(version.Version)`). Tagged, pushed, proxy-verified~~
   ~~(`PROXY_V021_OK`), [GH release published](https://github.com/LarsArtmann/cmdguard/releases/tag/lint/v0.2.1)~~
   ~~with an honest note about the `go install` limitation (see d1).~~
4. ~~**BuildFlow bumped to `lint/v0.2.1` and verified on the delivering~~ done — "bump landed 2026-11-08 (providers wiring suite green, fleet smoke 1 known TP); the chain continued to lint/v0.3.0 the same day (TODO_LIST SU50 records BuildFlow requiring lint v0.3.0)"
   ~~layer.** `tools/go.mod` + root `go.mod` requires bumped; `execution` +~~
   ~~`tools` tidied (the BuildFlow pre-commit hook hard-blocked on un-tidy~~
   ~~modules first time — that gate works); flake inputs updated~~
   ~~(`cmdguard` lock `f2240dd` → `2feec6f`, `go-finding`, `go-linter-sdk`);~~
   ~~`vendorHash.nix` re-landed from the FOD mismatch (hash pasted once, from~~
   ~~the error, per the fail-fast pattern); `nix build .#default` green twice~~
   ~~(before and after the tidy); providers wiring suite green (~100s, 127~~
   ~~providers, cmdguard-lint registered); `docs --check` "no drift"; fleet~~
   ~~smoke with the v0.2.1 binary: **erraudit 0 findings, go-structure-linter~~
   ~~0, timesheets 1×CG003 true positive** (recorded). All committed (daemon~~
   ~~commits `b6ef3f608`, `136e53a49`).~~
5. ~~**W1 done.** Retrospective BREAKING entry for `CLI.HealthCheck(ctx)`~~ done — "the retrospective BREAKING entry for CLI.HealthCheck(ctx) sits in root CHANGELOG [Backfill] Changed at HEAD"
   ~~(silently shipped in v4.1.0) added to root CHANGELOG `[Unreleased] →~~
   ~~Changed`, signature change verified at source (v4.0.2 `HealthCheck()`~~
   ~~vs current `HealthCheck(ctx)`); TODO_LIST W1 → ✅ DONE with pointer.~~

### Tier B — v5 scaffold (B1 core mechanics)

6. ~~**Branch `v5-scaffold` created** from green master; all v5 work is~~ done — "v5-scaffold exists on disk and origin; merged to master in 359feb3"
   ~~branch-local (v4 continues on master).~~
7. ~~**Mechanical scaffold complete and building:** `git mv~~ done — "go.mod is module github.com/larsartmann/cmdguard/v5; only pkg/cmdguard/v5 exists; CHANGELOG [5.0.0] BREAKING module-path entry"
   ~~pkg/cmdguard/v4 → pkg/cmdguard/v5`; `package v4`/`v4_test` →~~
   ~~`v5`/`v5_test` (166 files); every import path, alias (`v4 "…"` →~~
   ~~`v5 "…"`), and qualified ref (`v4.X` → `v5.X`) rewritten repo-wide —~~
   ~~**zero** `cmdguard/v4` references remain in any `.go` file; root module~~
   ~~path → `github.com/larsartmann/cmdguard/v5`; all 7 sub-module `go.mod` files~~
   ~~moved to `/v5` requires (v5-major pseudo-versions — Go rejects a v4~~
   ~~pseudo-version under a /v5 path, caught and fixed); `lint` on the branch~~
   ~~uses dev-shape (unversioned replace) until its v5-era release; CI~~
   ~~`submodule-smoke.yml` refs → v5. Root-module test suite: **0 failures**~~
   ~~(after regenerating `docs/ERROR_REFERENCE.md` — the only drift was the~~
   ~~package name inside the generated comments). All 7 sub-modules build +~~
   ~~test green (glamour, prompts, spinner, telemetry, flightrecorder, schema;~~
   ~~lint pending — see b2).~~
8. ~~**All five `TODO(v5)` markers executed (B1.7–B1.9), 0 markers remain:**~~ done — "all five shipped in v5.0.0 (CHANGELOG [5.0.0] renames + ROADMAP breaking-changes table struck done; the TODO(v5) godox exclusion is gone from .golangci.yml)"
   ~~- `CommandInfo` → `CommandMetadata` (repo-wide incl. flightrecorder,~~
   ~~spinner).~~
   ~~- `TypeHandler` family → `TypeCodec`: type, `TypeCodecFunc`,~~
   ~~`RegisterTypeCodec` (package-level + FlagRegistry method),~~
   ~~`PluginRegistrar.TypeCodec` method, files renamed~~
   ~~`type_codec*.go`, tests `TestTypeCodec_*`, error-hint strings updated.~~
   ~~- `SetConfig` **removed** (unsafe post-construction mutation) + its test~~
   ~~deleted.~~
   ~~- `RegisterInScope` → **generic `RegisterInScope[T]`** (one typed~~
   ~~provider per call, stored under T's key — the any-key collision class~~
   ~~is gone; nil-parent + nil-provider errors preserved; test rewritten and~~
   ~~proves typed resolution via `do.Invoke[string]`).~~
   ~~- `HuhRunner` → `HuhPrompter` (prompts sub-module impl; core~~
   ~~`PromptRunner` interface untouched — stays huh-agnostic).~~

---

## b) PARTIALLY DONE

1. ~~**`TestErrorReferenceDoc` fails on the branch** — the TypeCodec hint-text~~ done — "ERROR_REFERENCE.md was regenerated for the v5/TypeCodec rename in the 08-04 close-out; the drift test runs green in CI at HEAD"
   ~~rename drifted the generated doc. Fix queued: one~~
   ~~`go test ./pkg/cmdguard/v5 -run TestErrorReferenceDoc -update-golden` +~~
   ~~review diff. (~2 min)~~
2. ~~**`lint` sub-module tests fail on the branch** (typecheck error naming~~ done — "the cause was stale v4 expectations in lint/walk_test.go (TestMajorOf) — fixed in 3c4d64d; the lint suite is green at HEAD"
   ~~`package v5_test`) — almost certainly a lint test importing a renamed/~~
   ~~removed v5 symbol (e.g. a fixture referencing `RegisterTypeHandler` or~~
   ~~`SetConfig`). Needs ~10 min diagnosis. This also blocks the root~~
   ~~golangci-lint pass (1 typecheck issue).~~
3. ~~**`prompts_test.go` function names** still say `TestHuhRunner_*` (the~~ done — "prompts/prompts_test.go carries TestHuhPrompter_* at HEAD"
   ~~`\b` sed can't match inside the `TestHuhRunner_` prefix) — rename to~~
   ~~`TestHuhPrompter_*`. (~2 min)~~
4. ~~**Nothing on the branch committed by me** — the daemon captured the bulk~~ done — "the scaffold landed as 9c7f05e + follow-ups and merged to master in 359feb3"
   ~~(`5fbdb20`, 405 files); post-daemon edits (CI yaml, ERROR_REFERENCE~~
   ~~regen, rename stragglers) are uncommitted and should land as one~~
   ~~reviewed scaffold commit.~~
5. ~~**CurrentMajor bumped to `v5`** in `lint/walk.go` (B1.10) but the **CG002~~ done — "lint/v0.3.0 shipped CurrentMajor=v5 the same day (tag 2026-11-08 10:57); the corpus re-verify ran corrected on 08-04 with zero false positives (erraudit 12xCG002, timesheets 15xCG002 + 1 known TP, gsl/bf clean)"
   ~~corpus re-verify** (erraudit/timesheets/go-structure-linter now flag as~~
   ~~stale-major) is not re-run.~~

## c) NOT STARTED

- **B1.3** Builder type sketch (M12 deferred-error Builder + NewApp
  integration).
- **B1.4–B1.6** the v5 default flips (strict, signals+graceful, batteries)
  - fallout fixes; **B1.11** godox `TODO(v5)` exclusion removal in
    `.golangci.yml` (markers are gone; the config exclusion remains).
- **B2** codemod (import + rename rewriters) + `MIGRATION_v4_v5.md` +
  dry-runs on erraudit/timesheets.
- **B3** v5 flip test matrix (opt-outs green, batteries-on suite green).
- **C1–C10** consumer proof, QUICKSTART/TUTORIAL parity, koanf edge tests,
  dead v2 lint-exclusion cleanup, taskctl/examples into check-all + CI,
  samber-linter baseline + CI, HealthCheck cluster (W2/W3/W4),
  ERROR_REFERENCE CI wiring, cancellation tests (W5).
- **Tier D** bounded items (D18–D26, D33–D40) and the big bundles (website
  ports ×8, marketing/infra ~17, doc/CI guards ~15).
- **Final battery:** docs-gates 5/5, `nix flake check`, `check-all`, race,
  lint across all modules.

## d) TOTALLY FUCKED UP (honest incidents — all recovered or contained)

1. ~~**`go install …/cmd/cmdguard-lint@v0.2.1` is rejected by the go tool**~~ done — "contained — documented in the lint/v0.2.1 release notes and root CHANGELOG [lint/v0.2.1]; the shape question resolved to keep-the-pattern (see the g2 verdict below)"
   ~~("go.mod … contains replace directives"). This is **pre-existing**~~
   ~~(reproduced identically on v0.1.0): the documented publish shape~~
   ~~(filesystem `replace` for GOWORK=off builds) is incompatible with~~
   ~~`go install pkg@version`. Consumers must `go get` + build, or use the~~
   ~~BuildFlow provider. Documented in the release notes; needs an owner~~
   ~~decision (see g2). Not a regression — but a real distribution gap.~~
2. ~~**Invalid "pre-existing failure" claim (caught and redone).** My first~~ done — "contained — the check was redone properly; the cause was environmental (GOWORK=off vs the real go-work integration test); lesson recorded in the BuildFlow commit body"
   ~~check that BuildFlow's `tools/gomod` failure was pre-existing was a~~
   ~~no-op (`git stash` of daemon-already-committed files) — the "baseline"~~
   ~~run executed the bumped tree. Redone properly: the failure was~~
   ~~environmental (`GOWORK=off` breaks the real-`go work use` integration~~
   ~~test; green in a normal env). Lesson recorded in the BuildFlow commit~~
   ~~body.~~
3. ~~**BuildFlow pre-commit hook blocked my first bump commit** (untidy~~ done — "contained — modules tidied, the hook gate worked as designed, and the bump content landed verified"
   ~~`execution`/`tools`) — fixed with `go mod tidy`, but the daemon then~~
   ~~raced my re-commit, so the bump landed under heuristic~~
   ~~"chore: auto-commit" messages instead of my detailed message. Content~~
   ~~fully verified; history aesthetics suboptimal.~~
4. ~~**Pseudo-version major mismatch** (`v4.0.0-00010101…` under a `/v5`~~ done — "caught and fixed in-session; the v5 pseudo-version shape shipped in v5.0.0"
   ~~module path) broke the whole workspace load — caught immediately by~~
   ~~`go mod tidy`, fixed by regenerating pseudo-versions with the v5 major.~~
5. ~~**Tag hygiene near-miss (self-caught):** the first `lint/v0.2.0` tag was~~ done — "self-caught before push; the tag was re-cut on the fixed commit and lint/v0.2.0 published clean"
   ~~cut before the master-CI fixes existed; caught by the go-release CI gate~~
   ~~before push, deleted, re-cut on the fixed commit. Nothing poisoned (the~~
   ~~proxy never saw it).~~

## e) WHAT WE SHOULD IMPROVE

1. ~~**Verify consumers' delivering layer, not just the library API** — the~~ done — "lint/v0.2.1 regression tests cover the generic and non-generic call forms (lint/CHANGELOG [0.2.1])"
   ~~generic-instantiation blind spot survived three releases because every~~
   ~~test fixture used the non-generic call form. Fixtures should cover BOTH~~
   ~~call shapes (now they do).~~
2. ~~**Commit promptly after staging** to stop losing commit messages to the~~ **NOT-DO — "process lesson only — no artifact; the daemon-race hazard is tracked for the tool side by TODO_LIST SU51".**
   ~~daemon race; for release-tag commits, stage+commit in one command.~~
3. ~~**Sub-module test fixture sweep should ride the mechanical rename** —~~ **NOT-DO — "process lesson — no playbook artifact was written; the rename-miss class did not recur (the 2026-12-16 core-module split landed clean)".**
   ~~the lint typecheck failure is exactly the "one file missed by the sweep"~~
   ~~class; next time run `go vet ./...` per sub-module inside the sweep.~~
4. ~~**The 100+ remaining `cmdguard/v4` references in non-Go files**~~ done — "README swept (900fbf6), QUICKSTART/TUTORIAL teach v5, and the website relaunched on v5 (2026-11-11, 14 guides ported + 6 new pages); the residual site-v4-retirement notice is ROADMAP Open Questions 4"
   ~~(docs/, website/, README, AGENTS.md) are intentionally untouched — they~~
   ~~need the M16 docs pass, not the code sweep. Currently the tree is~~
   ~~"code-v5, docs-v4" which is honest for a scaffold branch but must not~~
   ~~ship.~~
5. ~~**`go install` story for cmdguard-lint** needs a decision + fix (root~~ **Won't implement — "the publish shape was kept — lint/v0.3.0 through v0.4.0 shipped release-shape replace go.mod files (the v0.3.0 pattern); go get + the BuildFlow provider remain the distribution channel; the formal owner call was never taken".**
   ~~`cmd/` shim, or replace-free publish shape, or GoReleaser binaries).~~
6. ~~**Parallelize the long verifications** (sub-module tests + nix build +~~ **NOT-DO — "process lesson — session tooling, not a repo artifact".**
   ~~fleet smoke ran mostly serially).~~

## f) UP TO 50 THINGS TO DO NEXT (ranked)

**Immediate (unblock the branch):**

1. ~~Regenerate `docs/ERROR_REFERENCE.md` on the branch (fix b1).~~ done — "done in the 08-04 close-out; the drift test runs green in CI at HEAD"
2. ~~Diagnose + fix lint sub-module typecheck failure (b2).~~ done — "2026-12-10: fixed in 3c4d64d — the red was stale v4 expectations in lint/walk_test.go (TestMajorOf), not a typecheck error; at HEAD GOWORK=off go test ./... in lint/ is green (53 tests) and root go vet ./... exits 0"
3. ~~Rename `TestHuhRunner_*` → `TestHuhPrompter_*` (b3).~~ done — "renamed on the scaffold; prompts/prompts_test.go carries TestHuhPrompter_* at HEAD"
   ~~<!-- ✅ DONE 2026-11-08: renamed on v5-scaffold (TestHuhPrompter_*). -->~~
4. ~~Commit the scaffold as one reviewed commit (b4).~~ done — scaffold committed on v5-scaffold (bulk 9c7f05e + follow-ups); merged to master 359feb3
5. ~~Re-run full branch battery: root tests, sub-module tests, `-race`,~~ done — "full battery green in the 08-04 close (root + 7 modules, lint clean across 8 module runs, flake check); overtaken by the v5.0.0 release battery (tag 2026-11-08 10:52)"
   ~~golangci-lint, GOWORK=off per-module builds.~~
6. ~~CG002 corpus re-verify with `CurrentMajor = "v5"` (b5) + fix walk_test~~ done — "corrected run recorded 2026-11-08 (08-04 report §b): erraudit 12xCG002, timesheets 15xCG002 + 1 known TP, gsl/bf clean — zero false positives; shipped fleet-wide in lint/v0.3.0"
   ~~expectations if any.~~
7. ~~B1.4 flip strict-validation default; fix fallout; opt-out test.~~ done — "shipped in v5.0.0 — CHANGELOG [5.0.0] batteries-ON entry; pinned by core/cli_defaults_matrix_test.go"
8. ~~B1.5 flip signals+graceful default; fix fallout.~~ done — "shipped in v5.0.0 — signal handling + graceful DI shutdown are defaults (CHANGELOG [5.0.0]); pinned by core/cli_defaults_matrix_test.go"
9. ~~B1.6 flip batteries default; fix fallout.~~ done — v5.0.0 ships the production batteries ON by default (CHANGELOG [5.0.0]; cli_defaults_matrix_test.go pins the matrix)

<!-- ✅ DONE 2026-11-08: shipped in v5.0.0 — the flip landed on the v5-scaffold branch, pinned by cli_defaults_matrix_test.go (Without* opt-outs shipped alongside); see the tagged v5.0.0 tree. -->

10. ~~B3.1/B3.2 flip test matrix (each `Without*` proves green; batteries-on~~ done — "core/cli_defaults_matrix_test.go pins every default and every Without* opt-out (08-04 run)"
    ~~suite green; race + lint).~~
11. ~~B1.3 Builder sketch (deferred-error Builder + NewApp integration).~~ done — "shipped in v5.0.0 (CHANGELOG [5.0.0] Builder registration: NewBuilder + Add/AddParent/Try/Check/Build); examples/taskctl migrated"
12. ~~B1.11 remove the now-dead `TODO(v5)` godox exclusion in~~ done — "removed — CHANGELOG [5.0.0] Fixed bullet; .golangci.yml carries no TODO(v5) godox exclusion at HEAD"
    ~~`.golangci.yml`.~~
13. ~~`pkg/version` check: make the version package report v5-era version on~~ done — "pkg/version at HEAD reports VCS-stamped versions on the v5 module path (no v4.2.1-era content); landed with the scaffold (5fbdb20)"
    ~~the branch (currently carries v4.2.1-era content).~~
14. ~~Update `.agents/skills/cmdguard/SKILL.md` for v5 (import path, renames,~~ done — ".agents/skills/cmdguard/SKILL.md teaches v5 at HEAD (Published: v5.0.0 2026-11-08; codemod + flips documented); the v5.2.0-surface sync is a newer living row (TODO_LIST R12)"
    ~~flips) — it documents flag-scoping with source lines that rot.~~

**Tier B completion:**
15. ~~B2.1 codemod skeleton: import rewrite `/v4`→`/v5`.~~ done — "docs/migration_v4_v5/codemod.sh at HEAD (mode 100755, shellcheck-clean per the 08-32 report); shipped in v5.0.0"
16. ~~B2.2 codemod rename rewrites (CommandMetadata/TypeCodec/HuhPrompter,~~ done — "codemod.sh rewrites the rename set (CommandMetadata, TypeCodec family, HuhPrompter) and prints the manual follow-ups; shipped in v5.0.0 (CHANGELOG [5.0.0] Migration kit)"
~~SetConfig/RegisterInScope fixups).~~
17. ~~B2.3 dry-run codemod on erraudit; diff review.~~ done — "erraudit was codemodded to full-suite green against local v5 (08-04 run) and landed upstream as erraudit PR #15 (08-32 report f 34)"
18. ~~B2.4 dry-run codemod on timesheets; diff review.~~ done — "timesheets committed-HEAD cmd packages were green (08-04 run); its parser break was pre-existing owner WIP and stayed untouched"
19. ~~B2.5 `MIGRATION_v4_v5.md`: flips + renames + codemod usage.~~ done — "docs/MIGRATION_v4_v5.md at HEAD (flip table + semantic notes); the worked example landed in d83b8f6"
20. ~~B2.6 migration guide worked example (taskctl before/after).~~ done — "2026-12-10: done — docs/MIGRATION_v4_v5.md:163 carries section 7, Worked example: taskctl (before: 14 error-ladder stanzas; after: one Builder sequence, see examples/taskctl/commands.go:31); added in d83b8f6"
21. ~~Docs sweep: the ~100 non-Go `cmdguard/v4` references (README, AGENTS,~~ done — "README swept (900fbf6), website relaunched on v5 (2026-11-11), AGENTS.md parity pass done (08-32 report f 2); the residual site-v4-retirement notice is ROADMAP Open Questions 4"
~~docs/, website) — decide v4-vs-v5 split per file.~~
22. ~~Root CHANGELOG `[Unreleased]` → v5.0.0 section skeleton.~~ done — "root CHANGELOG carries [5.0.0] - 2026-11-08, cut from the Unreleased block"
23. ~~Decide v5 lint release vehicle (lint/v0.3.0 with CurrentMajor=v5?) and~~ done — "decided by action: lint/v0.3.0 tagged 2026-11-08 10:57 with CurrentMajor=v5 and the cmdguard/v5 v5.0.0 pin (lint/CHANGELOG [0.3.0]); BuildFlow carried it (TODO_LIST SU50)"
~~its BuildFlow bump.~~

**Tier C (unblocked, v4-side — can land on master):**
24. ~~C2 QUICKSTART parity (batteries, describe, hints, runtime tag~~ done — "docs/QUICKSTART.md teaches the v5 defaults (CHANGELOG [5.0.0]); rewritten in the 08-04 run with batteries/describe/hints/runtime-tag sections"
~~semantics).~~
25. ~~C2b TUTORIAL parity pass.~~ done — "docs/TUTORIAL.md teaches the v5 defaults (CHANGELOG [5.0.0]); the website TUTORIAL ported with the 2026-11-11 launch"
26. ~~C3 koanf edge tests (TOML datetimes, YAML anchors, int-vs-float64,~~ done — "pkg/cmdguard/v5/koanf_edge_test.go at HEAD (TOML datetimes, YAML anchors + merge keys, int-vs-float64, empty files); it found the empty-config startup crash, fixed in v5.0.0"
~~empty file).~~
~~27. C4 dead `pkg/cmdguard/v2` lint-exclusion cleanup + art-dupl re-run.~~ done — dead pkg/cmdguard/v2 exclusions removed (CHANGELOG [5.0.0] Fixed bullet); no v2 tree exists at HEAD — the exclusion-cleanup substance is done; no post-v5 art-dupl re-run is recorded (last runs 2026-06 reported 0 clone groups)
~~28. C5/C6 taskctl + examples into `check-all` + CI leg.~~ done — examples are root-module packages (go list ./...), covered by check-all and ci.yml go test ./... -race
29. ~~C7 samber-linter baseline committed + flake/CI wiring (W6).~~ done — ".samber-linter-baseline.json committed (33% floor); the ratchet runs in check-all (flake.nix samber-linter leg)"
30. ~~C8 HealthCheck cluster: dedupe `HealthCheckWithContext` (W2), Scope~~ done — "CLI.HealthCheckWithContext removed (HealthCheck is ctx-aware), Scope delegates to the WithContext variants, and core/cli_healthcheck_ctx_test.go:19 carries the do.HealthcheckerWithContext guard (CHANGELOG [Backfill] W2/W3 notes)"
~~split-brain (W3), `var _ do.HealthcheckerWithContext` guards (W4).~~
31. ~~C10/W5 cancellation tests for the healthcheck path.~~ done — "core/cli_healthcheck_ctx_test.go TestHealthCheck_HonorsContextCancellation + live/cancelled/background-context coverage (08-04 run C8/C10)"
32. ~~C9 ERROR_REFERENCE `-update-golden` verification wired into CI.~~ done — "2026-12-10: done — drift test already runs in CI: .github/workflows/ci.yml:45 go test ./... includes TestErrorReferenceDoc (pkg/cmdguard/v5/errors_reference_test.go:16, fails on drift without -update-golden); local run green"
33. ~~C1 consumer proof: erraudit + timesheets full suites vs HEAD.~~ done — "erraudit ran full-suite green against local v5 via the codemod dry-run (08-04 run); the real fleet migration pinned 25 consumers to v5 (2026-11-11 run; TODO_LIST R6 evidence)"
34. ~~W7 README/doc.go healthcheck docs refresh (D18).~~ done — "README + doc.go describe HealthCheck(ctx) / do.HealthcheckerWithContext (CHANGELOG [Backfill] W7 note, 2026-11-08)"

**Tier D quick wins:**
35. ~~D19 rewrite/delete the no-op `TestPromptConfirm`.~~ done — the no-op is gone: real tests TestPromptConfirm_DelegatesToRunner/_WrapsError (coverage_improvement_test.go:281,297)

<!-- ✅ DONE 2026-11-08: real tests exist (TestPromptConfirm_DelegatesToRunner + _WrapsError). -->

36. ~~D26 S2: re-check nixpkgs `go_1_27` ≥ 1.27.2; flip if available.~~ done — "nixpkgs go_1_27 = 1.27.3 ≥ 1.27.2 — already satisfied; flake.nix builds with go_1_27 (no flip needed)"

<!-- ✅ DONE 2026-11-08: nixpkgs go_1_27 = 1.27.3; flake already uses it — no flip needed. -->

37. ~~D33 `gopls check` infertypeargs verdict; D34 git-town/library-policy~~ done — gopls check clean on go-composable-business-types (no infertypeargs findings); git-town.toml main="master"; that repo carries no library-policy.yaml
    ~~values; record both.~~

<!-- ✅ DONE 2026-11-08: D33 — gopls check runs clean on go-composable-business-types (no infertypeargs findings); D34 — git-town.toml main="master" + github-connector=api; library-policy.yaml does not exist in that repo. -->

38. ~~D35 file the docs-gates routed-verdict divergence upstream (repro~~ done — "filed and fixed upstream — /home/lars/projects/docs-gates CHANGELOG entry #14 makes routed arrows checked closures (the exact-arrow grammar with the quoted row title), and its route tests pin the repro class"
    ~~exists).~~
39. ~~D36 script to derive FEATURES/AGENTS dep tables + test counts from~~ done — "scripts/check-dep-tables.sh at HEAD since fba9a1f (2026-11-08): derives the dependency tables from go.mod and diffs them against the AGENTS.md claim"
    ~~go.mod/go test.~~
40. ~~D39 archive the 2026-11-02_00-11 HTML with its .md siblings.~~ done — "2026-12-10: done — f541389 moved the 00-11 HTML and its 00-33 sibling into docs/status/archived/ (00-05 sibling in 7d5b53a); at HEAD git ls-files lists all three under archived/, none in the live folder"
41. ~~D38 eyeball re-rendered `architecture.svg` + examples/README loop.~~ done — docs/architecture.svg re-rendered 2026-11-08; examples/README covers taskctl/docs-generator/config-explain

<!-- ✅ DONE 2026-11-08: svg re-rendered 2026-11-08 01:34 (fresh); examples/README.md documents the test loop (go test ./examples/taskctl/... -count=1 -race). -->

42. ~~D24 CT2 decision memo (schema sub-module release: ship v0.1.0 vs hold).~~ done — "decided and executed: hold through v5.0.0, then tag — schema/v0.1.0 was tagged 2026-11-08 10:52 alongside v5.0.0 (08-04 report §c.2)"
43. ~~D25 config-explain into README + website.~~ done — "2026-12-10: done — README.md:643 documents config explain (commit 6e2bd5d) and the website has a Config Explain section at guides/config-files.mdx:113 (commit 872ace1) plus related-tools.mdx:34"
44. ~~D37 execute the §g1 thresholds decision (2026-10 batch archive vs keep).~~ done — "executed as the archive-by-gate cadence decision (ROADMAP, answered 2026-11-11): the 2026-10 batch sits under docs/status/archived/"
45. ~~D40 quarterly ROADMAP trim calendar note.~~ done — AGENTS.md carries the "ROADMAP gets a quarterly trim (D40)" bullet in its docs-gates adoption section (2026-12-08)
46. ~~D20 hero-code single-source guard; D21 COMPARISON.md v4 prose audit;~~ done — "D20 guard lives as check_hero_single_source (scripts/check-docs-api.py); D21 audited at 6e2bd5d (v5 default-ON note, v4 sample fixed); D22 release pages v4.0.0/v4.0.1 created (08-04 run); D23 dot/blank-import fixtures shipped in lint/v0.4.0 (lint/crossfile_imports_test.go)"
    ~~D22 GH release pages v4.0.0/v4.0.1; D23 lint dot/blank-import fixtures.~~
47. ~~Tier D bundles: website ports ×8 (TUTORIAL first), marketing/infra~~ done — "first slices landed: the website relaunched 2026-11-11 with 14 guides ported + 6 new pages, SECURITY.md carries the v5.x supported row, and the stale-ref guard shipped as scripts/check-guide-sync.sh (15b04be, now a leg of scripts/check-docs-api.py); remaining site polish lives in the TODO_LIST Website Follow-ups rows (W2-W13)"
    ~~(SECURITY.md first, 5 min), doc/CI guards (stale-ref guard first).~~
48. L6 (only after an Analyzer-bridge spike — do not half-ship). **→ routed to TODO_LIST Lint Sub-Module section, the "golangci-lint module-plugin distribution layer" row**

<!-- fresh:skip — pull-based by design; stays in ROADMAP until the Analyzer-bridge spike is scheduled. -->

49. ~~`go install` fix for cmdguard-lint (per g2 decision).~~ **Won't implement — "no shape change shipped — the release-shape replace pattern stayed through lint/v0.4.0 (the v0.3.0 pattern per lint/CHANGELOG); go get + the BuildFlow provider remain the channel; the formal owner call (g2) was never taken".**
50. ~~Final battery + a docs/status closing report with before/after numbers.~~ done — "closing reports exist (archived 2026-11-08_08-04 whole-list close, 08-32 honest audit, 12-00 v5-shipped); the final battery ran at the v5.0.0 cut (tag 2026-11-08 10:52)"

## g) THREE QUESTIONS (cannot answer myself)

1. ~~**v4/v5 branch policy:** when v5.0.0 ships (root module path becomes~~ done — "resolved by action — v5.0.0 shipped from master (tag 2026-11-08; CHANGELOG [4.3.1]: master now tracks v5 and v4 is frozen on release/v4); residual branch-hygiene questions are ROADMAP Open Questions 2"
   ~~`/v5` on the release), should `master` stay on v4 for v4.x patch~~
   ~~releases (two-branch maintenance with the v5 branch merging to a~~
   ~~release branch), or does v5 eventually REPLACE master (v4 frozen at~~
   ~~v4.2.1)? This decides how the ~100 non-Go v4 references and the lint~~
   ~~module's `CurrentMajor`/corpus are managed across branches.~~
2. ~~**`go install` for cmdguard-lint:** keep the documented publish shape~~ **Won't implement — "the owner call was never formally taken; the de-facto answer is keep the documented publish shape — lint/v0.3.0 through v0.4.0 shipped release-shape replace go.mod files and go get + the BuildFlow provider remain the channel; the install-friendly tag shape was not adopted — still an open owner decision".**
   ~~(filesystem replaces; `go get`-only consumption, BuildFlow as the~~
   ~~distribution channel), or change the tag shape to be install-friendly~~
   ~~(drop filesystem replaces at tag time; siblings resolved via real~~
   ~~proxy pins — requires root's zero-pseudo sibling requires to become~~
   ~~real pins first), or ship release binaries (GoReleaser)? I recommend~~
   ~~the second (install-friendly tag shape) once root's sibling pins are~~
   ~~real versions — but it changes the documented publish shape every~~
   ~~sub-module tags with, so it is yours to call.~~
3. ~~**May I push the BuildFlow repository commit** (the lint/v0.2.1 bump,~~ done — "pushed with the master merge (2026-11-11, per the 08-04 decision record §c.5); the pin chain is visible fleet-side — BuildFlow requires lint v0.3.0 (TODO_LIST SU50 evidence)"
   ~~currently local-only on its master) to origin now? The fleet wiring is~~
   ~~verified locally; pushing makes CI pick it up but publishes the bump~~
   ~~before the v5-era lint release exists.~~

---

_Verification evidence inline above; all commands and exit codes were run
live in this session. Nothing was tagged/pushed without its gate green._
