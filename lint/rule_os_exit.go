package lint

import (
	"go/ast"
	"go/token"
	"strconv"
	"strings"

	"github.com/larsartmann/go-finding"
	linter "github.com/larsartmann/go-linter-sdk"
)

// checkOsExitLiteral detects os.Exit called with a non-zero integer literal in
// code that imports cmdguard (rule CG010).
//
// Origin: the exit-code harness plan (docs/planning/2026-12-07_00-27_..., M18).
// cmdguard owns the exit-code contract: ExecuteAndExit maps the returned error
// through ExitCode, and ExecuteToExit/ExecuteWithArgsToExit expose the same fold
// as a testable seam. A literal os.Exit in a consumer hardcodes the status,
// bypasses that mapping, and cannot be asserted in-process. It also inherits
// the 8-bit trap: os.Exit(256) exits 0, i.e. success.
//
// Detection is syntactic: the call is `os.Exit(<int literal>)`, the file (or
// another file in the tree) imports cmdguard, and the file is not a test. Test
// files are skipped because a re-exec harness legitimately exits from a child
// process. A non-literal argument (variable, expression) is skipped rather than
// guessed.
func checkOsExitLiteral(proj *project, meta linter.RuleMeta) []finding.Finding {
	if !proj.importsCmdguard {
		return nil
	}

	var findings []finding.Finding

	for i := range proj.files {
		file := &proj.files[i]
		if strings.HasSuffix(file.relPath, "_test.go") {
			continue
		}

		ast.Inspect(file.file, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}

			if !file.isSelectorCall(call, osImportPath, "Exit") {
				return true
			}

			if _, isLiteral := nonZeroIntLiteral(call); !isLiteral {
				return true
			}

			findings = append(findings, newFinding(
				meta,
				"os.Exit with a hardcoded code bypasses cmdguard's exit-code contract, cannot be asserted through "+
					"ExecuteToExit, and a value above 255 silently becomes a different code (256 exits 0)",
				file.pos(call),
			).
				WithConfidence(finding.ConfidenceHigh).
				WithSuggestion(
					"Return the error from RunE and let ExecuteAndExit map it, or call "+
						"ExecuteWithArgsToExit(ctx, args, os.Exit) so one fold decides every code",
				).
				MustBuild())

			return true
		})
	}

	return findings
}

// osImportPath is the standard library os package, whose Exit the rule watches.
const osImportPath = "os"

// nonZeroIntLiteral reports whether call is `f(<x>)` with exactly one
// non-zero integer literal argument, returning its value.
func nonZeroIntLiteral(call *ast.CallExpr) (int64, bool) {
	if call == nil || len(call.Args) != 1 {
		return 0, false
	}

	lit, ok := call.Args[0].(*ast.BasicLit)
	if !ok || lit.Kind != token.INT {
		return 0, false
	}

	value, err := strconv.ParseInt(lit.Value, 0, 64)
	if err != nil || value == 0 {
		return 0, false
	}

	return value, true
}
