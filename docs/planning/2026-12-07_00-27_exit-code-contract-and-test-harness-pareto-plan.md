# Pareto Plan — Exit-Code Contract and Test Harness

**Created:** 2026-12-07 00:27 CET · Crush (`hf:deepseek-ai/DeepSeek-V4.1-Flash-1017`) session.
**Question answered:** "How could we build a testing framework that makes it easy to test that we use proper exit codes — especially in edge cases?"
**Backlog basis:** `TODO_LIST.md` (all sections, read 2026-12-07), `ROADMAP.md`, `FEATURES.md`, `docs/planning/2026-11-20_20-37_*.md`, `docs/planning/2026-11-02_00-38_*.md`, plus source verification listed in §0.

> This plan is a **snapshot**. `TODO_LIST.md` stays the living source; the harvest rows in §8 are
> deliberately NOT applied in this commit (the repo's living-doc ritual requires a
> `docs-freshness --pre-flight` + `docs-gates run .` pair BEFORE the edit — see §8).

---

## 0. Step-0 verification (what I read, and what it corrected)

Every claim below was checked in this session; none is inherited from prose.

**How exit codes work today**

| Fact                                                                                                     | Evidence                                                                                          |
| -------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------- |
| `ExecuteAndExit` is six lines ending in a hard `os.Exit` — no seam                                       | `pkg/cmdguard/v5/cli.go:854-859`                                                                  |
| The test suite already documents the gap: `// Can't test os.Exit directly, but test the ExitCoder logic` | `pkg/cmdguard/v5/cli_superb_test.go:106`                                                          |
| A duplicate ad-hoc subprocess harness exists, hand-rolled                                                | `pkg/cmdguard/v5/cli_exec_test.go:138-156`                                                        |
| Re-exec self-test pattern already proven in the repo                                                     | `pkg/testutil/failure_paths_test.go:21-70`                                                        |
| The whole mapping is one function with two answers (`ExitCoder` non-zero, else `1`)                      | `pkg/cmdguard/v5/cli_errors_json.go:39-53`                                                        |
| Three readers of that mapping, one `os.Exit` site                                                        | `cli_errors_json.go:73,88` + `cli.go:857`                                                         |
| `ExitError.Code` is a public, unchecked field; only `NewExitError` validates 0-255                       | `pkg/cmdguard/v5/errors.go:211-240`                                                               |
| Signal handling is `signal.NotifyContext(ctx, SIGINT, SIGTERM)` — **which** signal arrived is discarded  | `pkg/cmdguard/v5/cli.go:664`                                                                      |
| `ProcessState.ExitCode()` returns **-1** on signal death                                                 | `go doc os.ProcessState.ExitCode`                                                                 |
| **Proven on this host:** `bash -c 'exit 256'` → `0`; `exit 300` → `44`; `exit -1` → `255`                | live shell run, 2026-12-07                                                                        |
| No exit-code contract document exists                                                                    | `ls docs/` → no `EXIT_CODES*`                                                                     |
| No exit-code row exists in the backlog                                                                   | `rg -i "exit.?code\|ExitCoder" TODO_LIST.md ROADMAP.md FEATURES.md` → only 3 FEATURES status rows |

**Errata (corrections the next session must not have to rediscover)**

1. **`CG009` is already spoken for twice.** `TODO_LIST.md:75` (CT1) uses CG009 as the example-config-truth rule idea, and `docs/planning/2026-11-20_*.md` T22 proposes CG009 for since-annotations. The `os.Exit` rule in this plan is therefore **CG010**.
2. **`CHANGELOG.md` is frozen** (owner verdict 2026-11-14: no new entries; change records live in git history). Any earlier plan-era step that said "fold the CHANGELOG Unreleased block" does not apply — release notes are built from commit messages.
3. **`pkg/testutil` must not import `pkg/cmdguard/v5`.** v5's test package is internal (`package v5`), so a testutil→v5 import closes a cycle. This is why `AssertDescribeContract` takes the structural `DescribeDescriber` interface (`describe_golden.go:39-42`). Every harness API below therefore takes its mapper/runner as parameters.
4. **`DescribeContractFromBinary` cannot be reused for exit codes** — it calls `Output()`, which turns any non-zero exit into an error. Process capture must use `Run()` + `*exec.ExitError`.
5. **`.docs-gates.json` is retired** (2026-11-15); `docs-gates run .` uses fleet defaults. Tables here carry no per-row status column to stay out of the audit counters, matching the 2026-11-20 plan's shape.

**The product defect this plan is built around**

`extractExitCode` passes a foreign `ExitCoder`'s code through verbatim, and `os.Exit` masks it to
8 bits. A third-party `ExitCoder` returning `256` therefore makes a **failed CLI exit 0** — CI
reports success. The only range check lives in `NewExitError`, which a foreign type never calls.
Nothing in the 597-test-function suite covers this.

---

## 1. The Pareto breakdown

