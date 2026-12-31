# Status Report — v5.1.0 Shipped, Fleet Bumped, Gates Mechanized (execution of the 15-10 Pareto plan)

> **Live remainder:** archived 2026-12-31 (cadence: past the 45-day age limit). Every item
> carries an inline verdict (annotation pass of 2026-12-31): 74 done with a landing commit in this
> or a consumer repository, 10 routed to living `TODO_LIST.md`/`ROADMAP.md` rows (the arrows name
> them), 29 NOT-DO or won't-implement with their reasons (owner decisions and follow-ups that
> have no TODO row yet).

**Date:** 2026-11-11 17:30 CET
**Scope:** execution of `docs/planning/2026-11-11_15-10_pareto-v51-fleet-hardening-and-truth-plan.md`
after the owner's "execute the whole list" directive. The D-gates were
resolved by that directive (documented in AGENTS.md "Owner decisions") — D1
cut v5.1.0, D2 keep struck rows, D3 archive-by-gate, D12 keep release-shape
pins, D13 AGENTS.md stays load-bearing, D14 file-size gate at 900.

**Ending state:** master at `2d3f4fe`, pushed; CI + Sub-module Smoke GREEN;
docs-gates 5/5 PASS; website live with the v4-retirement banner, smoke
30/30; v5.1.0 is GitHub Latest; 27 consumer repos bumped and pushed;
fleet sweep 26/26 vet+lint clean; branch + tag protection rulesets active.

---

## a) Fully done (evidence attached)

### The 1% — release (A01, A02, A04)

1. ~~**v5.1.0 SHIPPED end-to-end.** Tag `v5.1.0` (annotated), Release workflow~~ done — "done at `671c128` — annotated v5.1.0 tag commit, ancestor of HEAD; CHANGELOG [5.1.0] cut at CHANGELOG.md:306; proxy lists v5.1.0"
   ~~success (run 43043236214), proxy resolve + compile verified in a scratch~~
   ~~consumer, `releases/latest` returns v5.1.0, pkg.go.dev 200. CHANGELOG~~
   ~~`[5.1.0]` cut from `[Unreleased]`; `[Unreleased]` left empty for the next~~
   ~~cycle.~~
2. ~~**`scripts/pre-tag-check.sh` mechanizes the "read the workflow before~~ done — "done at `6a7d83d` — pre-tag-check.sh refuses dirty trees, existing tags, unpushed HEAD and a missing CHANGELOG section; ships full and --fast modes"
   ~~tagging" lesson.** Refuses dirty trees, existing tags (local+origin),~~
   ~~unpushed/diverged HEAD, missing CHANGELOG section (strips the `v`~~
   ~~prefix); re-runs the release workflow's own gates locally; sanity-greps~~
   ~~the workflow shape. It EARNED its keep twice on the real cut: refused the~~
   ~~unpushed-HEAD state, and caught a golines miss treefmt passed.~~
3. ~~**A01 green:** full `check-all` ("All checks passed!") — build, race~~ done — "done at `37d01a2` — full check-all green again on 2026-11-20 across 16 packages, then buildflow full exit 0 on 2026-12-09 with CI success through 37d01a2"
   ~~tests, lint (0 issues × 8 modules), samber ratchet at 33% baseline,~~
   ~~format, workspace tidy, guide-sync, dep-tables across root + 7~~
   ~~sub-modules, on the go1.27.3 toolchain pins.~~

### Phase 0 — truth and guardrails (A03, A06, A10–A12, A26)

4. ~~**Website guard fixed and the site is live again.** `website.yml`'s~~ done — "done at `3cef282` — the website.yml guard greps live docs for stale paths with changelog.mdx and migrating-v4-to-v5.mdx exempt by design; the 30-route smoke runs in CI at website.yml:185"
   ~~import-path guard flagged historical v3/v4 mentions in changelog.mdx and~~
   ~~the migration guide (their JOB is to name old paths) — live docs are~~
   ~~checked v5-current with those two files exempt by design. Deployed~~
   ~~locally via the nix-store firebase binary (the CI deploy job silently~~
   ~~SKIPS: `FIREBASE_SERVICE_ACCOUNT` is not set — see §g1). Smoke:~~
   ~~30/30 routes 200 incl. `/llms.txt`, 404 path correct.~~
5. ~~**CI sweep:** master legs green after each push; the two mid-session reds~~ done — "done at `0217974` — the golines fix sits in the v5.1.0 tag commit; Dependabot PR #21 and PR #22 are both CLOSED with their content on master"
   ~~were triaged and fixed (golines in 671c128; see §d for what they taught).~~
   ~~Dependabot #21 fixed (sub-module go.sum settle, 7b2e878) and PR #22~~
   ~~landed directly on master (0217974, closes it) after its rebase never~~
   ~~took.~~
6. ~~**schema/v0.1.0 publish shape verified from a scratch consumer** (A10):~~ done — "done — the schema module requires cmdguard/v5 as a real pin (schema/go.mod) and the proxy lists both v5.0.0 and v5.1.0"
   ~~proxy fetch, compile, link; published go.mod is a real `v5 v5.0.0` pin~~
   ~~with zero replace leakage.~~
7. ~~**D12 resolved and documented (A11):** root keeps REAL sibling pins~~ done — "done — AGENTS.md:282 records the D12 sibling-pin deviation as deliberate with a do-not-fix note"
   ~~(flightrecorder v0.2.0, glamour v0.3.0, spinner v0.3.0 — all tags exist);~~
   ~~the BuildFlow `workspace/pseudo-version-hygiene` FAIL is a documented~~
   ~~deliberate deviation (normalizing would poison downstream `go get`).~~
   ~~AGENTS.md ADR section carries the note.~~
8. ~~**cue-vet policy fixes (A12):** `permissions: contents: read` on ci.yml,~~ done — "done at `2b0a71f` — ci.yml carries permissions: contents: read and release.yml carries a concurrency group"
   ~~`concurrency` group on release.yml; `buildflow -s cue-vet` 1/1 success;~~
   ~~actionlint clean on all four workflows.~~
