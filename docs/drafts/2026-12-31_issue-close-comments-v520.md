# Issue close comments for the v5.2.0 / lint v0.5.0 release (drafted 2026-12-31)

Post each comment with `gh issue close <n> --comment "<text>"` AFTER the tags are on the
proxy. One block per issue; the text after `COMMENT:` is the comment verbatim.

## #40 — cmdguard-lint: flag hand-rolled command output that bypasses the output battery

COMMENT: Shipped in `lint/v0.5.0`. CG011 `output battery not adopted` fires at the `NewCLI`/`NewApp` call that passes no `WithOutputFormat` while a command handler reaches a hand-rolled write, and CG012 `hand-rolled command output` fires at each reachable write site (`fmt.Print*`, the stdlib JSON/YAML/XML encoders, `Write` relays), both warnings. The evidence comes from a per-directory call graph over handler func literals, so the crm shape from this issue (14 commands, stdlib encoders, no `-o` flag, no JSON error envelope) is flagged and a tree that prints only outside its commands stays silent. `os.Stderr` and `io.Discard` writes are exempt, spread option lists are skipped, and both option spellings (`WithOutputFormat`, `WithOutputFormatName`) are accepted. Known limits are in `lint/README.md` ("Known limitations"): named handlers, Builder-API (`v5.Add`) handlers, methods, struct-field writers and dot imports are not traced. Zero false positives on cmdguard itself, `examples/taskctl`, erraudit, go-structure-linter and branching-flow. Fixtures live in `lint/rules_output_test.go`.

## #42 — Root-run CLIs bypass the middleware chain — add WithRootHandler

COMMENT: Shipped in v5.2.0. `WithRootHandler[T](fn func(ctx context.Context, cfg *T) error)` and `WithRootCompletion(fn)` (`core/cli_root.go`, re-exported by the v5 package) run a subcommand-less CLI's handler through the full chain: context middleware outermost, plain middleware inside, cleanup hooks around everything, required root flags validated first, middleware seeing `CommandMetadata` with the CLI name and `PhaseRun`. One deviation from the sketch in this issue: positional arguments reach the handler through `ArgsFromContext(ctx)` instead of a third parameter, so the handler keeps the shape of a subcommand handler. An argument naming a subcommand still dispatches to it; a nil handler fails construction with `ErrMissingHandler`. Pinned by `core/cli_root_test.go` and `core/cli_root_construction_test.go` (middleware order, timeout propagation, cleanup hooks, required-flag validation, repeated `Execute`, unchanged `describe` contract, subcommand dispatch). Guide: https://cmdguard.lars.software/guides/middleware/#root-run-clis

## #43 — Show `values:` in help for plain string flags — today only `Enum` fields list them

COMMENT: Shipped in v5.2.0. Every flag kind that carries a `values` tag lists `(one of: …)` in `--help`, in the `describe` contract and in `GenerateHelp()` (`helpWithValues` in `core/type_codec.go`), and a typo suggestion names the accepted values too. A follow-up fix landed in the same release: a `[]string` or array flag with a `values` tag rejected every element set on the command line (it compared the rendered slice) and now validates each element on its own.

## #44 — Flag parse: unknown-flag/missing-value errors bypass ErrFlagParseFailed — ExitCodePolicy's {"flag": 2} cannot reach them

COMMENT: Shipped in v5.2.0. Unknown flags, missing flag values and unknown shorthands now return an error that carries `ErrFlagParseFailed` (class `flag`, `error_code` `flag_parse_failed`), so `ExitCodePolicy{ByClass: map[string]int{"flag": 2}}` and the `Hint:` line reach them. The `(did you mean --x?)` suggestion is kept, a consumer's own `FlagErrorFunc` is still called with its error wrapped, and the fang error view keeps its `Try <app> --help for usage.` footer (`core/flag_parse_errors.go`, `core/cli_flag_errors_test.go`). Guide: https://cmdguard.lars.software/guides/exit-codes/

## #45 — Publish the `pkg/testutil` describe/exit harnesses in v5.2.0 + error-returning variants

COMMENT: Shipped in v5.2.0. `pkg/testutil` re-exports every identifier of `core/testutil`, so the v5.1.0 import path `github.com/larsartmann/cmdguard/v5/pkg/testutil` keeps compiling, and the error-returning variants are in: `VerifyDescribeContract`, `VerifyExitMatrix`, `VerifyExitMatrixGolden`, `VerifyNonZeroExit`, `VerifyFailureModesExitNonZero`, `RunBinaryResult` and `CaptureDescribeContract` for harnesses without a `*testing.T` (every `Assert*` helper is a thin wrapper over them). Godoc: https://pkg.go.dev/github.com/larsartmann/cmdguard/v5/pkg/testutil
