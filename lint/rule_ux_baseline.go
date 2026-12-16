package lint

import (
	"go/ast"
	"go/token"
	"strconv"
	"strings"

	"github.com/larsartmann/go-finding"
	linter "github.com/larsartmann/go-linter-sdk"
)

// checkMissingShortDescription detects NewCommand / NewParentCommand calls
// without a WithShort option (rule CG007).
//
// Origin: the v5 end-goal plan (docs/planning/2026-11-01_v5-end-goal-paved-road.md,
// workstream W5). A command without a short description renders as a blank
// line in `--help`, is invisible in command lists, and fails
// WithStrictValidation. cmdguard's constructors cannot reject it in Lenient
// mode without breaking existing consumers, so the linter carries the
// baseline until v5 flips the default.
//
// Detection is syntactic: the command options are literal arguments of the
// constructor call. A spread option argument (`opts...`) makes the call
// unknowable and is skipped rather than guessed.
func checkMissingShortDescription(proj *project, meta linter.RuleMeta) []finding.Finding {
	var findings []finding.Finding

	for i := range proj.files {
		file := &proj.files[i]
		if strings.HasSuffix(file.relPath, "_test.go") {
			continue
		}

		cmdguardPath := firstCmdguardPath(file.imports)
		if cmdguardPath == "" {
			continue
		}

		ast.Inspect(file.file, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}

			if !file.isSelectorCall(call, cmdguardPath, "NewCommand") &&
				!file.isSelectorCall(call, cmdguardPath, "NewParentCommand") {
				return true
			}

			if callHasSpreadOption(call) || hasShortOption(file, cmdguardPath, call) {
				return true
			}

			findings = append(findings, newFinding(
				meta,
				missingShortMessage(call),
				file.pos(call),
			).
				WithConfidence(finding.ConfidenceHigh).
				WithSuggestion("Add cmdguard.WithShort(\"one-line description\") to the command options").
				MustBuild())

			return true
		})
	}

	return findings
}

// checkMissingCLIVersion detects NewCLI calls without any version source
// (rule CG008).
//
// Origin: the v5 end-goal plan, workstream W5. A CLI without a version cannot
// answer `--version`, cannot be identified in bug reports, and cannot be
// matched to a release in operator logs. cmdguard cannot require it at
// construction without breaking every existing consumer, so the linter reports
// the baseline.
//
// Detection accepts either version source: WithCLIVersion, or
// WithFangOptions(fang.WithVersion(...)). A spread option argument (`opts...`)
// makes the call unknowable and is skipped rather than guessed.
func checkMissingCLIVersion(proj *project, meta linter.RuleMeta) []finding.Finding {
	var findings []finding.Finding

	for i := range proj.files {
		file := &proj.files[i]
		if strings.HasSuffix(file.relPath, "_test.go") {
			continue
		}

		cmdguardPath := firstCmdguardPath(file.imports)
		if cmdguardPath == "" {
			continue
		}

		ast.Inspect(file.file, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok || !file.isSelectorCall(call, cmdguardPath, "NewCLI") {
				return true
			}

			if callHasSpreadOption(call) || callHasAnyVersionSource(file, cmdguardPath, call) {
				return true
			}

			findings = append(findings, newFinding(
				meta,
				"NewCLI has no version source: the binary cannot report which build it is, and --version is unavailable",
				file.pos(call),
			).
				WithConfidence(finding.ConfidenceHigh).
				WithSuggestion(
					"Pass cmdguard.WithCLIVersion(version.Version) to NewCLI "+
						"(and register VersionCommand for a subcommand)",
				).
				MustBuild())

			return true
		})
	}

	return findings
}

// callHasSpreadOption reports whether the call passes a variadic spread
// argument (`opts...`), which hides the option set from syntactic analysis.
func callHasSpreadOption(call *ast.CallExpr) bool {
	return call.Ellipsis.IsValid()
}