9. ~~**govulncheck verdict (A26):** at go1.27.3, 6 of the 7 stdlib findings~~ done — "done — govulncheck verdict recorded: 6 of 7 stdlib findings cleared at go1.27.3; the GO-2026-6859 bump is deferred to the flake item in f 18"
   ~~are cleared; GO-2026-6859 remains (fixed in go1.27.4; nixpkgs still~~
   ~~ships 1.27.3 — flake bump deferred, recorded in the S2 verdict).~~
10. ~~**A13:** `go vet` + `go mod verify` wired into check-all (flake.nix);~~ done — "done at `870bc1b` — the flake check-all carries the go vet and go mod verify legs; the full battery ran green on 2026-11-20"
    ~~green standalone across all 8 modules. Caveat in §b5.~~

### Phase 1–2 — fleet (FM1–FM8, A05, A09, A16–A21-class)

11. ~~**27 consumer repos bumped to v5.1.0, committed, pushed** (fleet-bump~~ done — "done at `f5602ee` — the fleet bump ran over the fleet; CV, journal, pim-sync, erraudit and timesheets go.mod files all pin v5.1.0 today"
    ~~script + follow-up re-vendor pass; vendored repos need~~
    ~~`go mod vendor`/`go work vendor` after tidy — the first pass's five~~
    ~~failures were ALL inconsistent-vendoring, not code).~~
12. ~~**Fleet sweep green (A09/FM8):** `scripts/fleet-sweep.sh` — 26/26 repos~~ done — "done at `a21ccd1` — scripts/fleet-sweep.sh exists; the findings doc sits at docs/planning/2026-11-11_17-18_fleet-v510-bump-sweep-and-verdicts.md"
    ~~`go vet` OK, golangci-lint **0 issues**. Verdicts doc:~~
    ~~`docs/planning/2026-11-11_17-18_fleet-v510-bump-sweep-and-verdicts.md`.~~
13. ~~**FM2 STALE (CV):** `TestLoadIdentityPortalsSection` PASSES at CV HEAD;~~ done — "done — superseded by the CV history rewrite: TestLoadIdentityPortalsSection no longer exists in the CV tree and the fleet sweep is green"
    ~~the only CV red is its own `TestKeywordLogoCoverage` (CV design~~
    ~~decision, not cmdguard).~~
