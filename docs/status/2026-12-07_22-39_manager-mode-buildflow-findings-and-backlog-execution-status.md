# Status: Manager-mode execution — BuildFlow findings + TODO backlog (2026-12-07 22:39)

**Created:** 2026-12-07 22:39 CET · Crush session (manager mode: one item per prompt to z.ai
`glm-5.3-flash` / `glm-5.4` subagents, max 4 in flight, single verify commands run by the manager) ·
backlog basis: `TODO_LIST.md` open rows plus the `buildflow --fix --build-mode=full` report the owner
pasted (exit 69, 202/245 steps, 888 findings, `ruff-check-fix` repair failed) and the red master CI
run 47862861599 (`dogfood` job).

**Scope line.** VERIFIED this session (fresh command output): `ruff check` clean on all three
Python gate scripts; `python3 scripts/check-website-links.py` OK (29 pages); `actionlint
.github/workflows/website.yml` exit 0; `go test ./examples/taskctl -count=1` ok (includes the new
`TestMachineContractGuideExcerptMatchesGolden` and `TestDescribeContract`); `gofmt`/`go build`/`go
vet` on `pkg/cmdguard/v5` after the `cli.go` split (914 -> 828 lines); the three error-reference
tests in `pkg/cmdguard/v5` pass; `docs-freshness --pre-flight` SAFE + `--land-parity` OK + `dprint
check` for the ROADMAP line; `docs-gates annotate .` CLEAN (3270 struck items). NOT verified: a
full `buildflow` re-run after the fixes (never overlapped with the owner's run; the 10 steps that
were skipped behind the ruff failure are still unseen); CI on the new commits (the auto-commit
daemon has not pushed since `723a2fa`, so the last observed master CI run is still the red
`dogfood` one); the `cmdguard-lint`, `lychee` and `vulnix` steps after their fixes (fixes verified
by their own tools, not by the BuildFlow step); `golangci-lint` on the files subagents touched;
`nix flake check`; the website build.

## Session summary

Input: "get this all done" in manager mode. Two sources of work were in play and I merged them
wrongly at first: the open TODO_LIST rows and the pasted BuildFlow report. The BuildFlow report is
the real subject (the owner pasted it and re-sent the directive twice); the TODO rows overlap it
heavily (SA3/SA6 are the erraudit findings, SA13 is the cadence counter, SA11 was a doc drift).
Biggest findings: (1) master CI is red only because of the docs battery, and only because the
exit-code ledger pushed the tokens `exit` and `code` over the generic threshold, so an archived
brainstorm item ("ternary exit code") lost its coincidental match; routed to ROADMAP with a
pre-flighted line. (2) The docs battery behaves differently locally than on CI: CI pins docs-gates
`v0.3.1`, the system binary is `v0.6.0+6`, and since `v0.4.0` the matcher requires the tokens to
share ONE living line, which turns 1 unharvested item into 152. (3) `go-output` serves the
registered formats in map order, so cmdguard's `--output` help text (and the flag `usage` the
`describe` contract carries verbatim) reshuffles per process; the taskctl golden was never
byte-stable, a subagent band-aided it in a test helper, and the root fix now sorts in
`initOutputFlag`. (4) The six "struck" SA rows in TODO_LIST were formatter mangled (`| ~~   |`
partials, verdicts stripped, status cell dropped), which is exactly why the cadence counter
reported 0 struck DONE rows on 2026-11-22.

## a) FULLY DONE

- **CI-red root cause fixed at the docs layer.** ROADMAP gained one pre-flisted line routing the
  archived item "Ternary exit code (`--min-confidence` -> exit 2 triage)" (docs/status/archived/
  2026-10-04_08-30, item 18): `--min-confidence` triage verdict bullet under "Exit-code and
  harness candidates" (commit `dccd393`). First wording was UNSAFE (would have genericized
  `policy`/`docs` and flipped 3 other items); reworded until SAFE.
- **SA11** — `docs/ERROR_REFERENCE.md` head corrected v4 -> v5 (title, facts path, regenerate
  command, three Go snippets; generated block untouched) (`fed7753`). `rg v4` prints nothing.
- **SA9** — `lint/README.md` gained `## Known limitations` (`bcc8500`). The backlog premise was
  wrong: an explicit type never blocks tracing (`topLevelVarCalls` never reads `ValueSpec.Type`);
  the real gaps are "assigned, not declared", "constructor wrapped in another call", and dot-imported
  bare `NewCLI(...)`. Rules-table guard + cross-file tests pass.