// checkOutputBatteryNotAdopted detects NewCLI/NewApp calls without
// WithOutputFormat whose command handlers hand-roll output (rule CG011).
//
// Origin: the crm audit (issue #40). crm's NewCLI passes no WithOutputFormat,
// so `crm describe` lists no -o flag and every command prints a hand-built
// JSON line: none of the go-output formats, two renderers on failure, and no
// cmdguard JSON error envelope (it rides WithOutputFormat). CG011 alone would
// be silenced by a cosmetic WithOutputFormat — CG012 keeps the conversion
// honest after the opt-in.
//
// Detection reuses the CG012 handler reachability closure instead of counting
// every raw write in the package: the write evidence must be reachable from a
// command handler, because a consumer can legitimately print outside its
// commands (log setup, LSP transports, tool-protocol output) while its
// commands render nothing — a CLI whose commands hand-roll nothing stays
// unflagged. The site is the constructor call in the handler-carrying
// package; cross-package command wiring is the same untraced class as the
// other name-tracing rules. Detection skips spread option arguments
// (`opts...`), as CG008 does, and accepts either spelling of the option
// (WithOutputFormat, WithOutputFormatName).
func checkOutputBatteryNotAdopted(proj *project, meta linter.RuleMeta) []finding.Finding {
	var findings []finding.Finding

	for i := range proj.files {
		file := &proj.files[i]
		if strings.HasSuffix(file.relPath, "_test.go") {
			continue
		}

		cmdguardPath := firstCmdguardPath(file.imports)
		if cmdguardPath == "" {
			continue
		}

		if len(proj.handlerReachFor(file)) == 0 {
			continue
		}

		ast.Inspect(file.file, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}

			if !file.isSelectorCall(call, cmdguardPath, "NewCLI") &&
				!file.isSelectorCall(call, cmdguardPath, "NewApp") {
				return true
			}

			if callHasSpreadOption(call) || callHasAnyOutputFormatOption(file, cmdguardPath, call) {
				return true
			}

			findings = append(findings, newFinding(
				meta,
				"NewCLI has no WithOutputFormat while the commands hand-roll output: no -o/--output flag, "+
					"no go-output formats, and the JSON error envelope stays off",
				file.pos(call),
			).
				WithConfidence(finding.ConfidenceHigh).
				WithSuggestion(
					"Pass cmdguard.WithOutputFormat(output.FormatTable) (or another go-output format) to NewCLI "+
						"and render command output through OutputResult/OutputTable",
				).
				MustBuild())

			return true
		})
	}

	return findings
}

// callHasAnyOutputFormatOption reports whether the constructor call passes
// the output-battery option, under either of its spellings.
func callHasAnyOutputFormatOption(file *sourceFile, cmdguardPath string, call *ast.CallExpr) bool {
	for _, arg := range call.Args {
		optCall, ok := arg.(*ast.CallExpr)
		if !ok {
			continue
		}

		if file.isSelectorCall(optCall, cmdguardPath, "WithOutputFormat") ||
			file.isSelectorCall(optCall, cmdguardPath, "WithOutputFormatName") {
			return true
		}
	}

	return false
}

// hasShortOption reports whether the constructor call passes WithShort with a
// non-empty description.
func hasShortOption(file *sourceFile, cmdguardPath string, call *ast.CallExpr) bool {
	for _, arg := range call.Args {
		optCall, ok := arg.(*ast.CallExpr)
		if !ok || !file.isSelectorCall(optCall, cmdguardPath, "WithShort") {
			continue
		}

		if len(optCall.Args) == 0 {
			continue
		}

		if lit, ok := optCall.Args[0].(*ast.BasicLit); ok && lit.Kind == token.STRING {
			if description, err := strconv.Unquote(lit.Value); err == nil && strings.TrimSpace(description) == "" {
				continue
			}
		}

		return true
	}

	return false
}

// callHasAnyVersionSource reports whether the NewCLI call supplies a version
// through WithCLIVersion or a fang WithVersion option.
func callHasAnyVersionSource(file *sourceFile, cmdguardPath string, call *ast.CallExpr) bool {
	for _, arg := range call.Args {
		optCall, ok := arg.(*ast.CallExpr)
		if !ok {
			continue
		}

		if file.isSelectorCall(optCall, cmdguardPath, "WithCLIVersion") {
			return true
		}

		if file.isSelectorCall(optCall, cmdguardPath, "WithFangOptions") &&
			containsFangVersion(file, optCall.Args) {
			return true
		}
	}

	return false
}

// missingShortMessage renders the CG007 message, naming the command when its
// Use argument is a string literal and staying generic otherwise.
func missingShortMessage(call *ast.CallExpr) string {
	const consequence = "has no WithShort: it renders as a blank line in --help and fails WithStrictValidation"

	if len(call.Args) == 0 {
		return "command " + consequence
	}

	lit, ok := call.Args[0].(*ast.BasicLit)
	if !ok || lit.Kind != token.STRING {
		return "command " + consequence
	}

	use, err := strconv.Unquote(lit.Value)
	if err != nil || use == "" {
		return "command " + consequence
	}

	return "command " + strconv.Quote(use) + " " + consequence
}