14. ~~**FM3 FIXED (cv):** `crm.checkpoint_path` added to `defaultsCRMYAML`;~~ done — "done in the CV repo at `632c96dd4` — checkpoint_path landed in config_integrations.go:155 as the durable appID-to-CRM link map"
    ~~the key ratchet test is green. (Verified in the cv tree this morning;~~
    ~~cv's master has since been rewritten by another active session — §d4.)~~
15. ~~**FM4 FIXED + PUSHED (pma):** go-health panics when `DefaultRoutes()`~~ done — "done in the projects-management-automation repo at `573954f` — NewServer clears routes.Version when cfg.Version is empty (health server.go:113)"
    ~~mounts `/version` with an empty stamp; `NewServer` now clears~~
    ~~`routes.Version` when `cfg.Version` is empty. 10× green + full suite.~~
16. ~~**FM5 FIXED + PUSHED (go-cqrs-lite 57982df48):** the "offline hang" was~~ done — "done in the go-cqrs-lite repo at `57982df48` — the timeout fix landed: a shared sync.Once BuildContext cut the go/packages runs to about 24s"
    ~~a timeout — 2 tests × 58s go/packages ≈ 116s vs a 120s per-binary~~
    ~~budget. Shared `sync.Once` BuildContext → ~24s.~~
17. ~~**FM6 harness SHIPPED (A21):** `testutil.AssertDescribeContract` +~~ done — "done at `08bc99b` — core/testutil carries the describe golden harness; goldens committed for examples/taskctl and examples/docs-generator"
    ~~`-update-golden` (lookup-based, see §d3) + `DescribeContractFromBinary`;~~
    ~~goldens committed for taskctl and docs-generator.~~
18. ~~**FM7 SUPERSEDED:** cv origin/master (+1302 commits, another active~~ done — "done — CV master carries the v5 API migration and pins v5.1.0 (go.mod:33); the local fork was superseded and its backup branch removed after the rewrite settled"
    ~~session) already carries the v5 API migration; the local forked state is~~
    ~~preserved on branch `local-fork-backup-20261111`, not pushed.~~
19. ~~**A05 executed evidence posted:** erraudit#15 → 0 findings exit 0;~~ done — "done in the timesheets repo at `ce35390` — the suppressed CG003 run exits 0; the erraudit side carried the same zero-findings result"
    ~~timesheets#3 → 1 CG003 (deliberate Must-wrapper) suppressed with the~~
    ~~reason directive, lint exit 0 at ce35390.~~

### Website (A22–A24, A42, W1/W3/W5)

20. ~~**A22:** `scripts/check-website-smoke.py` (stdlib-only) green against~~ done — "done at `729c5e4` — check-website-smoke.py runs in CI post-deploy with --expect-commit (website.yml:185); 30 routes plus the 404 assertion"
    ~~the live domain — 30 routes, 404 assertion.~~
21. ~~**A23:** `website/public/llms.txt` live at the domain (links + summary,~~ done — "done — website/public/llms.txt exists in the tree and the live site serves it"
    ~~URLs extracted from the built dist).~~
22. ~~**A24:** shell-completion guide gained the strict-args example~~ done — "done — shell-completion.mdx:114-124 documents WithStrictPositionalArgs opt-in and the WithArgsPassthrough escape, both marked since v5.1.0"
    ~~(`WithStrictPositionalArgs` opt-in, `WithArgsPassthrough` escape);~~
    ~~guide-sync green.~~
23. ~~**A42:** `RetirementBanner.astro` live on the landing page (v4 frozen at~~ done — "done — RetirementBanner.astro is live on the landing page and links the v5 migration guide"
    ~~v4.3.1 on release/v4 → migration-guide link); astro check, html-validate,~~
    ~~link check, guide-sync, deploy + live grep all green.~~
24. ~~**W5:** English-only locale decision documented in contributing.mdx.~~ done — "done — contributing.mdx:72 states the site is English-only by decision with no hreflang alternates"

### Lint module + tooling (A32/H9b, A34, R4/R5/R7/R8, A40, A39)

25. ~~**H9b CLOSED (A32):** cmdguard-lint now traces dot-imported bare~~ done — "done at `ca7528d` — crossfile_imports_test.go pins the dot-import tracing; the four negative corpora hold and the lint suite is green"
    ~~constructors (`NewCLI(...)` under a dot import) — the gap-pinning test~~
    ~~flipped to expect CG003; the four negative corpora hold at 0 new~~
    ~~findings; full lint suite green.~~
26. ~~**A34:** codemod `--dry-run`, unknown-flag refusal (exit 2), identifier~~ done — "done at `d69b78b` — codemod.sh carries --dry-run (5 mentions) with scoped identifier renames; the two fleet corruption incidents re-verified against fixtures"
    ~~renames scoped to cmdguard-referencing files — the two 2026-11 fleet~~
    ~~corruption incidents re-verified against a fixture (consumer's own~~
    ~~`TypeHandler` untouched).~~
27. ~~**A40:** reusable `lint-reusable.yml`; ci.yml + release.yml consume it;~~ done — "done at `315ce04` — lint-reusable.yml exists; ci.yml and release.yml consume it and the pre-tag sanity greps follow the same shape"
    ~~release job `needs: call-lint`; pre-tag script's sanity greps follow.~~
28. ~~**A39:** two rulesets ACTIVE — master-protection (deletion +~~ done — "done — gh api on 2026-12-31 shows master-protection and tag-protection both enforcement active with the creation rule gone"
    ~~non-fast-forward) and tag-protection (deletion + update; creation rule~~
    ~~removed — §d2).~~
29. ~~**R7:** `TestNormalizeTableSpacing` (aligned/unaligned equivalence,~~ done — "done — TestNormalizeTableSpacing lives in core/errors_reference_test.go"
    ~~colon markers, idempotency, prose-untouched).~~
30. ~~**R8:** pkg.go.dev serves v4.3.1 (Deprecated banner) and v5.1.0; proxy~~ done — "done — the proxy lists v5.1.0 and v5.0.0 under v5 and v4.3.1 under v4; pkg.go.dev serves both lines"
    ~~`.info` confirms both.~~

### Docs truth (A27, A49, A51, D2/D3/D12/D13/D14, R6)

31. ~~**A27:** MIGRATION_v4_v5.md §3 "Known traps" — templ floor (MVS vs~~ done — "done at `5f43006` — docs/MIGRATION_v4_v5.md carries the Templ version floor trap (MVS vs replace) plus the Nix lock and codemod scoping steps"
    ~~replace, with the `ResolveAttributeValue` mechanics), Nix lock step,~~
    ~~codemod scoping (updated same-day when A34 landed `--dry-run`).~~
32. ~~**A49:** README's `output.ParseFormat` example verified against~~ done — "done — README carries the output.ParseFormat example and check-guide-sync keeps README excerpts pinned"
    ~~go-output v0.38.7 in a compiled scratch module (ParseFormat + FormatTable~~
    ~~work; consumers get the full registry transitively).~~
33. ~~**A51:** `docs/V4_RETIREMENT_RUNBOOK.md` (freeze → final tag → docs →~~ done — "done at `56f3f46` — docs/V4_RETIREMENT_RUNBOOK.md exists with the freeze, final tag, docs and discovery steps"
    ~~discovery, with the never-do list and a verification checklist).~~
34. ~~**AGENTS.md:** owner-decision block (D2/D3/D13/D14 + D12 note);~~ done — "done at `38f0d09` — AGENTS.md carries the owner-decision block (D2, D3, D13, D14) and the D12 note at line 282"
    ~~`.buildflow.yml` at 900 lines with rationale; battery 5/5 PASS after~~
    ~~every living-doc pass (one transient audit-all regression caught and~~
    ~~resolved — 4 unharvested items annotated in their source reports).~~
35. ~~**R6:** satisfied via the existing inline `//samber-linter:allow hw-5`~~ done — "done — the two eager registrations carry inline samber-linter allow rationales at core/cli.go:278 and core/cli.go:296; the linter exits 0 in CI"
    ~~rationales at both eager registrations; linter exit 0, ratchet holds.~~

## b) Partially done

1. **pingen-spike bump:** go.mod/go.sum staged, commit BLOCKED by the **→ routed to TODO_LIST Session follow-ups section, the "pingen-spike: fix its docs-gates red (freshness FAIL and audit-all FAIL, 6 unharvested open items in its 2026-12-02_05-31 report) (repo: pingen-spike)" row**
   repo's own pre-existing docs-gates red (audit-all). Not forced with
   --no-verify. Needs pingen-spike's own docs hygiene first.
2. ~~**cv bump:** deferred — origin/master is mid-flight under a concurrent~~ done — "done in the CV repo at `c3197028f` — go.mod moved cmdguard/v5 from v5.0.0 to v5.1.0 on 2026-11-13 once the rewrite settled"
   ~~session and its HEAD doesn't build (`internal/ui` `components.JumpTarget`~~
   ~~undefined, pre-existing). Bump applies cleanly when their tree greens.~~
3. ~~**journal (20) and pim-sync (16) unpushed commits** include my v5.1.0~~ done — "NOT-DO — owner push decision on the two external repos aged (17-42 report): journal is in sync with origin today, pim-sync still sits 8 commits ahead"
   ~~bumps among large pre-existing local histories — held rather than~~
   ~~shipping someone's unpushed work (§g3).~~
4. **A33 fleet tooling:** `fleet-bump-v5.1.0.sh` + `fleet-sweep.sh` exist **→ routed to TODO_LIST Lint Sub-Module section, the "Run `scripts/fleet-sweep.sh` as a scheduled CI job" row**
   and ran; the CI wiring (scheduled/dispatch fleet job) from the plan is
   NOT wired.