- **SU44** — `examples/taskctl/describe_docs_excerpt_test.go` pins the website guide's
  `taskctl describe` excerpt to the committed golden (75 excerpt lines compared, 9 elision lines
  skipped, 40-line floor against vacuous passes). The test found the mdx and the golden disagreeing;
  truth was on the mdx side (it was re-pasted from the real binary on 2026-11-21) and the golden
  fixture was the less faithful side: `newEmptyTestCLI` now builds through `buildApp`
  (`59636c2`, `cadbde3`) and the golden was regenerated. Whole package green.
- **`--output` help nondeterminism, root fix** — `pkg/cmdguard/v5/cli_output.go` sorts the format
  names before building the help string (`94128c6`), so help text and the `describe` flag `usage`
  are byte-stable across processes.
- **W4** — `scripts/check-jsonld.py` (210 lines, stdlib only, executable, ruff clean under
  SIM/EXE/B/F/E/W) validates the `SoftwareApplication` JSON-LD of the built site (`7b488bc`,
  `04c7679`). Passes against `website/dist`; exit 2 with a build hint when dist is missing.
- **BuildFlow `ruff-check-fix` repair failure (the only hard-failed step)** — all 16 ruff errors
  cleared: `scripts/check-docs-api.py` (EXE001, 9x SIM115 via a `read_text` helper and a
  `with open` loop, 3x PLW1510 `check=False`) and `scripts/check-website-links.py` (EXE001, SIM115,
  SIM102). `ruff check` on the three scripts: "All checks passed!" (`1670691`, `4b59b85`, `a0d2e28`).
- **BuildFlow `actionlint`** — `.github/workflows/website.yml` step "Verify live-doc import paths"
  now reads the file list with `while IFS= read -r file ... done < <(...)` instead of
  `for file in $(...)` (SC2013). `actionlint` exit 0; local dry-run of the loop prints
  `ERRORS=[]` (`934ca86`).
- **BuildFlow `file-size-check` (error)** — `pkg/cmdguard/v5/cli.go` 914 -> 828 lines; the three
  reuse-reset helpers (`resetFlagStateForReuse`, `resetFlagSet`, `resetStringSliceFlagValue`)
  moved verbatim into the new `pkg/cmdguard/v5/cli_reuse.go` (96 lines); two imports dropped from
  cli.go (`ab656b4`, `cfb0305`). gofmt/build/vet clean, reuse tests pass.
- **BuildFlow `binary-check` + `go-structure-linter` executable-in-repo (errors)** — the two 18 MB
  committed build outputs `examples/config-explain/config-explain` and
  `examples/docs-generator/docs-generator` (swept in by the auto-commit daemon on 2026-11-08, zero
  references in the repo) are untracked with `git rm --cached` and trashed; `.gitignore` now lists
  each example's binary path (`1670691`, `4b59b85`).
- **BuildFlow `lychee`** — the live-doc hit was a false positive: `` `WithPreRunE[T, F](fn)` `` in
  a table cell parses as a markdown link to `docs/fn`; cell rewritten as two code spans
  (`41f1e73`). New `lychee.toml` excludes the four point-in-time directories the
  `quality/lychee-archived-docs` preflight named (architecture-understanding, brainstorming, design,
  proposals `/archived`), which also clears that preflight warning.
- **BuildFlow `vulnix` scan target** — the stale `result` symlink (dated Oct 4, pointing at a
  `treefmt-check` store path) that vulnix scanned instead of the flake's own outputs was trashed.
- **`cmdguard-lint` fixture (error)** — `docs/migration_v4_v5/roundtrip/_fixture/main.go` carries
  reason-bearing `//cmdguard-lint:ignore` directives for CG002 (deliberate v4 import) and CG008
  (minimal fixture, no version source) (`8f7a7db`); gofmt clean. The BuildFlow step itself has not
  been re-run yet.
- **Report annotation** — item 18 of the 2026-11-22 19-23 report ("SA11 execution") struck with
  `done at fed7753` through the writer (`emit-keys` -> `status-items --verify` -> apply) (`80e8c60`).
- **TODO_LIST repair, step 1** — the six formatter-mangled rows SA1/SA2/SA4/SA5/SA7/SA10 restored
  byte-exact from `3b04e8c` (`951d2ef`), so the strike -> purge batch can run on clean rows.