### The 1% → 51% of the result

**The seam, plus the clamp.** Two focused edits, ~40 lines total (`M1`, `M2`).

- `ExecuteToExit(ctx, exit func(int))` / `ExecuteWithArgsToExit(ctx, args, exit)` split the
  untestable six lines into a pure fold and one wiring; `ExecuteAndExit` becomes a one-line
  delegate. This is what makes an exit-code matrix cheap: N in-process rows at microseconds,
  instead of N `-test.run` re-execs under `-race` (~50-200 ms each, already duplicated twice).
  Without it, the framework is never written — the existing comment at `cli_superb_test.go:106`
  is the proof that engineers route around an untestable path.
- Clamping foreign codes in the fold closes the **proven** "failed CLI exits 0" hole.

Why 51%: every remaining task either becomes cheap (matrix, properties) or impossible-to-get-wrong
(policy, docs) once these two land. Nothing else in the plan changes a customer-visible failure.

### The 4% → 64% of the result

**The three things that actually constitute "the framework":** the precedence lattice (`M3`), the
sentinel property sweep (`M4`), the reusable `testutil` harness (`M5`), and the harness's own
failure test (`M6`).

- `M3` pins the ladder `nil → ExitCoder(non-zero) → cancellation → class → 1`, and every adjacent
  pair, including join order (`errors.Join(exitErr, cleanupErr)` resolves first-match depth-first —
  `WithCleanup` is safe, a consumer's own join may not be).
- `M4` is the highest value-per-minute test in the plan: one loop over `sentinelFacts()` asserting
  `ExitCode != 0 && <= 255` for all 57 sentinels, plus envelope `code == ExitCode(err)`. It kills
  the whole "failure reported as success" class permanently.
- `M5`/`M6` are the deliverable the question asked for: one line per case for consumers, with a
  golden matrix (`-update-golden`) so a taxonomy change is a reviewed data diff, and a self-test
  proving the harness can fail (a harness that cannot fail is decoration).

### The 20% → 80% of the result

**Publishing it and making the three surfaces agree:** one process-level test that only a process
can prove (`M7`), killing the duplicate/untested paths (`M9`), the contract document that makes
"proper" checkable at all (`M10`), the envelope↔process relation test (`M12`), the memory/docs
update so the next session does not re-derive it (`M21`), and the gate run that proves green
(`M23`).

The honest gap this closes: cmdguard has **no edge-case numbers at all** today. All 57 sentinels
collapse to `1`; scripts cannot branch, and an agent must parse text. "Proper" is currently
undefined because there is no written contract to violate.

### The remaining 20% → 100%

The policy layer and its consequences: `ExitCodePolicy` as consumer-owned data with a
behavior-preserving default (`M13`), totality/partition over the `error_code` vocabulary (`M14`),
signal identity so `130`/`143`/`124` are even _producible_ (`M15`, `M16`, `M17`), the binary-sweep
consumer gate (`M8`), the generated `Exit` column in `ERROR_REFERENCE.md` (`M11`), the `CG010`
`os.Exit`-literal lint rule (`M18`, `M19`), the taskctl dogfood (`M20`), repeated-Execute
stability (`M22`), and release/website (`M24`-`M27`).

---

## 2. Macro plan — 27 tasks, 30-100 min each, ALL work included

Sort key: importance → customer value → effort. T1-T4 are the 1%/4% cut and are strictly ordered.

| #   | Task                                                                                                 | Delivers                          | Min | Why it matters                                                                     | Depends on |
| --- | ---------------------------------------------------------------------------------------------------- | --------------------------------- | --- | ---------------------------------------------------------------------------------- | ---------- |
| M1  | `ExecuteToExit` / `ExecuteWithArgsToExit` seam; `ExecuteAndExit` delegates                           | Exit is a fold + one wiring       | 30  | Unlocks cheap in-process exit assertions; retires the "can't test os.Exit" comment | —          |
| M2  | Clamp foreign `ExitCoder` codes to 1..255 in the fold (+ doc)                                        | No failed CLI can exit 0          | 30  | Closes a proven CI-false-success hole (`exit 256` → 0)                             | —          |
| M3  | Precedence-lattice table test (nil/plain/wrapped/zero/join/nested)                                   | The ladder is pinned, not assumed | 60  | Edge cases live in precedence, not in single values                                | M1, M2     |
| M4  | Property sweep: 57 sentinels ≠ 0, ≤ 255; envelope code == `ExitCode`                                 | Failure-as-success class is dead  | 60  | Highest value per minute in the plan                                               | M2         |
| M5  | `pkg/testutil/exitcode.go`: `AssertExitMatrix` + golden + `-update-golden`                           | The consumer-facing framework     | 90  | "Easy" is one line per case; vanilla for the whole matrix                          | M1         |
| M6  | Harness self-test (re-exec) proving a wrong code fails the matrix                                    | The harness can fail              | 60  | Anti-tautology: literal tables rot into green-forever                              | M5         |
| M7  | Process-level matrix with a built fixture binary (Run, not Output)                                   | The only proof `os.Exit` is wired | 90  | Process boundary is the one thing in-process cannot show                           | M1         |
| M8  | `AssertFailureModesExitNonZero` + taskctl/integration consumer sweep                                 | "Prints error, exits 0" is caught | 45  | The consumer-side hole CG001 only partly covers                                    | M5, M7     |
| M9  | Migrate `cli_exec_test.go:138` helper + the `cli_superb_test.go` comment onto the seam               | Two ad-hoc paths deleted          | 45  | Deleting untested paths is a quality gain, not churn                               | M1, M3     |
| M10 | `docs/EXIT_CODES.md`: ladder, default policy, opt-in classes, signal numbers                         | "Proper" becomes checkable        | 60  | You cannot test a contract that is not written                                     | M3         |
| M11 | Generated `Exit` column in `ERROR_REFERENCE.md` + drift guard                                        | One fact, one home                | 75  | Sentinel facts already have one table; exit joins it                               | M4, M13    |
| M12 | Envelope `code` uses the same fold; process↔envelope relation test                                   | Three surfaces agree              | 45  | Two literals can both be wrong; an equality cannot                                 | M7, M13    |
| M13 | `ExitCodePolicy` value object + `WithExitCodePolicy`; default == today                               | Taxonomy is consumer-owned        | 75  | Baking conventions into the lib would silently break `$?` scripts                  | M2         |
| M14 | Totality/partition test over the live `error_code` set                                               | Every code has exactly one class  | 60  | Coverage without disjointness still allows ambiguity                               | M13        |
| M15 | Signal identity: `signal.Notify` + remembered signal (drop `NotifyContext`)                          | `130` vs `143` becomes producible | 75  | Today the signal identity is thrown away at `cli.go:664`                           | M1         |
| M16 | Policy numbers: SIGINT→130, SIGTERM→143, deadline→124, example class map                             | Edge-case numbers exist           | 60  | The actual gap behind "proper exit codes"                                          | M13, M15   |
| M17 | Process signal test: code 130/143 **and** not-signaled, shutdown ran                                 | Graceful shutdown proven          | 75  | Shell's `128+n` fakes a correct 130 if we die by signal                            | M15, M16   |
| M18 | Lint rule CG010: `os.Exit(<literal>)` in a cmdguard consumer                                         | The fold cannot be bypassed       | 100 | One line in `main` defeats every other task here                                   | M5         |
| M19 | Lint surface: rules table regen, baseline, README/SKILL rows                                         | Rule is discoverable + ratcheted  | 30  | House rule: README rule table is generated, drift-guarded                          | M18        |
| M20 | taskctl dogfood: matrix test + documented exit codes                                                 | The flagship demonstrates it      | 75  | Consumers copy taskctl, not the changelog                                          | M5, M6     |
| M21 | Memory/docs: AGENTS gotchas, SKILL exit section, FEATURES rows                                       | Next session inherits the truth   | 45  | Three verified traps (masking, signal identity, join order)                        | M3, M10    |
| M22 | Repeated-Execute exit-code stability test                                                            | Reuse invariant extended to codes | 30  | Flags/config reset is pinned; codes are not                                        | M3         |
| M23 | Gates: `go test ./... -race`, `golangci-lint`, 7 sub-modules                                         | Green, not claimed                | 45  | Quality bar before anything ships                                                  | M1-M22     |
| M24 | Docs ritual + pre-tag: `docs-freshness --pre-flight`, `docs-gates run .`, `scripts/pre-tag-check.sh` | Metered, not assumed              | 45  | Living-doc and release gates, in the repo's order                                  | M21        |
| M25 | Release v5.2.0: publish-shape check, tag, proxy, pkg.go.dev                                          | Consumers can adopt               | 90  | New option + new rule ship as one minor                                            | M23, M24   |
| M26 | Website: `guides/exit-codes.mdx` + sidebar + link checks                                             | Customer-facing surface           | 75  | Site is the sales surface (D15 tiering: README→site)                               | M10        |
| M27 | ROADMAP: `describe` exposes the policy; multi-class taxonomy beyond default                          | Next-major candidates             | 15  | Keeps the idea out of the code until decided                                       | M10        |

**Total: 1585 min ≈ 26.4 h.** No task exceeds 100 min; no task is below 15 min.

---

## 3. Fine plan — 113 tasks, ≤ 12 min each, ALL work included

Grouped by parent macro; each row is a single sitting-sized action.

### M1 — seam (30 min)

| ID   | Task                                                                                                                                          | Min |
| ---- | --------------------------------------------------------------------------------------------------------------------------------------------- | --- |
| F1.1 | Re-read `cli.go:820-860` and write down the three reuse invariants the seam must not disturb (`execCtx`, `flowCtx`, per-run flag reset)       | 10  |
| F1.2 | Add `ExecuteWithArgsToExit(ctx, args, exit func(int)) error` and `ExecuteToExit(ctx, exit func(int)) error`; make `ExecuteAndExit` a delegate | 12  |
| F1.3 | In-process test: success → exit hook never called; `ExitError(42)` → hook receives 42 and the error is still returned                         | 8   |

### M2 — clamp (30 min)

| ID   | Task                                                                                                      | Min |
| ---- | --------------------------------------------------------------------------------------------------------- | --- |
| F2.1 | Write the failing test first: foreign `ExitCoder` returning 256 / 300 / -1 must map to 1                  | 10  |
| F2.2 | Clamp in `extractExitCode`; extend `ExitCode`'s godoc with the masking rationale (`exit 256` → 0, proven) | 10  |
| F2.3 | Draft the AGENTS.md gotcha text (used by F21.1) recording the proof commands                              | 10  |

### M3 — precedence lattice (60 min)

| ID   | Task                                                                                                                   | Min |
| ---- | ---------------------------------------------------------------------------------------------------------------------- | --- |
| F3.1 | Skeleton `errors_exit_codes_test.go` (internal `package v5`) with nil / plain / `ExitError` rows                       | 12  |
| F3.2 | Wrapped (3 deep) and zero-`ExitCoder` rows; keep the existing zero-code case linkable to `cli_errors_json_test.go:145` | 12  |
| F3.3 | Join rows in both orders: `Join(exitErr, plain)` and `Join(plain, exitErr)`; record the first-match depth-first rule   | 12  |
| F3.4 | Nested `ExitError` inside `ExitError`; negative/out-of-range rows                                                      | 12  |
| F3.5 | Run green, then annotate the table with intended-vs-current for the rows the policy will later change                  | 12  |

### M4 — sentinel property sweep (60 min)

| ID   | Task                                                                                             | Min |
| ---- | ------------------------------------------------------------------------------------------------ | --- |
| F4.1 | Loop `sentinelFacts()`: assert `ExitCode(fmt.Errorf("x: %w", fact.err)) != 0`                    | 12  |
| F4.2 | Same loop: assert `1 <= code <= 255`                                                             | 10  |
| F4.3 | Same loop: assert `writeJSONError` envelope `code` equals `ExitCode(err)` (capture via a buffer) | 12  |
| F4.4 | Failure messages must name the sentinel and its class, not just the index                        | 10  |
| F4.5 | Run the sweep under `-race`                                                                      | 8   |

### M5 — testutil harness (90 min)

| ID   | Task                                                                                                                                      | Min |
| ---- | ----------------------------------------------------------------------------------------------------------------------------------------- | --- |
| F5.1 | Define `ExitRunner` (structural: `ExecuteWithArgsToExit`), `ExitCase{Name, Args, WantCode, WantErrIs, WantEnvelopeCode}`, `ProcessResult` | 12  |
| F5.2 | Implement the in-process path of `AssertExitMatrix(t, runner, mapper, cases)` — mapper passed in, no v5 import                            | 12  |
| F5.3 | Golden double: marshal cases+observed to `testdata/exit_codes.json` via the existing `-update-golden` flag                                | 12  |
| F5.4 | Drift message: show want/observed/`ExitCode` triplet and the exact regenerate command                                                     | 10  |
| F5.5 | `AssertExitNonZero(t, err)` convenience for handler-level tests                                                                           | 8   |
| F5.6 | godoc with a copy-paste consumer example (mirrors `AssertDescribeContract`'s doc shape)                                                   | 12  |
| F5.7 | Smoke test inside `pkg/testutil` proving the harness imports nothing from v5                                                              | 12  |

### M6 — harness self-test (60 min)

| ID   | Task                                                                                                          | Min |
| ---- | ------------------------------------------------------------------------------------------------------------- | --- |
| F6.1 | Re-exec scaffolding: env var selects the failure sub-case, `-test.run` confines the child to the harness test | 12  |
| F6.2 | Case: a deliberately wrong `want` makes the matrix fail with the triplet in the message                       | 12  |
| F6.3 | Case: a zero-`ExitCoder` regression is reported as "got 1, want 42" (not silently green)                      | 12  |
| F6.4 | Wire into `pkg/testutil`'s suite and confirm the child exits non-zero only in the failure cases               | 12  |

### M7 — process-level matrix (90 min)

| ID   | Task                                                                                                                     | Min |
| ---- | ------------------------------------------------------------------------------------------------------------------------ | --- |
| F7.1 | `TestMain` builds a fixture CLI once into `t.TempDir()`; fixture lives in `pkg/testutil/testdata/` next to `describeapp` | 12  |
| F7.2 | `RunBinary` capture via `Run()` + `*exec.ExitError`; document the `-1`-on-signal rule inline                             | 12  |
| F7.3 | Rows: success 0, plain 1, `ExitError(42)`, foreign 256 → 1                                                               | 12  |
| F7.4 | Assert the error is printed exactly ONCE and on stderr; stdout stays clean                                               | 12  |
| F7.5 | Assert `SilenceUsage`: no usage block in the failure output                                                              | 12  |
| F7.6 | Run with `NO_COLOR=1` and no TTY to pin the CI shape                                                                     | 10  |

### M8 — binary failure sweep (45 min)

| ID   | Task                                                                                       | Min |
| ---- | ------------------------------------------------------------------------------------------ | --- |
| F8.1 | `AssertFailureModesExitNonZero(t, binary, cases)` over a list of arg sets                  | 12  |
| F8.2 | Consume it against the taskctl binary in `tests/integration`                               | 12  |
| F8.3 | Negative self-test with a fixture that returns from `main` after printing (must be caught) | 12  |

### M9 — migrate ad-hoc tests (45 min)

| ID   | Task                                                                                               | Min |
| ---- | -------------------------------------------------------------------------------------------------- | --- |
| F9.1 | Replace `cli_exec_test.go:138-156`'s helper with seam-based assertions                             | 12  |
| F9.2 | Delete the now-duplicated subprocess helper and re-run the file                                    | 10  |
| F9.3 | Replace the "Can't test os.Exit directly" block in `cli_superb_test.go` with a real seam assertion | 12  |

### M10 — contract document (60 min)

| ID    | Task                                                                                     | Min |
| ----- | ---------------------------------------------------------------------------------------- | --- |
| F10.1 | `docs/EXIT_CODES.md` §1: the precedence ladder as a table with a worked example per rung | 12  |
| F10.2 | §2: default policy == today's behavior, and what `WithExitCodePolicy` adds               | 12  |
| F10.3 | §3: signal/timeout numbers (130/143/124) and why the default stays 1 until opted in      | 12  |
| F10.4 | §4: foreign `ExitCoder` rules and the 256→0 trap, with the shell reproduction            | 12  |

### M11 — ERROR_REFERENCE Exit column (75 min)

| ID    | Task                                                                                                  | Min |
| ----- | ----------------------------------------------------------------------------------------------------- | --- |
| F11.1 | Extend `GenerateErrorReference` with an `Exit` column sourced from the same facts/policy              | 12  |
| F11.2 | Regenerate with `-update-golden`; keep the BEGIN/END splice markers byte-stable                       | 12  |
| F11.3 | Update the drift test and confirm dprint's table re-alignment still normalizes (the `0ce8112` lesson) | 12  |
| F11.4 | Re-run the drift test twice to prove idempotence                                                      | 12  |

### M12 — envelope agreement (45 min)

| ID    | Task                                                                                         | Min |
| ----- | -------------------------------------------------------------------------------------------- | --- |
| F12.1 | Thread the CLI's policy into `writeJSONError` so the envelope and the process share one fold | 12  |
| F12.2 | Relation test: envelope `code` == `ExitCode(err)` for the lattice rows                       | 12  |
| F12.3 | Assert both `error_code` (string) and `code` (int) are present and non-contradictory         | 10  |

### M13 — policy object (75 min)

| ID    | Task                                                                                        | Min |
| ----- | ------------------------------------------------------------------------------------------- | --- |
| F13.1 | `ExitCodePolicy` type with an all-1 default and a documented zero value                     | 12  |
| F13.2 | `WithExitCodePolicy(p)` CLI option + field on the spec                                      | 12  |
| F13.3 | Implement the fold order explicitly: nil → `ExitCoder` → cancellation → class → 1           | 12  |
| F13.4 | Golden test: default policy reproduces today's codes for the whole lattice + sentinel sweep | 12  |
| F13.5 | Option godoc: non-breaking statement + link to `docs/EXIT_CODES.md`                         | 10  |

### M14 — partition totality (60 min)

| ID    | Task                                                                                       | Min |
| ----- | ------------------------------------------------------------------------------------------ | --- |
| F14.1 | Enumerate the live `error_code` set from `sentinelFacts()` at test time (never hand-count) | 10  |
| F14.2 | Assert the union of policy classes covers every code                                       | 12  |
| F14.3 | Assert pairwise disjointness (a code in two classes is a bug)                              | 12  |
| F14.4 | Failure message lists the offending code and both classes                                  | 10  |

### M15 — signal identity (75 min)

| ID    | Task                                                                                                                            | Min |
| ----- | ------------------------------------------------------------------------------------------------------------------------------- | --- |
| F15.1 | Replace `signal.NotifyContext` with `signal.Notify` + a buffered channel at `cli.go:664`                                        | 12  |
| F15.2 | Store the received signal in per-run state (not the CLI, to keep `Execute` reentrant)                                           | 12  |
| F15.3 | Preserve the graceful-shutdown trigger (`ctx.Err() != nil` path) and `WithoutCancel` teardown                                   | 12  |
| F15.4 | Keep the two-signal set (SIGINT/SIGTERM) identical; no new signals without a decision                                           | 10  |
| F15.5 | Confirm no in-process signal test is possible (a raised signal kills the test process); record why the assertion belongs to M17 | 12  |

### M16 — policy numbers (60 min)

| ID    | Task                                                                        | Min |
| ----- | --------------------------------------------------------------------------- | --- |
| F16.1 | `OnCancel` map: SIGINT→130, SIGTERM→143                                     | 12  |
| F16.2 | `OnTimeout`: `context.DeadlineExceeded`/`ErrCommandTimeout` → 124           | 12  |
| F16.3 | Example `ByClass` map in docs (flag→2, config→78) — documented, not default | 12  |
| F16.4 | Non-breaking test: with no policy configured, every row still returns 1     | 10  |

### M17 — signal process test (75 min)

| ID    | Task                                                                  | Min |
| ----- | --------------------------------------------------------------------- | --- |
| F17.1 | Fixture command that blocks until its context is cancelled            | 12  |
| F17.2 | Send SIGINT; assert `ExitCode() == 130` **and** `Signaled() == false` | 12  |
| F17.3 | Send SIGTERM; assert `ExitCode() == 143` and not-signaled             | 12  |
| F17.4 | Assert DI graceful shutdown actually ran (shutdowner recorded)        | 12  |
| F17.5 | Skip on non-Unix (`runtime.GOOS`) and under `-short`                  | 10  |

### M18 — lint CG010 (100 min)

| ID    | Task                                                                                              | Min |
| ----- | ------------------------------------------------------------------------------------------------- | --- |
| F18.1 | Rule meta + ID `CG010` + Description (note: CG009 is taken — see §0 errata 1)                     | 12  |
| F18.2 | AST detection of `os.Exit(<non-zero integer literal>)` in files importing cmdguard (no type info) | 12  |
| F18.3 | `//cmdguard-lint:ignore CG010 <reason>` on the line or one above; reason required                 | 12  |
| F18.4 | Fixture corpus with hand-audited expected findings (the timesheets 18/18 discipline)              | 12  |
| F18.5 | Baseline + ratchet wiring (`baseline.go`), default `.cmdguard-lint-baseline.json`                 | 12  |
| F18.6 | Regenerate the rules table (`rules --markdown`) and its drift guard                               | 12  |
| F18.7 | Fleet FP check over cmdguard/erraudit/go-structure-linter; document every suppression             | 12  |

### M19 — lint surfaces (30 min)

| ID    | Task                                                       | Min |
| ----- | ---------------------------------------------------------- | --- |
| F19.1 | README rule table row for CG010                            | 10  |
| F19.2 | `lint/README` + consumer SKILL rule list (CG001-CG010)     | 10  |
| F19.3 | `go build ./... && golangci-lint run ./...` inside `lint/` | 10  |

### M20 — taskctl dogfood (75 min)

| ID    | Task                                                                          | Min |
| ----- | ----------------------------------------------------------------------------- | --- |
| F20.1 | `AssertExitMatrix` for taskctl's failure commands (not-found → 2, usage → 2)  | 12  |
| F20.2 | Document taskctl's own exit codes in its README table                         | 12  |
| F20.3 | Use `ExecuteWithArgsToExit` where the test previously asserted on errors only | 12  |
| F20.4 | Add the matrix to `main_test.go` as the reference consumer example            | 12  |
| F20.5 | Full taskctl suite + `-race`                                                  | 10  |

### M21 — memory and docs (45 min)

| ID    | Task                                                                                                                               | Min |
| ----- | ---------------------------------------------------------------------------------------------------------------------------------- | --- |
| F21.1 | AGENTS.md gotchas: 256 masking, signal identity, join order                                                                        | 12  |
| F21.2 | AGENTS.md: harness location + the testutil→v5 import-cycle constraint                                                              | 10  |
| F21.3 | `.agents/skills/cmdguard/SKILL.md` exit-code section; then run `check-skill-fanout.sh` and read the skill THROUGH the fan-out path | 12  |
| F21.4 | FEATURES.md rows 38/39/357 (add the policy + harness, keep claims true)                                                            | 10  |

### M22 — repeated Execute stability (30 min)

| ID    | Task                                                      | Min |
| ----- | --------------------------------------------------------- | --- |
| F22.1 | Run the matrix twice on one CLI instance                  | 10  |
| F22.2 | Assert identical codes per run (no state leak into codes) | 10  |
| F22.3 | Confirm under `-race`                                     | 8   |

### M23 — gates (45 min)

| ID    | Task                                                                                              | Min |
| ----- | ------------------------------------------------------------------------------------------------- | --- |
| F23.1 | `go test ./... -count=1 -timeout 120s -race`                                                      | 12  |
| F23.2 | `golangci-lint run ./...` — 0 issues, no new exclusions                                           | 12  |
| F23.3 | The 7 sub-module build+test loop (`glamour prompts spinner telemetry flightrecorder lint schema`) | 12  |

### M24 — docs and release gates (45 min)

| ID    | Task                                                                      | Min |
| ----- | ------------------------------------------------------------------------- | --- |
| F24.1 | `docs-freshness --pre-flight` on the living-doc lines BEFORE editing them | 12  |
| F24.2 | `docs-gates run .` (battery green, cadence untouched)                     | 12  |
| F24.3 | `scripts/pre-tag-check.sh` + `scripts/check-guide-sync.sh`                | 12  |

### M25 — release v5.2.0 (90 min)

| ID    | Task                                                                                      | Min |
| ----- | ----------------------------------------------------------------------------------------- | --- |
| F25.1 | Publish-shape audit: real sibling pins + unversioned local replaces (D12 deviation stays) | 12  |
| F25.2 | Tag `v5.2.0` (+ `lint/vX` if the rule ships) and push                                     | 12  |
| F25.3 | Verify proxy propagation and the pkg.go.dev page                                          | 12  |
| F25.4 | GitHub release notes built from commit messages (no CHANGELOG entry — §0 errata 2)        | 12  |
| F25.5 | `go get` smoke in one consumer repo                                                       | 12  |

### M26 — website (75 min)

| ID    | Task                                                                       | Min |
| ----- | -------------------------------------------------------------------------- | --- |
| F26.1 | `website/src/content/docs/guides/exit-codes.mdx`                           | 12  |
| F26.2 | Sidebar/nav entry                                                          | 10  |
| F26.3 | `scripts/check-guide-sync.sh` (stale major, API symbols, compiled samples) | 12  |
| F26.4 | Internal links + `check-website-links.py`                                  | 12  |
| F26.5 | Build, typecheck, html-validate, deploy verify                             | 12  |

### M27 — roadmap (15 min)

| ID    | Task                                                                                        | Min |
| ----- | ------------------------------------------------------------------------------------------- | --- |
| F27.1 | ROADMAP: `describe` publishes the exit policy (additive within `schema_version`)            | 8   |
| F27.2 | ROADMAP: taxonomy beyond the default (sysexits vs small ints) with the breaking-change note | 7   |

---

## 4. Execution graph

```mermaid
flowchart TD
    subgraph T1["1% -> 51%"]
        M1["M1 ExecuteToExit seam"]
        M2["M2 Clamp foreign codes"]
    end
    subgraph T4["4% -> 64%"]
        M3["M3 Precedence lattice"]
        M4["M4 Sentinel property sweep"]
        M5["M5 testutil AssertExitMatrix"]
        M6["M6 Harness self-test"]
    end
    subgraph T20["20% -> 80%"]
        M7["M7 Process matrix"]
        M9["M9 Migrate ad-hoc tests"]
        M10["M10 docs/EXIT_CODES.md"]
        M12["M12 Envelope agreement"]
        M21["M21 AGENTS/SKILL/FEATURES"]
        M23["M23 Gates green"]
    end
    subgraph REST["Remaining 20% -> 100%"]
        M8["M8 Binary failure sweep"]
        M11["M11 Exit column"]
        M13["M13 ExitCodePolicy"]
        M14["M14 Partition totality"]
        M15["M15 Signal identity"]
        M16["M16 Policy numbers"]
        M17["M17 Signal process test"]
        M18["M18 Lint CG010"]
        M19["M19 Lint surfaces"]
        M20["M20 taskctl dogfood"]
        M22["M22 Repeat-Execute codes"]
        M24["M24 Docs + pre-tag gates"]
        M25["M25 Release v5.2.0"]
        M26["M26 Website guide"]
        M27["M27 ROADMAP"]
    end

    M1 --> M3
    M2 --> M3
    M2 --> M4
    M1 --> M5
    M5 --> M6
    M1 --> M7
    M7 --> M8
    M5 --> M8
    M3 --> M9
    M3 --> M10
    M2 --> M13
    M7 --> M12
    M13 --> M12
    M13 --> M14
    M1 --> M15
    M13 --> M16
    M15 --> M16
    M15 --> M17
    M16 --> M17
    M4 --> M11
    M13 --> M11
    M5 --> M18
    M18 --> M19
    M5 --> M20
    M6 --> M20
    M3 --> M21
    M10 --> M21
    M3 --> M22
    M21 --> M24
    M9 --> M23
    M10 --> M23
    M11 --> M23
    M12 --> M23
    M14 --> M23
    M17 --> M23
    M20 --> M23
    M22 --> M23
    M23 --> M25
    M24 --> M25
    M10 --> M26
    M10 --> M27
```

**Critical path:** `M1 → M5 → M6 → M20 → M23 → M25` (6 links, ~5 h) if the policy layer
(M13-M17) is deferred. With the policy layer the path is `M1 → M3 → M2 → M13 → M16 → M17 →
M23 → M25` (~7 h).

---

## 5. Guardrails — do not verschlimmbessern

1. **No taxonomy by default.** The default policy must keep returning today's codes; class codes
   are opt-in. Anything else silently changes meaning for every `$?`-switching script and is a
   v6-class break, not a v5.2 feature.
2. **Do not split the fact table.** Exit code joins `sentinelFacts()` as one more derived fact; a
   parallel table is the split-brain this repo has already paid for (config keys, `0ce8112`).
3. **Do not import v5 from `pkg/testutil`.** Structural interfaces only (§0 errata 3). A cycle
   breaks the internal-test-package convention that core's 479 test functions depend on.
4. **Do not delete or rename a machine `error_code`.** Codes survive identifier renames; scripts
   and agents switch on them.
5. **Golden updates are reviewed as data.** `-update-golden` output goes into the diff; a taxonomy
   change must be visible, never a silent test edit.
6. **No new exclusion without a written reason.** The tracked exclusion count in AGENTS.md is a
   ratchet; CG010 must earn its place with hand-audited fixtures, not a blanket ignore.
7. **`docs/planning/` gets the plan, not the TODO list.** Living-doc edits go through the
   pre-flight ritual in §8 rather than riding along with this commit.

---

## 6. Verification recipe (run in this order)

```bash
# 1. fast loop while building
go test ./pkg/cmdguard/v5/ -run 'Exit|Sentinel|Policy' -count=1 -race

# 2. harness integrity
go test ./pkg/testutil/ ./tests/integration/ -count=1 -race

# 3. full suite
go test ./... -count=1 -timeout 120s -race

# 4. lint (0 issues; no new exclusions)
golangci-lint run ./...

# 5. sub-modules (root build does NOT descend)
for m in glamour prompts spinner telemetry flightrecorder lint schema; do (cd $m && go build ./... && go test ./... -count=1); done

# 6. docs + release gates
docs-gates run .
scripts/pre-tag-check.sh
```

Acceptance for "the framework works": a deliberately wrong `want` code turns the matrix red; a
`256`-returning `ExitCoder` cannot exit 0; the process test observes 130 without `Signaled()`;
and `docs/EXIT_CODES.md` predicts every observed number.

---

## 7. Open owner decisions

1. **Taxonomy:** stay at "everything 1" until v6, or ship an opt-in `ByClass` map in v5.2 (recommended: opt-in map, zero default change)?
2. **Signal identity rework:** is replacing `NotifyContext` worth it now (needed for 130/143), or defer the numbers and keep the current behaviour documented as `1`?
3. **`describe` exposure:** should the machine contract publish the exit policy now, or stay a `schema_version`-additive ROADMAP item?
4. **Release shape:** one v5.2.0 for library + lint rule, or a separate `lint/vX.Y.Z` tag?

---

## 8. Harvest rows (NOT applied in this commit)

`TODO_LIST.md` stays the living source. Apply after running, in this order:

```bash
docs-freshness --pre-flight     # stdin: the candidate rows
docs-gates run .                # battery BEFORE the edit's commit
```

Candidate rows (one section, `## Exit-code harness (harvested 2026-12-07_00-27 plan)`):

| #   | Task                                                                                 | Evidence / notes                                                     | Status  |
| --- | ------------------------------------------------------------------------------------ | -------------------------------------------------------------------- | ------- |
| EX1 | `ExecuteToExit` / `ExecuteWithArgsToExit` seam; `ExecuteAndExit` delegates           | retires the `cli_superb_test.go:106` "can't test os.Exit" workaround | 🔴 TODO |
| EX2 | Clamp foreign `ExitCoder` codes to 1..255 in the fold                                | proven live: `exit 256` → 0, so a failed CLI can report success      | 🔴 TODO |
| EX3 | `testutil.AssertExitMatrix` + golden + `-update-golden` + harness self-test          | consumer-facing; must not import v5 (cycle)                          | 🔴 TODO |
| EX4 | Precedence-lattice + sentinel property sweep (57 sentinels ≠ 0, ≤ 255)               | edge cases live in precedence; join order is first-match depth-first | 🔴 TODO |
| EX5 | `docs/EXIT_CODES.md` contract + generated `Exit` column in `ERROR_REFERENCE.md`      | "proper" is currently undefined; no exit contract doc exists         | 🔴 TODO |
| EX6 | `ExitCodePolicy` + `WithExitCodePolicy` (default == today) + partition totality test | non-breaking path to class codes                                     | 🔴 TODO |
| EX7 | Signal identity (`signal.Notify` + remembered signal) for 130/143/124                | `signal.NotifyContext` at `cli.go:664` discards which signal arrived | 🔴 TODO |
| EX8 | Lint rule **CG010** (`os.Exit(<literal>)` in consumers)                              | CG009 is already claimed twice — see plan §0 errata 1                | 🔴 TODO |
| EX9 | taskctl dogfood + website `guides/exit-codes.mdx`                                    | consumers copy taskctl, not the changelog                            | 🔴 TODO |