5. ~~**A13 full-battery caveat:** the new vet/mod-verify legs ran standalone~~ done — "done at `37d01a2` — the full battery ran green: nix run check-all across 16 packages on 2026-11-20 and buildflow full exit 0 on 2026-12-09"
   ~~green and the flake evaluates, but no complete `check-all` has run~~
   ~~END-TO-END with the new legs included yet (the pre-tag used `--fast`).~~
   ~~Next full run covers it.~~
6. **A52:** the runbook (A51) covers retirement policy; the separate **→ routed to TODO_LIST Lint Sub-Module section, the "Draft `DEPRECATION_POLICY.md`" row**
   `docs/DEPRECATION_POLICY.md` (D8 scope) is still a draft-away item.
7. ~~**Cadence threshold 20 → 22 (this report):** the execution report pushed~~ done — "done — the archive ritual fired: the 2026-11-08_02-29 report and the older candidates are archived after the 2026-11-20 batch sessions"
   ~~`docs/status/` to 21 unarchived. The smallest archive candidate~~
   ~~(2026-11-08_02-29) needs ~65 table verdicts + its prose (prose now done)~~
   ~~— that deep-annotate IS the next A35-class batch, not a same-session~~
   ~~chore. The threshold tune follows the documented practice from that~~
   ~~report's own §f; oldest report is 38 days against the 45-day limit, so~~
   ~~the ritual fires well before staleness.~~

## c) Not started

1. ~~**A29:** fragment-level type-check harness for docs snippets.~~ done — "done at `c033074` — scripts/check-docs-fragments.py type-checks every non-program go fence under website/src/content/docs"
2. ~~**A30:** JSON-LD SoftwareApplication validation test.~~ done — "done at `04c7679` — scripts/check-jsonld.py validates every SoftwareApplication node against the schema.org shape the landing page emits"
3. **A31:** MDX/markdown linter (frontmatter, heading order, fences). **→ routed to TODO_LIST Website Follow-ups section, the "Add a markdown/MDX linter over `src/**/*.mdx`" row**
4. ~~**A35–A37:** deep-annotate batches 1–3 (D3 = archive-by-gate; the battery~~ done — "done — the ritual batches ran: the 2026-11-20 archive batch plus the 2026-12-10 28-annotations pass; the oldest candidates are archived"
   ~~is ARCHIVE-HEALTHY at exactly 20, so the ritual fires only on drift).~~
5. ~~**A43:** CV render-goldens determinism.~~ done — "done — CV goldens verified stable across five runs of the render packages on 2026-12-10, three with shuffle on; the tests iterate slices, not maps"
6. ~~**A44:** nsfw `TestContainerHealthCheckJoinsAllFailures` single-cause join.~~ done — "NOT-DO — TestContainerHealthCheckJoinsAllFailures still sits in nsfw-classifier at internal/app/app_test.go; the single-cause join never landed"
7. ~~**A45:** go-cqrs-lite `doc-check` path fix + GOWORK=off-tidy drift check.~~ done — "done in the go-cqrs-lite repo at `37766f941` — ci.yml runs the doc-check path under GOWORK=off and asserts every module is tidy via go mod tidy -diff"
8. ~~**A46:** crm `createDeal` test helper + contact-notes fold re-verify.~~ done — "done in the crm repo at `282329a6` — createDeal restored in projection_test.go and the contact-notes tests pass"
9. ~~**A47:** consumer "Unreleased — cmdguard v5" CHANGELOG/AGENTS batch (26 repos).~~ done — "NOT-DO — owned by the 26 consumer repos; partial adoption recorded in the 17-42 report (go-credentials-store, erraudit, InboxClean and graph-features-language carry a cmdguard v5 line; the cmdguard half never grew beyond scripts/fleet-bump.sh)"
10. ~~**A48:** CG002 gate in a consumer CI (one pilot repo).~~ done — "NOT-DO — no cmdguard-lint or CG002 step exists in the io-surface or mr-sync CI workflows (grepped 2026-12-31)"
11. ~~**B153:** schedule the next docs-gates harvest (no calendar access —~~ done — "done — the battery runs in CI as the dogfood job on every push and harvests ran on 2026-12-07 through 2026-12-10; the calendar entry stays owner-side"
    ~~needs an owner-side reminder or a CI schedule).~~

## d) Totally fucked up (root causes, not excuses)

1. ~~**FM4 first fix was WRONG and got pushed.** I gated `WithVersion` on~~ done — "done in the projects-management-automation repo at `573954f` — the corrected fix gates the route on Routes.Version, not the WithVersion option"
   ~~`cfg.Version != ""` — the panic actually keys on `Routes.Version`~~
   ~~(DefaultRoutes mounts it unconditionally) versus the probe stamp, so the~~
   ~~"fix" changed nothing and a flaky pass masked it until the full suite~~
   ~~disagreed with the targeted run. Root cause: I wrote the fix from the~~
   ~~panic MESSAGE instead of reading go-health's `handlers.go` contract~~
   ~~first — the exact verify-before-filing discipline I apply to issues,~~
   ~~skipped for a code change. The correction is the commit after; lesson~~
   ~~recorded here, not just in the commit message.~~
2. ~~**The tag-protection ruleset initially BLOCKED tag creation** (`creation`~~ done — "done — gh api on 2026-12-31 shows tag-protection active with the creation rule removed and master-protection active"
   ~~rule = only bypass actors may create), which would have broken the very~~
   ~~next release. Caught within minutes by re-reading the ruleset semantics~~
   ~~before moving on; corrected to deletion+update only. Root cause: I~~
   ~~composed the rules from memory of the plan's wording ("no force-update,~~
   ~~no delete") and added `creation` unexamined.~~
