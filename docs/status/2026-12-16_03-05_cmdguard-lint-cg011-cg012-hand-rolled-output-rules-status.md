# cmdguard-lint CG011/CG012: hand-rolled output rules shipped, corpus-clean, verified in a HEAD worktree

**Session:** 2026-12-15, single session implementing [issue #40](https://github.com/LarsArtmann/cmdguard/issues/40) (flag hand-rolled command output that bypasses the output battery). Report written 2026-12-16 03:05.

## Scope of this report

**VERIFIED** (commands + artifacts, in a git worktree at `e322fc3` = the issue's base commit, with this session's `lint/`, `examples/`, `docs/migration_v4_v5/roundtrip/_fixture/` changes copied in):

- `go test ./... -count=1 -timeout 120s -race` in `lint/` — package, CLI, provider all `ok`.
- `golangci-lint run ./...` in `lint/` — **0 issues** (after fixing 5 findings my first cut introduced).
- `gofmt -l` — clean.
- Corpora sweeps via the built CLI (`lint --dir <dir> --output json`): `crm` = 20 findings (CG011 ×1, CG012 ×14, CG010 ×5 pre-existing), `cmdguard` = 0, `erraudit` = 6 (all pre-existing CG010), `go-structure-linter` = 0, `branching-flow` = 0.
- Determinism: three crm runs byte-identical; post-refactor run byte-identical to pre-refactor.
- `go build ./examples/...` + `go test ./examples/...` — all green incl. describe golden contracts.
- `docs-gates run .` — 10/10 PASS (main tree).
- SKILL.md fan-out guard (`check-skill-fanout.sh`) — OK, 59 symlinks clean, content readable through the fan-out.

**NOT VERIFIED, and why:**

- `nix run .#check-all` / any root-module build on the **main tree** — the parallel core-restructure session has the v5 facade mid-flight (`compat_generated.go` errors); only my changed files were provably identical between main tree and worktree (`cmp` per file).
- **timesheets corpus** — README's canonical positive corpus; never re-run this session (no CG011/CG012 evidence either way on it).
- **website/ docs** — never checked whether a cmdguard-lint rule list lives there (`check-guide-sync.sh` not run).
- GitHub issue #40 itself — checkboxes unticked, no verification comment posted.
- crm adoption — the linter now flags crm's 14 sites; nobody has fixed crm yet.
- Lint module release — CHANGELOG `[Unreleased]` filled; no version bump, tag, or BuildFlow provider bump.

Pinned commit at report time: `e7d6499` (auto-commit daemon moved HEAD past `e322fc3` during the session; the daemon owns several commits in this window, including the restructure session's).

## Context: the parallel restructure

Another session is actively converting `pkg/cmdguard/v5` → a `core/` module (`github.com/larsartmann/cmdguard/core`): 187 staged entries, `core/go.mod`, `compat_generated.go` facade, `WithOutputFormat` → `WithOutputFormatName` rename in flight. This session deliberately did NOT touch any of it; all verification ran in a HEAD worktree; every file this session changed is outside the restructure's blast radius except `AGENTS.md` (prose) and the examples (build-verified at HEAD API only). `examples/taskctl/main.go` and `run_test.go` (`cli.AuditLog()` → `v5.AuditLog(cli)`) are the other session's edits, not this session's.

## a) FULLY DONE

1. **CG011 `output battery not adopted`** (`lint/rule_ux_baseline.go`, rule def in `lint/rules.go`) — fires at a `NewCLI`/`NewApp` call without `WithOutputFormat`/`WithOutputFormatName` when a command handler _reaches_ a hand-rolled write. Skips `opts...`.
2. **CG012 `hand-rolled command output`** (`lint/rule_hand_rolled_output.go`) — fires at each write-signal site (`fmt.Print*`/`Fprint*`, `json.MarshalWrite`/`json.NewEncoder` for `encoding/json` + `encoding/json/v2`, yaml/xml/gob NewEncoder, `tabwriter.NewWriter`, raw `w.Write`, `io.Copy`) reachable from a `NewCommand`/`NewParentCommand` handler func literal through same-package bare-ident calls. `os.Stderr`/`io.Discard` targets exempt; a function rendering through the battery contributes none of its sites.
3. **Handler-reachability machinery** (`lint/crossfile.go`, `lint/walk.go`, helpers in `lint/ast_helpers.go`) — per-directory-group call graph over package-level functions, built once in `analyze`, cached with the rest; findings sorted for determinism.
4. **Fixtures** (`lint/rules_test.go`) — positives: crm two-hop (doctorRun → writeDoctorReport), relay (`out.Write`), cross-file same-package, `NewParentCommand`, `WithOutputFormat`-accepts (CG012 still fires). Negatives: stderr write, request-body `json.Marshal`, `io.Copy(io.Discard)`, taskctl battery-rendering handler, named handlers (the erraudit/cmdguard-lint shape), spread options, prints-nothing CLI, test files, methods/struct-field writers.
5. **Suppression stacking bug fixed** (`lint/suppress.go` + `TestSuppressionDirectivesStackOnOneLine`) — the per-line directive map was last-write-wins, so a trailing directive erased the directive above it; the map now holds rule-ID sets. Found because the migration fixture needed CG008 + CG011 on one line.
6. **Corpus-clean examples** — `examples/config-explain` and `examples/docs-generator` handlers converted to `OutputTable` (render conversion only; no `WithOutputFormat` API-name risk); `examples/taskctl` `db status`/`config show`/`config edit` converted; `docs/migration_v4_v5/roundtrip/_fixture` suppressed in its existing inline style (CG011 + CG012 alongside its CG002/CG008/CG010).
7. **Docs** — `lint/README.md` regenerated table (drift guard green) + Known limitations extended with the CG011/CG012 untraced classes; `lint/CHANGELOG.md` `[Unreleased]` Added ×3 + Fixed ×1; `AGENTS.md` lint bullet now the 11-rule inventory (CG009 reservation noted, verified against TODO_LIST.md:81); `.agents/skills/cmdguard/SKILL.md` updated in all three rule mentions, fan-out guard verified.
8. **Design reconciliation** — the issue's CG011 text ("some non-test file of the package carries a write signal") contradicted its own FP budget (erraudit hand-writes to `os.Stdout` in the NewCLI package). Resolved per the acceptance criteria: CG011's evidence must be handler-reachable. Documented in the rule comment and CHANGELOG.
9. **CRM verification numbers** — CG011 at `internal/crmcli/cli.go:142` (the NewCLI call), CG012 at all 14 write sites (4 `MarshalWrite` + 4 paired `Fprintln`, 3 `out.Write` + 3 paired `Fprintln`), CG010 ×5 unchanged, and nothing at the must-not-fire fixtures (`cmd/crm/main.go` stderr, `client.go` request-body `json.Marshal`, `status.go` `io.Copy(io.Discard)`).

## b) PARTIALLY DONE

1. **`NewApp` detection is implemented but unpinned** — CG011 detects `NewApp`, yet no positive fixture covers it (the only `NewApp` consumers live in `pkg/testutil/testdata/`, which the walker deliberately skips). If someone renames or breaks the `NewApp` path, no test fails.
2. **Feature inventory** — `FEATURES.md` was not updated with the two new rules (the repo's own convention: feature availability lives there).
3. **Website sync** — the website may carry a cmdguard-lint rule list (`check-guide-sync.sh` gates API symbols and doc samples; never run). README/SKILL/AGENTS are done; the website surface is unchecked.
4. **Issue #40 bookkeeping** — checkboxes unticked; no comment posting the verification evidence; the issue's "twelve write sites" estimate is actually 14 under the shipped "site: each write" design (every listed site plus its paired trailing `Fprintln`) — that reconciliation exists only in this report.
5. **Release state** — CHANGELOG ready, but no `lint/v0.5.0` tag, no BuildFlow provider bump, no fleet rollout plan. Until the bump ships, consumers only see CG011/CG012 if they run the CLI from source.

## c) NOT STARTED

1. **Timesheets corpus re-sweep** — the README's "Validated against the audited timesheets tree (18 findings …) and negative corpora: 0 findings" claim is now unproven for the two new rules.
2. **CRM adoption** — the motivating consumer still prints 14 hand-rolled sites; nobody has wired `WithOutputFormat`/`OutputResult` into crm.
3. **TODO_LIST HARVEST** — this report's section (f) is not yet routed into `TODO_LIST.md`/`ROADMAP.md` (docs-health HARVEST, per the skill's loop-closing rule).
4. **cmdguard-lint CLI self-adoption** — its own `lint`/`rules` output is hand-rolled to `os.Stdout`; it is CG011/CG012-silent only because its handlers are named functions.
5. **erraudit verdict** — same silence-by-limitation; no deliberate adoption-or-suppress decision recorded.
6. **Fleet rollout** — every consumer repo lights up when the BuildFlow bump lands; no baseline/ratchet prep exists.
7. **Post-restructure re-verification** — once `core/` lands: rebuild examples on master, re-run the corpus sweep, reconcile the `WithOutputFormat`→`WithOutputFormatName` rename against the fixture in `rules_test.go`.

## d) TOTALLY FUCKED UP

Nothing shipped is broken — every gate listed in the scope is green at `e7d6499`. Two process fuck-ups to own, plus one external:

1. **Incomplete constructor-site inventory.** The pre-implementation grep covered `examples/ tests/ benchmarks/ pkg/` but missed `docs/` (the migration fixture) and misjudged taskctl (7 `NewCommand` hits dismissed as "v5.Add only"). The corpus sweep then surfaced 13 unexpected cmdguard findings mid-verification, forcing three example conversions and a fixture suppression under time pressure. A tree-wide grep for `NewCommand|NewParentCommand|NewApp|NewCLI` (no dir filter) would have cost 10 seconds.
2. **Design-vs-acceptance conflict noticed late-ish.** The issue's CG011 design sentence and its 0-FP corpus budget could not both hold (erraudit). The conflict was caught during research — good — but only after writing the naive version in my head and starting from the design text. Reading the acceptance criteria FIRST and deriving the rule from them would have saved the erraudit deep-dive to a single grep.
3. **External (not this session's): the main tree does not build.** The core restructure left the v5 facade uncompilable (`compat_generated.go` type errors, `auditlog.go` undefined symbols). Every root-module command (`go build ./...`, `check-all`, golangci on root packages, examples on main tree) is dead until that session converges. This session worked around it with a HEAD worktree; the restructure session owns the fix.

## e) WHAT WE SHOULD IMPROVE

1. **Inventory before rules**: grep the whole would-be scan target (no directory filter, including `docs/`) for every constructor symbol before writing a rule whose FP budget names that tree.
2. **Acceptance criteria before design text**: when an issue's design section and its verify section disagree, derive from the verify section and note the deviation in the rule comment (done here, but should be the reflex, not the rescue).
3. **Lint new code immediately**: the 5 golangci findings (cyclop/gocyclo/godoclint/staticcheck/wsl) were found only after the final sync; a per-file `golangci-lint run` on the new files during implementation would have caught them at write time.
4. **Fixture-first for every detected symbol**: CG011 detects `NewApp` — a rule's every branch should have a positive fixture before it ships (the NewApp branch currently ships unpinned).
5. **Estimate reconciliation**: when a shipped rule's count differs from the issue's estimate (14 vs "twelve"), annotate the issue in the same session, not just a private report.
6. **Handler-reachability performance is unmeasured** — the closure is O(handlers × funcs) per group; no benchmark, no large-tree timing beyond crm (fast).
7. **Document suppression stacking** — the behavior fix landed, but the README "Suppressions" section still shows only the single-directive pattern.

## f) Up to 50 things we should get done next

Brainstorm per the skill's rule — the top ~10 are actionable, the tail is ROADMAP fuel for docs-health HARVEST rigor.

**This repo, immediate:**

1. Update `FEATURES.md` with CG011/CG012 (DONE status, one line each).
2. Run the timesheets corpus sweep; record CG011/CG012 evidence in `lint/README.md`'s validation paragraph (or fix whatever it finds).
3. ~~Add a `NewApp` positive fixture for CG011 (and a `WithOutputFormatName`-spelling fixture).~~ done at `f3b6585` — lint/rules_test.go pins the NewApp constructor site and the WithOutputFormatName spelling with four fixtures (mutation-proven 2026-12-20)
4. Comment on issue #40 with the verification matrix and tick the checkboxes; reconcile 14-vs-12 in the comment.
5. Extend `lint/README.md` "Suppressions" with the stacking pattern (two directives, one line each, same finding line).
6. Check `website/` for a cmdguard-lint rule list; update + run `scripts/check-guide-sync.sh`.
7. Route this report's section (f) into `TODO_LIST.md` (docs-health HARVEST) — the skill's loop-closing rule.
8. Release `lint/v0.5.0` (go-release skill: pre-tag-check, tag, proxy verify) once the corpus items above are closed.
9. Bump the BuildFlow provider pin to the new lint tag and plan the fleet rollout (baseline ratchets per consumer).
10. After the core restructure lands: rebuild examples on master, re-run the corpus sweep, reconcile the fixture against the option rename, re-run `nix run .#check-all`.

**cmdguard-lint, rule evolution:**

11. Trace Builder-API (`v5.Add`/`AddParent`) handlers — requires a battery exemption audit of taskctl first (its handlers already render, but the FP budget must be re-proven).
12. Trace named handlers behind an opt-in flag (`--strict-handlers`), accepting that erraudit and cmdguard-lint's own CLI then light up.
13. Allow comma-separated rule IDs in one suppression directive (`//cmdguard-lint:ignore CG011,CG012 reason`).
14. Benchmark `analyze` + `Detect` on a large tree (crm-scale and worse); add to `benchmarks/` if a regression threshold matters.
15. Add a CLI-level test asserting CG011/CG012 findings render through `lint --output json`/`sarif` (CLI tests currently only cover CG002).
16. Improve the CG012 message to name the concrete battery call per data shape (JSON line → `OutputResult`, table → `OutputTable`).
17. Consider `fmt.Sprint*`+print composite shapes (`s := fmt.Sprintf(...); fmt.Print(s)`) — currently the Sprintf is invisible and only the Print fires; decide if that is acceptable (documented) or worth tracing.
18. ~~Decide whether `xml.Marshal`/`yaml.Marshal` (writer-less marshals) belong in the signal set or stay out as request-body-class noise.~~ done — "NOT-DO: writer-less xml.Marshal and yaml.Marshal stay out of the signal set as request-body-class noise; lint/rule_hand_rolled_output.go flags encoders and Write relays only"
19. Document `os.Stdout.Write` in LSP/transport contexts (erraudit `lsp.go:130`) as a known shape the rule would flag if reached — and whether a transport exemption is wanted.
20. CG009 (CT1, example-config truth rule) — the TODO_LIST idea; scope it in the lint backlog.

**Consumers (the actual point of the rules):**

21. crm: adopt the output battery — `WithOutputFormat` + convert the 14 flagged sites; decide how the one-JSON-line machine receipt contract maps onto `OutputResult`/`RenderUnknown`.
22. crm: keep `crm describe` honest after adoption (the `-o` flag must appear in the contract).
23. cmdguard-lint CLI: dogfood the battery for `rules`/`lint` output (text/json via go-output; SARIF stays a special case or gets a go-output format).
24. erraudit: record the deliberate verdict (adopt battery, or `//cmdguard-lint:ignore CG011` with a reason) before the fleet bump makes the silence-by-limitation fragile.
25. taskctl: now the flagship example for both the flag scoping model AND the output battery — check its README advertises that.

**Docs/meta:**

26. Update `docs/ERROR_REFERENCE.md`? No — rules are not sentinels; instead ensure the lint rule list has exactly ONE home (README table) and everything else points at it (adoption-surface convention).
27. Consider a rule-count pinning test for SKILL.md (analogous to `TestSkillSentinelCountMatchesReference`) so "CG001-CG010"-style rot fails a test instead of waiting for a manual catch.
28. Update `lint/README.md` "Adding a rule" checklist: name the current corpora list (timesheets positive + the five negatives + crm) and require the tree-wide constructor inventory grep.
29. Add the crm shapes as a committed fixture directory in `lint/` (testdata) so the issue's motivating shapes are pinned forever, independent of the external crm tree.
30. AGENTS.md lint bullet is ~1 page; trim prose per D13 (keep the gotchas).
31. Record the "FP budget vs design text" lesson in `references/lessons.md` (crush-config repo, cross-project lesson).
32. CHANGELOG entry for the repo root? The lint module owns its changelog; verify the root CHANGELOG policy holds (no entry needed).
33. Re-verify `dead_sentinels_test.go`-style tripwires cover the new helpers (no sentinels added — confirm the test still passes, it does).
34. Run `go mod tidy` in `lint/` (workspace-aware) to confirm go.sum stability before the release.
35. Check whether `provider/provider_test.go` should assert the new rules flow through the toolsdk spec (options surface unchanged, but a smoke assertion is cheap).

**Fleet/housekeeping:**

36. Wait for / coordinate with the core-restructure session; after it lands, re-point this session's fixture spelling if needed.
37. ~~`nix run .#check-all` on master once the tree builds again.~~ done at `92f9229` — GOWORK=off nix run .#check-all passed every gate on 2026-12-31 (build, race tests, lint, vet, samber-linter ratchet, format, tidy, verify, guide sync, dependency tables) once the samber-linter step moved to core (d1f1dc9) and the AGENTS.md dependency tables were synced
38. `scripts/pre-tag-check.sh` before any lint tag.
39. Confirm the daemon's commits during this window didn't mangle the generated README table (dprint re-padding gotcha) — `rules_table_test.go` green at HEAD.
40. Sweep for stray `result` symlinks before the next vulnix run.
41. The stale-arrow repair in `docs/status/2026-12-10_05-50_*.md` — check whether its sibling arrows (items 13-19 in that report) point at living rows too.
42. docs-gates `audit_max` ratchet: the repaired report's items — verify the annotation gates stayed green after my one-line edit (they did in the battery run).
43. Consider a lint-module coverage number in the CI badge story (currently core-only + fleet-total badges).
44. Keep `ClearCache()` semantics documented for the new cached reachability index (already in CHANGELOG; verify the README paragraph mentions it).
45. Decide whether CG011 should also fire when the NewCLI lives in a different package than the handlers (currently a documented limitation; cross-package wiring is common in cmd/app + internal/app layouts).
46. Explore a two-package reachability mode (same-module import graph via go/packages) as a future precision upgrade — big lift, ROADMAP.
47. Add the `WithOutputFormatName` rename to the cross-session coordination notes so the rules survive it by construction (they accept both spellings — confirm post-landing).
48. Review the five negative-corpus repos (erraudit, go-structure-linter, branching-flow, timesheets, crm) for OTHER unlinted shapes while the corpus rig is hot.
49. Plan the issue #40 close-out: comment + close once crm adopts (or park with the rules shipped and adoption tracked as SU rows).
50. Write the "adopting the output battery from hand-rolled output" migration snippet for the website guide (the road README promises).

## g) Questions I cannot figure out myself

1. **CRM adoption intent**: now that the linter flags all 14 crm sites — should crm actually adopt the output battery (converting the one-JSON-line receipt contract onto `OutputResult`/`RenderUnknown`), or is the machine-receipt contract deliberately outside the battery and crm should suppress CG011/CG012 with a written reason? The linter work assumed the former; the crm AGENTS/docs language ("the one JSON line every command prints") sounds deliberate.
2. **Handler-tracing strictness**: should a future CG012 iterate toward tracing named handlers and `v5.Add` builders (opt-in flag vs default-on)? Default-on lights up erraudit, cmdguard-lint's own CLI, and probably most of the fleet — is that a migration wave you want the linter to trigger, or does the named-handler blindness stay the documented trade?
3. **Release sequencing**: ship `lint/v0.5.0` + the BuildFlow fleet bump now, or hold until the core restructure lands? Shipping first means the fleet sees CG011/CG012 against the pre-restructure API (both option spellings accepted, so it survives the rename); holding couples two in-flight changes.

---

_Point-in-time snapshot at `e7d6499`; the auto-commit daemon owns commits in this window. Section (f) is HARVEST input for docs-health._