- **Triage of the open rows (done-but-unstruck, evidence collected, strike pending):** H9b
  (`ca7528d`), SU3 (`39a0cce`), SU18 + SU19 (`864499f`), SU46 (`e54987f`), FM1 (every consumer
  `go.mod` pins `v5.1.0`, checked 2026-12-07), SA12 (CI regenerated the badge on master: `05a0e59`,
  `516cc41`, title "coverage (all modules): 86.1%").
- **SA13 root cause (not yet written to memory):** the cadence counter counts table rows that carry
  BOTH a `~~` strike AND a DONE status cell (`internal/docscadence/classify.go`); the 2026-11-22
  strikes were whole-line strikes over rows whose status cell still read "TODO", so 0 counted, and
  the pre-commit dprint pass then re-wrapped them into `| ~~   |` partials and dropped the verdicts.

## b) PARTIALLY DONE

- **SU44 follow-through (in flight when this report was written).** A subagent is removing the
  test-only band-aid `normalizeOutputFlagUsage` from `examples/taskctl/main_test.go` now that the
  library sorts; the helper and its doc-comment sentence were still present at 22:39.
- **md-go-validator (7 findings in 5 files).** Two files are being handled by subagents
  (`docs/CLI_DESIGN_PRINCIPLES.md`, `docs/MIGRATION_FROM_COBRA.md`); QUICKSTART, TUTORIAL and
  `docs/planning/go-composable-business-types-usage.md` are untouched.
- **W4 wiring.** The gate exists and passes but nothing runs it: not in `scripts/pre-tag-check.sh`,
  not in `.github/workflows/website.yml`.
- **The docs battery on master.** The fix for the one CI-visible unharvested item is committed,
  but CI has not run on it (nothing pushed since `723a2fa`), and locally the newer binary reports a
  different, larger debt (152 items, see c).
- **TODO_LIST strike -> purge.** Restored rows are ready; the batch strike (`docs-strike --apply`
  per row) plus `docs-gates purge . --apply` for about 20 done rows was interrupted by this status
  request and has not run.
- **cmdguard-lint / lychee / vulnix steps.** Each fix was verified with the underlying tool, not
  with the BuildFlow step; a single `buildflow` pass over those three steps is still owed.

## c) NOT STARTED (noticed, deliberately deferred to the next instruction)

- **erraudit: 489 warnings in 5 module contexts** (root 423, lint 36, flightrecorder 13, schema 11,
  prompts 6): "returns bare error interface" and "%w outside go-error-family". This is the
  documented accepted posture (AGENTS.md) held by prose only; SA3 asks for a machine artifact, SA6
  for the `erraudit fix` dry-run + `--type-aware` sweep. Nothing done.
- **go-auto-upgrade: 49 findings** (lo dependency missing in root + lint, 3x "file left on
  encoding/json v1" for the lint CLI, manual Filter/Map/Reduce/SliceToMap suggestions,
  `lo.FromPtr` suggestions). Nothing done.
- **branching-flow: 71 findings** (INDEX_OUT_OF_RANGE clusters in `flags_suggest.go` and
  `lint/rules_table.go`, PHANTOM-COLLISION naming flows, PHANTOM-TRANSPOSE same-type param pairs,
  one UNSAFE_TYPE_ASSERT at `flags_validate.go:434`, one NIL_POINTER_DEREF at `scope.go:214`, large
  structs, BOOL_BLIND). Nothing triaged.
- **art-dupl: 99 warnings**, overwhelmingly table-driven test and fixture sibling patterns.
  Nothing triaged.
- **library-policy: 26 warnings**: 20x "USE charm.land/fang/v2 with cobra" on files that import
  cobra (cmdguard IS the cobra wrapper with fang integrated), 5x "samber/do requires go-health"
  (missing companion), 1x "USE encoding/json/v2" in `lint/cmd/cmdguard-lint/main.go`.
- **go-structure-linter leftovers:** AGENTS.md 486 lines (error; owner decision D13 accepts it),
  `assets/` suggestion (warning), `internal/` suggestion (warning), README lacks an installation
  section (info), three testdata-directory infos.
- **module-inventory: 13 infos** about the LOCAL, untracked `go.work` carrying fourteen
  `/home/lars/projects/go-output/*` `use` lines another session added. Not mine; left alone.
- **vulnix: 33 advisories** in nixpkgs derivations (binutils, ShellCheck, Diff, async, ...). The
  poisoned scan target is gone; the advisories themselves were not triaged.