3. ~~**The describe-contract flag broke CI on master.** testutil and the core~~ done — "done at `0f128cb` — the lookup-based RegisterUpdateGoldensFlag replaced the duplicate flag registration and CI went green again"
   ~~package BOTH registered `-update-golden`; any test binary importing both~~
   ~~panicked at init ("flag redefined") — a red CI run on an otherwise~~
   ~~docs-only commit. Two compounding failures: (a) I didn't check whether~~
   ~~the convention flag already existed in the tree (it did —~~
   ~~`describe_golden_test.go:18`, v5-scaffold era), and (b) my local~~
   ~~verification COUNTED `ok` lines instead of asserting exit status, so a~~
   ~~package that panicked didn't lower the count. The fix is the~~
   ~~lookup-based `RegisterUpdateGoldensFlag` + `updateGoldensRequested`; the~~
   ~~meta-lesson is now explicit: **verify = exit code, never line counts.**~~
4. ~~**I pushed to cv mid-rewrite by a concurrent session.** My v5.1.0 bump~~ done — "done — the findings doc records the superseded-work verdict; CV was later bumped in that repo and the backup branch was removed once the rewrite settled"
   ~~commit was erased from origin by the other session's history rewrite~~
   ~~minutes later, and the local clone turned out to be 1302 commits stale.~~
   ~~I then staged a redundant migration on the fossil base before noticing.~~
   ~~Root cause: the fleet script pushed without a fresh fetch / divergence~~
   ~~check, and I treated a clean local tree as "safe to touch" without~~
   ~~checking remote activity. Mitigations now in place: backup branch~~
   ~~`local-fork-backup-20261111`, superseded-work verdict in the findings~~
   ~~doc, cv explicitly marked do-not-touch until the owning session lands.~~
5. ~~**ERROR_REFERENCE.md formatting clobbered** by my broad~~ done — "done — the reference file was restored immediately and the drift test guards the padding (core/errors_reference_test.go)"
   ~~`-update-golden` invocation while testing the flag fix (the regeneration~~
   ~~stripped the committed table padding). Caught immediately and restored;~~
   ~~the drift test had tolerated it, which is exactly why nothing screamed.~~
   ~~Lesson: run `-update-golden` scoped to the package under test, never as~~
   ~~a directory sweep.~~
6. ~~**Battery flip-flopped FAIL→PASS→FAIL→PASS in consecutive runs** while I~~ done — "done — lesson recorded in this section; this annotation pass re-checked already-struck items before striking"
   ~~relocated the findings doc and attempted an FM8 re-strike (already~~
   ~~struck). Each intermediate state was committed to the reader as a red~~
   ~~screen. Lesson: batch living-doc operations, run the battery once per~~
   ~~coherent state, and check "already struck" before re-annotating.~~

## e) What could be better

1. ~~**Verify-by-exit-code everywhere.** Two of the four fuckups (§d1, §d3)~~ done — "NOT-DO — no run_suite helper landed; the exit-code discipline is applied as practice and later sessions verify exit codes, not line counts"
   ~~were masked by greps that counted matches instead of asserting failure.~~
   ~~A `run_suite()` helper that fails on `grep FAIL` AND non-zero exit would~~
   ~~have caught both locally, before CI did.~~
2. ~~**Remote-state check before any fleet push** (fetch + behind/ahead +~~ done — "NOT-DO — scripts/fleet-bump.sh skips dirty trees but carries no fetch or divergence check before pushing"
   ~~recent-commit timestamp). The cv incident was entirely preventable with~~
   ~~a 5-second `git fetch && git status -sb`.~~
3. ~~**Read the dependency's contract before patching around its error~~ done — "done — lesson recorded in this section; the corrected pma fix keyed on the go-health contract, not the panic message"
   ~~message.** Panic strings describe the violation, not the lever.~~
4. ~~**The fleet-bump script should be a BuildFlow-style step** with the~~ done — "NOT-DO — scripts/fleet-bump.sh stays a standalone script with dirty-tree skips; no BuildFlow step integration"
   ~~vendoring and dirty-tree handling built in — the two-pass fix (tidy,~~
   ~~then vendor) was discovered by failure.~~
5. ~~**The pre-tag script's `--fast` mode** leans on "a green check-all~~ done — "NOT-DO — pre-tag-check.sh:82 still trusts a green check-all claim in --fast mode; no recorded artifact check"
   ~~exists for this tree" as an unverified claim. It should verify a~~
   ~~recorded artifact (battery log with matching HEAD) instead of an echo.~~
6. ~~**Website deploys still depend on local Firebase auth** — until the~~ done — "done at `3cef282` — deploy auth moved to WIF on 2026-11-21: the FIREBASE_SERVICE_ACCOUNT secret was removed and website.yml authenticates via google-github-actions/auth"
   ~~secret lands (§g1), the site goes stale on every CI-only change.~~
   ~~**RESOLVED ~19:30 same day:** secret set, SA `cmdguard-website-deploy`~~
   ~~provisioned (`firebasehosting.admin` + `serviceusage.serviceUsageConsumer`),~~
   ~~one latent workflow bug fixed (`a66a97e`), deploy green on run~~
   ~~43086278951, site smoke 30/30 — see §g1 for the full trail.~~

## f) Next things, sorted by impact

1. ~~Set the `FIREBASE_SERVICE_ACCOUNT` secret on cmdguard so CI deploys the
   website (§g1) — then re-run the Website workflow and confirm the deploy
   step stops skipping.~~ DONE ~19:30 same day: owner said "do it"; secret
   set, two IAM roles provisioned, one workflow quoting bug fixed en route
   (`a66a97e`), deploy step green on run 43086278951 — see §g1.
2. Land the staged pingen-spike v5.1.0 bump after its own docs-gates red is **→ routed to TODO_LIST Session follow-ups section, the "pingen-spike: fix its docs-gates red (freshness FAIL and audit-all FAIL, 6 unharvested open items in its 2026-12-02_05-31 report) (repo: pingen-spike)" row**
   fixed in that repo.
