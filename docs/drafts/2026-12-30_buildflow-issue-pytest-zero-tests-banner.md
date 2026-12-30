TITLE: pytest-test parses pytest's zero-tests banner into 5–6 warning findings on a green step (exit 5 = NO_TESTS_COLLECTED)

> [!NOTE]
> This filing was drafted by GLM-5.4 via Crush from an AI-run investigation, not at my request. When the failure traces to an external report, that source is linked in the body.
>
> - [ ] MANUALLY REVIEWED by `@Lars Artmann` at `[<date-time>]`

**TL;DR**: `pytest-test` runs bare `pytest`; when pytest collects nothing it
exits 5 and prints a 5–6 line banner, and the generic line parser turns every
banner line into one warning finding while the step shows ✔. The ask: exit 5
is one verdict — zero findings, step not applicable with the reason "no tests
collected" — and real failures come from a structured report, not the line
fallback (#113's shape).

BuildFlow `4ce7f37` (2026-12-28), same at master `abdaa3270` (2026-12-30).
pytest 9.1.1 and 9.2.0.

## Symptom

A repo with Python sources and no test suite (cmdguard at `3dc1c10`: four
`scripts/*.py`, zero test files). What the step runs, and what pytest answers:

```console
$ pytest; echo "exit=$?"
============================= test session starts ==============================
platform linux -- Python 3.14.8, pytest-9.1.1, pluggy-1.6.0
rootdir: /path/to/repo
collected 0 items

============================ no tests ran in 0.00s =============================
exit=5
```

```console
$ buildflow -s pytest-test --format finding
INFO  ✔ pytest-test 411ms
INFO  v2 results: 1 success, 0 failed, 0 skipped (+0 via config)
WARN  report builder: patched findings missing identity fields tool=pytest-test missing_tool_name=0 missing_id=0 missing_file=5
```

Five findings, all severity `warning`, one shared id, position `file: ".", line: 0`:

```text
pytest-test:pytest-test:0523a4968e44be50  "============================= test session starts =============================="
pytest-test:pytest-test:0523a4968e44be50  "platform linux -- Python 3.14.8, pytest-9.1.1, pluggy-1.6.0"
pytest-test:pytest-test:0523a4968e44be50  "rootdir: /path/to/repo"
pytest-test:pytest-test:0523a4968e44be50  "collected 0 items"
pytest-test:pytest-test:0523a4968e44be50  "============================ no tests ran in 0.00s ============================="
```

A pytest with plugins installed prints one more header line
(`plugins: anyio-4.16.0`) → 6 findings, same ids. UNVERIFIED: which exact
sixth line cmdguard's own December runs carried — the stored step rows keep
the count, not the messages.

`--fail-on-findings` on the same tree: exit 69, "5 warning-or-higher findings
remain after auto-fix".

Scale (local state DB, `step_outputs`, since 2026-11-30): 798 of 1,038
successful `pytest-test` rows carry exactly 5 or 6 warnings, across 62 of 74
repos (count shape — the rows keep counts, not messages). cmdguard's rows: 5 warnings at 2026-12-08T13:31Z (`c8c63cf`), 6 at
2026-12-08T22:53Z and three times on 2026-12-09 (`9c34ea2`, `3dc1c10`), then
`skipped` from 2026-12-09T15:34Z on — `skip_steps: [pytest-test]` landed in
cmdguard `c49d6c3` (`.buildflow.yml:53-58`), which also switches the step off
for the day a real test suite exists.

## Root cause (source)

`tools/providers/python_tools.go:230-245` (`abdaa3270`): `NewPytestTestProvider`
is `simpleDetector(runner, name, "pytest", []string{}, ...)` (`:242`) — bare
`pytest`, no report flag, no exit-code handling.

`tools/providers/provider_helpers.go:59-85`: every non-Infrastructure error
from `runner.Run` goes to `FindingsFromOutputGuarded` (`:68`); findings > 0 →
`return report, nil` (`:76-79`). pytest's exit 5 arrives exactly there:
`CmdRunner.Run` folds every non-zero exit into `Transient`
(`CodeToolExecutionFailed`, `cmdrun.go:214-218`) and hands back the combined
output.

`tools/providers/output_parser.go:116-133`: `ParseColonFormat` (`:126`) matches
no banner line, so the `parseLineFormat` fallback (`:129`, defined `:74-95`)
makes one warning per non-empty line. `usageOrCrashMarkers` (`:143-156`) has no
marker for pytest's "no tests ran" banner, so the phantom guard stays quiet —
the gotcha #142/#143/#158/#196 class, one instance still open.

pytest's own contract: `ExitCode.NO_TESTS_COLLECTED = 5`
(`_pytest/config/__init__.py:101-120`, pytest 9.1.1), banner text
`no tests ran` at `_pytest/terminal.py:1470`.

Same fixture, two more shapes through the same parser: one failing test → one
warning `scripts/test_tool.py:2 AssertionError`, step still ✔ (exit 1 takes
the same path); one collection error → two warnings with the messages
`in import_module` and `in <module>`.

## Expected

A run that collected nothing is one verdict, not N findings: zero findings and
the step reported not applicable / skipped with the reason `no tests collected`
(the `NewNotApplicableError` verdict vulnix uses, gotcha #142). Exit 0 under
`--fail-on-findings`.

## Proposed fix

- **Exit code 5 → no findings + a skip reason.** Never line-parse that output.
  The exit code is already reachable in a provider: `exitCodeFromErr`
  (`tools/providers/formatter_args.go:79-81`, `abdaa3270`).
- Then, as #113 did for bandit: parse a structured report (`--junitxml`, or a
  strict `-rf`/`--tb=line` grammar) — one finding per failed test at error
  severity, exit 0 → no findings, anything unparsed → reject the scan.

## To verify

- Zero-test tree → `buildflow -s pytest-test --format finding` → 0 findings,
  step not applicable with the reason, exit 0 under `--fail-on-findings`.
- One failing test → exactly one finding that names the test, step red.
- Regression test with the captured banner above as the fixture.

💘 Generated with Crush