- **doc-files-age-check:** README.md untouched for 15 days (warning). Left alone until there is a
  real README change to make.
- **docs-gates under the v0.4+ same-line quorum:** 152 unharvested items corpus-wide (145 "tokens
  never share one living line", 7 generic-only; bulk in the 2026-11-02/08/11 reports), 3 of them in
  the then-newest report. `.docs-gates.json` pins cadence only; the CI pin is three releases stale.
- **TODO rows W2 (fragment type-check harness), W6 (MDX linter), L6 (golangci-lint module-plugin),
  SA8 (owner decision), cross-repo rows SU9/SU11/SU12/SU13/SU20/SU40.** Untouched.
- **Living docs for this session:** no CHANGELOG `[Unreleased]` entries, no FEATURES.md rows, no
  AGENTS.md memory update yet.

## d) TOTALLY FUCKED UP

- **I misread the assignment for about two and a half hours.** "Get this all done" arrived together
  with the pasted BuildFlow report; I treated it as "work the TODO_LIST" and spent the first stretch
  on backlog archaeology. The owner had to re-send the identical directive twice. The pasted
  command output WAS the task.
- **A failing test sat on master for roughly 90 minutes.** The SU44 subagent correctly refused to
  weaken its new test and left it red in the tree (mdx vs golden mismatch); the auto-commit daemon
  committed it (`f8bf40b`, 19:53) and the fix landed around 21:25. Had anything pushed in that
  window, the `test (1.27)` job would have been red. A red-by-design test must never be left in the
  working tree: the dispatch should have said "report the mismatch without committing the test
  file" or I should have fired the follow-up immediately.
- **A subagent band-aided a real bug.** Instead of reporting "the golden cannot be byte-stable
  because the library renders map order", the fixture got a sorting helper in a test file. I caught
  it only while reading the diff. The root fix is in now; the band-aid removal was still in flight.
- **Provider outages killed four agents mid-flight.** z.ai GLM-5.4 hit its 5-hour usage limit
  (reset 2026-12-08 04:04), then the local z.ai proxy (`127.0.0.1:8107`) refused connections and
  four flash agents died between edit and report. I verified their edits by running the commands
  myself instead of trusting reports. Lesson: prompts must say "make the edit, verify, report"
  with a state that is safe if the agent dies after the edit.
- **Sloppy prompt craft.** One prompt carried a wrong import path that I corrected inline in the
  same prompt; one verification regex named a test that does not exist (`TestRulesTable`; the real
  guard is `TestReadmeRuleTableInSync`); one throwaway scan command of mine matched every file.
- **The strike -> purge ritual was started and left half done** (rows restored, nothing struck).
  Consistent state, but it is exactly the "one batch, one commit boundary" the tooling warns
  about, and it only happened because I started a multi-step ritual without a time reserve.
- **Throughput.** Box load sat between 23 and 87; single tool calls took minutes, a five-minute
  job became a four-hour session. I ran too much reconnaissance myself before the first dispatch
  and did not run `buildflow --dry-run --verbose` first as the skill prescribes.

## e) WHAT WE SHOULD IMPROVE

- **State the subject in the first line of a dispatch session.** When a command output is pasted,
  quote its headline back before planning ("BuildFlow exit 69: one failed step, 9 tools with
  remaining findings, 18 detect-only tools").
- **Never leave a red test in the tree.** Dispatch rule for "write a test that pins docs to
  reality": write the test, run it, and if the doc side is wrong, keep the test but mark the
  mismatch in the report within the same run, or guard it behind the fix.
- **Root cause over band-aid is a review duty, not a hope.** Read every subagent diff for helpers
  that only exist to make a test pass.
- **Sort at the source.** go-output's `formats()` should return a deterministic order
  (`RegisteredTableMarshalFormats()` is documented "unspecified order"); cmdguard now defends
  itself, but every other consumer of go-output still renders map order.
- **Keep the CI pin and the local binary on the same docs-gates release.** CI on `v0.3.1`, system on
  `v0.6.0+6`: the same repo is green on CI and red locally for the same gate.
- **Pin deliberate deviations in a machine artifact.** erraudit's 489, art-dupl's 99 and
  branching-flow's 71 warnings are "accepted" by prose; the BuildFlow baseline (`.buildflow
  -baseline.json`, `rule_accepts`) or tool config is the place SA3 has been asking for.
- **Commit binaries never again.** The daemon swept two 18 MB build outputs into git; the
  `.gitignore` entry now prevents a repeat, but a `git ls-files` binary check in the pre-commit
  path would have caught it the same day, not 29 days later.
- **Subagent prompts should be safe under interruption:** edit -> verify -> report, each step
  idempotent, and "if you die after the edit, the tree is still green".

## f) UP TO 50 THINGS TO GET DONE NEXT (brainstorm — most are ROADMAP fuel)

BuildFlow report (the pasted run):

1. Re-run `buildflow --fix --build-mode=full` once, alone, and read the steps that were skipped
   behind the `ruff-check-fix` failure (10 steps unseen).
2. Run `golangci-lint` over the packages subagents touched (`pkg/cmdguard/v5`, `examples/taskctl`,
   `lint`) before anything else lands on top.
3. Wire `scripts/check-jsonld.py` into `scripts/pre-tag-check.sh` and the website deploy workflow
   (W4 follow-up: the gate exists but nothing runs it).
4. Finish md-go-validator: `docs/QUICKSTART.md`, `docs/TUTORIAL.md` and
   `docs/planning/go-composable-business-types-usage.md` still carry illustrative ```go blocks.
5. erraudit disposition: machine-artifact the acceptance posture (SA3) and run the `erraudit fix`
   dry-run plus `--type-aware` sweep over all 8 modules (SA6).
6. go-auto-upgrade: decide whether `github.com/samber/lo` becomes a direct dependency of root and
   lint, and migrate `lint/cmd/cmdguard-lint/main.go` to `encoding/json/v2`.
7. branching-flow: triage the three findings that name real risk (`flags_validate.go:434` type
   assertion without ok, `scope.go:214` nil deref, the `flags_suggest.go` index cluster) and
   baseline the naming/struct-size noise with a reason.
8. art-dupl: baseline the accepted sibling-pattern groups (AGENTS.md already documents the
   `-t 3` set) so the step stops reporting 99 known clones.
9. library-policy: decide the go-health companion question (question 1), record the
   cobra-with-fang policy as a deliberate per-repo exception, fix the json v1 import.
10. ~~go-structure-linter leftovers: README installation section (real gap), `assets/` and~~ done — EADME carries an Installation section, .go-structure-linter.yaml excludes the assets, internal and testdata layout rules with their reasons, and AGENTS.md records D13 and D14 for the file size
    ~~`internal/` suggestions (decide), AGENTS.md size (D13, record as accepted in config).~~
11. ~~vulnix: re-run the step on the real flake outputs and triage the nixpkgs advisories (whitelist or nixpkgs bump).~~ done — 2026-12-08: the full run reports 0 and a direct devShell scan shows 21 nixpkgs toolchain derivations, a documented non-fix (see AGENTS.md)
12. module-inventory: the local `go.work` carries fourteen go-output `use` lines; decide whether
    that stays a local-only dev shape or the step should ignore an untracked workspace.
13. README freshness (`doc-files-age-check`): make one real README improvement (the exit-codes
    guide link is the obvious candidate) instead of touching the file for the timestamp.
14. Verify the `cmdguard-lint`, `lychee` and `vulnix` steps with BuildFlow itself after their fixes.

Docs battery and ledger:

15. docs-gates: pin `audit_max` as a ratchet at the current audit-all debt, bump the CI pin
    `v0.3.1` -> `v0.6.0`, then drain (question 2).
16. Drain the audit-all debt report by report with the writer tooling: each item gets an inline
    `done at` hash, a `Won't implement`, or a real living line (start with the three reports that
    hold 94 of the 152 items).
17. TODO_LIST strike -> purge batch for the done rows (SA1/SA2/SA4/SA5/SA7/SA10 restored, SA9, SA11,
    SA12, SA13, H9b, SU3, SU18, SU19, SU44, SU46, FM1, W4, EX1-EX9): `docs-strike --apply` per row,
    then `docs-gates purge . --apply` in the same command chain.
18. Write the cadence-counter semantics and the ACTIVE-table canon into AGENTS.md (SA13), and
    replace decision D2 ("struck rows stay") with the strike -> purge canon the repo has practised
    since the 2026-11-21 purge.
19. CHANGELOG `[Unreleased]`: entries for the output-flag determinism fix, the ERROR_REFERENCE v5
    head, the lint README limitations, the JSON-LD gate, the describe excerpt test, the `cli.go`
    split, the untracked binaries.
20. FEATURES.md rows for the JSON-LD gate and the docs-excerpt tripwire.
21. Add a core regression test that builds several CLIs and asserts the `--output` usage string is
    byte-identical (pins the `slices.Sort` fix in `cli_output.go`).
22. SA9 follow-up: pin the real tracing gaps in `lint/crossfile_test.go` (typed spec traced,
    pre-declared var assigned in `init` is file-local, `must(NewCLI(...))` untraced).
23. Dead-sentinel scanner fixture: a grouped var block where one var of the group is dead
    (2026-11-22 report item 7).
24. After the next root tag: confirm pkg.go.dev renders the testutil godoc (2026-11-22 report
    item 21).
25. go-output upstream: make `RegisteredTableMarshalFormats()` return a deterministic (sorted)
    order and release, so consumers stop inheriting map order.

Backlog rows still open:

26. W2: fragment-level type-check harness for docs snippets.
27. W6: markdown/MDX linter (frontmatter, heading order, fence languages).
28. L6: golangci-lint module-plugin distribution layer (not a thin wiring task).
29. ~~SA8: owner decision on the release vehicle for the 5 removed sentinels.~~ done — "2026-12-09: v5.2.0 minor; no code path returned the five sentinels and no sibling repo names them; TODO row SA8 purged"
30. SU9: pingen-spike docs-gates red and the staged v5.1.0 bump (cross-repo).
31. ~~SU11: CV render-goldens determinism (cross-repo).~~ done — "2026-12-10: CV render goldens stable across five runs of internal/render and internal/cli/platforms, three of them with -shuffle=on (13 pass, 2 Chrome PDF goldens skipped: no browser); the golden tests iterate slices, not maps"
32. SU12: nsfw-classifier `oops.Join` single-cause fix (cross-repo).
33. ~~SU13: crm `createDeal` test helper (cross-repo).~~ done — "2026-12-10: crm commit 282329a6 restores func createDeal (internal/carddavin/projection_test.go:149); TestContactNotesProjectionAndSearchIndex and TestContactNotesKeyedBare pass and internal/carddavin is ok"
34. ~~SU20: GitHub-Actions secret-quoting lesson into crush-config `references/lessons.md`~~ done — "2026-12-10: crush-config commit 3711b1e (2026-11-21) carries the secret-quoting lesson in references/lessons.md:2145-2147, on origin/master"
    ~~(cross-repo).~~
35. ~~SU40: templ-components 55 pre-commit-blocking findings (cross-repo).~~ done — "2026-12-10: templ-components baselined the 55 findings in .buildflow-baseline.json (54 file-size-check, 1 binary-check) plus the docs-gates rule accept; buildflow --build-mode pre-commit exits 0 in 1m07s, so commits need no --no-verify (branch integrate/open-work)"

Watch items:

36. Watch the first master CI run after the daemon pushes: `dogfood` must go green on the ROADMAP
    line alone (docs-gates `v0.3.1` semantics on CI).
37. Re-check `website/public/llms.txt` on the next website build (carries counts; 2026-11-22 item
    20).
38. Sweep AGENTS.md for other "the CI does X" claims and verify each against the workflow source
    (2026-11-22 item 19).
39. At the next tag: bump sub-module pins to the root version carrying `FindDeadSentinels` before
    tagging any sub-module.
40. Decide whether `submodule-smoke.yml` test legs are redundant with the fleet-coverage job.

Deliberately parked (not rows): items 12, 25, 37-40 are fuel; the rest are bounded and should
become TODO_LIST rows or be executed directly.

## g) Questions I cannot figure out myself

1. **Warnings policy for the detect-only tools.** erraudit (489), art-dupl (99), branching-flow
   (71), library-policy (26) cannot reach zero without either large refactors or a baseline. May I
   record them as accepted noise in the BuildFlow baseline (rule-level accepts with a written
   reason), and for `library-policy`'s "samber/do requires go-health": is cmdguard's own `doctor`
   command the accepted health surface, or should core adopt `go-health` as a direct dependency?
2. **docs-gates pin.** Should CI move to `v0.6.0` now with `audit_max` pinned at the residual debt
   (fleet ratchet doctrine: pin, then drain), or stay on `v0.3.1` until the 152-item drain is done?
   The first makes CI honest with the local battery; the second keeps CI green while local is red.
3. **Cross-repo authority.** May this session edit the repos behind SU9/SU11/SU12/SU13/SU20/SU40
   and go-output (the `formats()` sort), or do those stay with their own sessions? And for SA8:
   is the release vehicle for the 5 removed sentinels `v5.2.0` or `v6`?