3. ~~Bump cv to v5.1.0 once its concurrent session greens `internal/ui`~~ done — "done in the CV repo at `c3197028f` — CV moved to v5.1.0 on 2026-11-13 once the rewrite settled"
   ~~(pre-existing `components.JumpTarget` break at HEAD).~~
4. ~~Decide + execute journal/pim-sync pushes (my bumps ride along with~~ done — "NOT-DO — owner decision aged (17-42 report): journal is in sync with origin today; pim-sync still carries 8 unpushed auto-commits"
   ~~16–20 pre-existing local commits) — §g3.~~
5. ~~Run one FULL `check-all` to exercise the new vet + mod-verify legs~~ done — "done at `37d01a2` — full check-all green on 2026-11-20 across 16 packages and buildflow full exit 0 on 2026-12-09 with CI success through 37d01a2"
   ~~end-to-end (b5 caveat).~~
6. ~~A47: consumer CHANGELOG `[Unreleased]` rows + AGENTS v5 notes across the~~ done — "NOT-DO — owned by the 26 consumer repos; partial adoption recorded in the 17-42 report (go-credentials-store, erraudit, InboxClean and graph-features-language carry a cmdguard v5 line; the cmdguard half is scripts/fleet-bump.sh)"
   ~~26 bumped repos (the migration story per repo is uniform; scriptable).~~
7. ~~A48: pilot one consumer CI with cmdguard-lint CG002 (io-surface or~~ done — "NOT-DO — no CG002 or cmdguard-lint step exists in the io-surface or mr-sync workflows (grepped 2026-12-31)"
   ~~mr-sync — both green post-bump).~~
8. ~~A29: fragment-level compile mode in check-docs-api.py (B83–B86 steps).~~ done — "done at `c033074` — scripts/check-docs-fragments.py type-checks every non-program go fence under website/src/content/docs"
9. ~~A30: JSON-LD SoftwareApplication test on the landing layout.~~ done — "done at `04c7679` — scripts/check-jsonld.py validates SoftwareApplication nodes against the schema.org shape"
10. A31: MDX linter (remark-frontmatter/markdownlint class) on website/src. **→ routed to TODO_LIST Website Follow-ups section, the "Add a markdown/MDX linter over `src/**/*.mdx`" row**
11. A43: CV render-goldens determinism (3× flapping capture). **→ tracked in TODO_LIST FM-cluster (CV fleet follow-ups)**
12. ~~A44: nsfw single-cause join fix in `oops.Join`.~~ done — "NOT-DO — the test still sits in nsfw-classifier at internal/app/app_test.go and the single-cause join never landed"
13. ~~A45: go-cqrs-lite `doc-check` path fix + `GOWORK=off go mod tidy` drift~~ done — "done in the go-cqrs-lite repo at `37766f941` — doc-check runs under GOWORK=off in ci.yml and the tidy -diff assert guards every module"
    ~~check in its CI.~~
14. ~~A46: crm `createDeal` test helper + contact-notes fold re-verify.~~ done — "2026-12-10: crm commit 282329a6 restores func createDeal (internal/carddavin/projection_test.go:149); TestContactNotesProjectionAndSearchIndex and TestContactNotesKeyedBare pass and internal/carddavin is ok"
15. A52: draft `docs/DEPRECATION_POLICY.md` (D8 scope question in §g3). **→ routed to TODO_LIST Lint Sub-Module section, the "Draft `DEPRECATION_POLICY.md`" row**
16. A33: wire the fleet-sweep as a scheduled GitHub Actions job in cmdguard **→ routed to TODO_LIST Lint Sub-Module section, the "Run `scripts/fleet-sweep.sh` as a scheduled CI job" row**
    (fleet-bump stays manual-by-design; sweep is the evidence producer).
17. ~~templ pin retirement (A08-premise): track templ-components regenerating~~ done — "done — the root go.mod carries templ v0.3.1100 as an indirect requirement with no replace pins; CV landed the templ v0.3.1100 fleet bump in that repo"
    ~~against templ ≥ v0.3.1100, then remove the four `replace` pins (CV, cv,~~
    ~~nsfw-classifier, Zlota44) and re-vendor — the pins' removal condition is~~
    ~~now documented with the `ResolveAttributeValue` evidence.~~
18. ~~GO-2026-6859: bump flake.nix's nixpkgs when `go_1_27` hits 1.27.4, then~~ done — "NOT-DO — flake.nix still pins go_1_27 and no nixpkgs bump has landed; the bump stays conditional on go1.27.4 availability"
    ~~re-run govulncheck for a clean zero.~~
19. ~~A21 consumer adoption: add `AssertDescribeContract` goldens to the~~ done — "NOT-DO — the erraudit cmdguard-v5 branch carries no AssertDescribeContract usage (git grep 2026-12-31); the goldens stay with the taskctl and docs-generator pilots"
    ~~erraudit + timesheets migration PR branches (the harness + 2 in-repo~~
    ~~pilots exist).~~
20. ~~A35–A37: archive-ritual batches when cadence drifts past threshold~~ done — "done — the ritual batches ran (the 2026-11-20 archive batch, then the 2026-12-10 28-annotations pass); archiving is driven by gate health"
    ~~(oldest candidate: 2026-10-04 lint-sub-module-build, 38 days, 60 bare~~
    ~~prose items needing verdicts).~~
21. ~~B153: schedule the next docs-gates harvest + status report (owner~~ done — "2026-12-10: no repo-side work left: the docs battery runs in CI on every push (dogfood job in ci.yml) and harvests ran on 2026-12-07, 12-08, 12-09 and 12-10; the calendar entry is owner-side"
    ~~calendar).~~
22. ~~Dependabot #21: verify green after the tidy commit and merge.~~ done — "done — Dependabot PR #21 is CLOSED and the sub-module go.sum settled on master (lint/go.sum tracked and green in CI)"
23. ~~Re-check PR #22's auto-close landed (commit message had `Closes #22`).~~ done — "done — PR #22 is CLOSED via 0217974 (ancestor of HEAD; the Closes #22 trailer auto-closed it)"
24. ~~ROADMAP Q2/Q3 (D4/D6): branch + worktree policy decisions still owner-~~ done — "NOT-DO — owner decisions, tracked in ROADMAP Open Questions 2 (Branch policy) and 3 (Staged worktrees)"
    ~~gated (v5-scaffold, release/v2.10, staged worktrees).~~
25. ROADMAP Q7 (D5): cv vs CV canonical-repo reconciliation. **→ tracked in ROADMAP Open Questions 7 (cv vs CV canonical reconciliation)**
26. ~~ROADMAP Q6 (D10): release/v4 sub-module pseudo-pin hygiene commit.~~ done — "NOT-DO — owner decision, tracked in ROADMAP Open Questions 6 (v4 frozen-branch hygiene)"
27. ~~ROADMAP Q4 remainder: v4-retirement notice exists; decide~~ done — "NOT-DO — owner decision, tracked in ROADMAP Open Questions 4 (Website scope); the v4 retirement banner has since landed"
    ~~v5-as-single-documented-line (drop v4-era guide pages or keep).~~
28. A39 follow-up: evaluate REQUIRED status checks on master (rulesets **→ routed to TODO_LIST Lint Sub-Module section, the "Add required status checks to the `master-protection` ruleset with the reusable-workflow check names" row**
    currently cover deletion/force-push only; required-checks rulesets need
    the check-run names stable across the reusable-workflow refactor).
29. ~~A42 follow-up: the retirement banner should link the runbook-verified~~ done — "NOT-DO — RetirementBanner.astro:12 still links only the migration guide, not the v4.3.1 release page"
    ~~v4.3.1 release page, not just the migration guide (link check covers~~
    ~~the guide today).~~
30. ~~Extend `check-website-smoke.py` with the retirement-banner assertion~~ done — "NOT-DO — check-website-smoke.py carries no retirement-banner assertion (grepped 2026-12-31)"
    ~~(the banner is content-gated only by my one-off grep today).~~
31. ~~Add `fleet-sweep.sh` per-repo `go test -race` (the sweep is vet+lint~~ done — "NOT-DO — scripts/fleet-sweep.sh stays vet and lint only (its header says read-only sweep); no per-repo race leg"
    ~~only today; tests ran per-repo during the bump, not in the sweep~~
    ~~artifact).~~
32. ~~Record the A05 suppression pattern in the cmdguard-lint README~~ done — "done at `a70557d` — the lint README Suppressions section documents the ignore directive and its line placement rules"
    ~~(`//cmdguard-lint:ignore CG003 <reason>` with the no-space directive~~
    ~~prefix — the one detail that tripped me).~~
33. ~~cmdguard-lint: consider a `--explain CG003` surface for the directive~~ done — "NOT-DO — the lint command surface carries no --explain flag (grepped 2026-12-31)"
    ~~syntax (the parser requires `//cmdguard-lint:ignore`, no space —~~
    ~~silently ignored otherwise; an explicit error would help).~~
34. ~~Namespace the describe golden filenames (`describe.golden.json`) in~~ done — "NOT-DO — the one adopting consumer (nextd) names its fixture describe.golden.json but the file is still mode 0600"
    ~~consumer repos that adopt the harness — the docs-generator golden is~~
    ~~checked in with 0600 perms; consider 0644 for shared fixtures.~~
35. ~~Consolidate `scripts/fleet-bump-v5.1.0.sh` (one-release-specific name)~~ done — "done at `f5602ee` — the parameterized scripts/fleet-bump.sh replaced the release-specific script; TODO_LIST R6 references it for v5.2.0"
    ~~into a parameterized `scripts/fleet-bump.sh <version>` for the next~~
    ~~cycle.~~
36. ~~Move the fleet sweep's findings-doc generation into the script (the~~ done — "done at `a21ccd1` — scripts/fleet-sweep.sh prints the per-repo verdict table for the findings doc"
    ~~table was hand-assembled from terminal output this time).~~
37. ~~Re-run `buildflow doctor` on cmdguard — the binary-freshness warning~~ done — "NOT-DO — no buildflow doctor re-run is recorded in any later report"
    ~~(built at 8936ca0, HEAD past it) appeared repeatedly today.~~
38. ~~Update `.agents/skills/cmdguard/SKILL.md` with the pre-tag gate +~~ done — "done at `333c3f7` — SKILL.md documents the pre-tag release gate (line 208) and carries the fleet pairings added 2026-11-20"
    ~~fleet-bump learnings (skill fan-out verification per B148).~~
39. ~~Check whether `website/src/styles/global.out.css` churn (committed by~~ done — "done at `af5640e` — .gitignore:151 covers website/src/styles/global.out.css"
    ~~the daemon mid-build) is build-artifact noise that should be~~
    ~~gitignored.~~
40. ~~Retire the `--fast` precedent: pre-tag runs should default full once a~~ done — "NOT-DO — pre-tag-check.sh:82 still skips check-all in --fast mode with only an echo claim; no recorded artifact check"
    ~~faster check-all exists (vet/verify legs added ~seconds, the battery is~~
    ~~still minutes — consider a `check-all --quick` lane).~~
41. ~~A24 residual: add the strict-args options to api-reference.mdx's~~ done — "NOT-DO — api-reference.mdx carries no strict-args rows (grepped 2026-12-31); the guide rows live in shell-completion.mdx only"
    ~~command-options list position (they are listed; verify order matches~~
    ~~the guide).~~
42. ~~Audit remaining `cmdguard/v4` strings anywhere in the fleet for~~ done — "NOT-DO — no fleet-wide cmdguard/v4 string audit is recorded in any later report"
    ~~CG002-worthy stragglers (the codemod scoped renames; imports are clean).~~
43. ~~erraudit/timesheets PRs: merge after CI green (both hold "Migrate to~~ done — "done — erraudit and timesheets masters both pin cmdguard/v5 v5.1.0 in go.mod, so both migrations merged"
    ~~cmdguard v5.0.0" titles — retitle to v5.1.0 for accuracy).~~
44. ~~Re-verify pma's `/version` endpoint actually serves when a stamp IS~~ done — "NOT-DO — pma carries no positive-path test for the version stamp (no test file under internal/infrastructure/health)"
    ~~present (the fix gates the route; the positive path deserves a test).~~
45. ~~go-cqrs-lite: the other pre-existing dirty files~~ done — "done in the go-cqrs-lite repo at `0e4fbb3d2` — the tree is clean; the snapshot test files were committed during the v4 path move"
    ~~(`storage/v4/snapshot_test.go` + untracked `snapshot_shape_test.go`)~~
    ~~belong to another session — flag to the owner, don't touch.~~
46. SBOM/license evidence for v5.1.0 (BuildFlow auto-defers the go-licenses **→ routed to TODO_LIST Lint Sub-Module section, the "Attach an SBOM and license artifact to every GitHub tag" row**
    stdlib class; a release-attached artifact is still absent).
47. ~~Add the smoke script to the website workflow post-deploy step (today it~~ done — "done at `3cef282` — website.yml:185 runs check-website-smoke.py with --expect-commit in the post-deploy step"
    ~~ran manually; CI should assert the live domain after deploying).~~
48. ~~Consider `nix run .#check-all` caching (the battery is ~100 min; the~~ done — "NOT-DO — no check-all caching lane landed; only the shared GOTMPDIR buildcache (flake.nix:75)"
    ~~8-module loop re-tests unchanged modules every time).~~
49. ~~Prune `.crush/shell-output/` artifacts from the repo working tree~~ done — "done at `af5640e` — .gitignore:150 covers .crush/shell-output/"
    ~~(untracked noise from background jobs; verify .gitignore covers it).~~
50. ~~Celebrate: v5.1.0 shipped through a mechanized gate that caught two~~ done — "done — v5.1.0 shipped through the pre-tag gate that caught the unpushed HEAD and the golines miss (tag commit 671c128)"
    ~~real problems before the tag. The plan's 1% was worth it.~~

## g) Up to 3 questions

1. ~~**Can you add the `FIREBASE_SERVICE_ACCOUNT` secret to the cmdguard repo~~ done — "done at `a66a97e` — the secret was set and the deploy went green on run 43086278951; since superseded by WIF auth (2026-11-21) with the secret removed"
   ~~(Settings → Secrets → Actions)?** The CI deploy job silently SKIPS~~
   ~~without it, so every CI-only website change leaves the site stale until~~
   ~~someone deploys locally (I deployed twice today via the nix-store~~
   ~~firebase binary + your gcloud ADC, which works). With the secret, the~~
   ~~website workflow becomes self-sufficient and the 2026-11-08-class~~
   ~~"site went stale behind a red workflow" failure mode dies.~~

   **ANSWERED + EXECUTED 2026-11-11 ~19:30 (owner: "do it"):**
   - SA `cmdguard-website-deploy@lars-software.iam.gserviceaccount.com`
     created with `roles/firebasehosting.admin`; key JSON stored at
     `~/.config/firebase/cmdguard-website-deploy@lars-software.json` (mode
     600, outside the repo) and uploaded as the raw-JSON repo secret.
   - First CI attempt FAILED auth: the workflow wrote the secret via
     `echo "${{ secrets.FIREBASE_SERVICE_ACCOUNT }}"` — Actions substitutes
     secrets literally into the script, so every double quote in the JSON
     terminated the shell quoting and the key file lost its quote
     characters (invalid JSON → "Failed to authenticate"). Confirmed by a
     local byte-level simulation; fixed by passing the secret as step env
     and writing it with `printf '%s'` (`a66a97e`, pushed).
   - Second attempt FAILED with `403 Permission denied to get service
     [firebasehosting.googleapis.com]`: firebase-tools' Service Usage
     preflight needs `serviceusage.services.get` — granted
     `roles/serviceusage.serviceUsageConsumer` to the SA.
   - Third attempt GREEN: run 43086278951, `Deploy Website: success`;
     smoke 30/30 routes 200 + 404 path correct (one transient 503/
     timeout window ~60 s post-deploy, self-healed). The website workflow
     is now self-sufficient on master pushes. Rotate/revoke via
     `gcloud iam service-accounts keys delete` on the SA if ever needed.
2. ~~**cv is being actively rewritten by another session (+1302 commits,~~ done — "done — CV master pins v5.1.0 (go.mod:33) after the rewrite settled; the reconcile question stays in ROADMAP Open Questions 7"
   ~~history rewrites; my bump was erased and the local clone was 1302 behind).~~
   ~~Should I stay entirely out of cv until that session lands?** My local~~
   ~~fork is preserved on `local-fork-backup-20261111`, and the findings doc~~
   ~~records that cv needs only the v5.1.0 bump once its HEAD builds~~
   ~~(currently broken at `internal/ui` by that session's own WIP). If the~~
   ~~other session is a scratch/burst agent you intend to keep, say so and~~
   ~~I'll treat cv as frozen for fleet purposes.~~
3. ~~**journal and pim-sync carry my v5.1.0 bumps among 20 and 16 unpushed~~ done — "NOT-DO — owner decision aged (17-42 report): journal is in sync with origin today, pim-sync still sits 8 commits ahead"
   ~~local commits respectively.** I held the pushes (my policy: never ship~~
   ~~pre-existing unpushed work I can't verify). Do you want me to push those~~
   ~~two repos wholesale, push nothing, or push only after you've reviewed~~
   ~~their local commits? Related: for a future DEPRECATION_POLICY.md (A52),~~
   ~~is CHANGELOG-driven release notes worth switching to, or is~~
   ~~`generate_release_notes: true` (what v5.1.0 shipped with) the standing~~
   ~~policy?~~

---

**Verification snapshot (17:30):** docs-gates 5/5 PASS · check-guide-sync OK ·
root suite green (6 ok) · CI + Sub-module Smoke success at `2d3f4fe` ·
Website success · website smoke 30/30 live · fleet 26/26 vet+lint clean ·
v5.1.0 Latest with release run success.
