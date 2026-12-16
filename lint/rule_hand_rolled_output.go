package lint

import (
	"slices"
	"strings"

	"github.com/larsartmann/go-finding"
	linter "github.com/larsartmann/go-linter-sdk"
)

// checkHandRolledOutput flags each write-signal call site reachable from a
// NewCommand/NewParentCommand handler func literal (rule CG012).
//
// Origin: the crm audit (issue #40). Every crm command prints a hand-built
// JSON line through stdlib encoding/json/v2 while the CLI passes no
// WithOutputFormat: a raw JSON line at the terminal, none of the go-output
// formats, two renderers on failure (JSON line on stdout, fang block on
// stderr), and no cmdguard JSON error envelope. README "Rich Output" and
// examples/taskctl show the road; the linter was silent.
//
// Detection reuses the handler reachability closure built once in analyze
// (see buildHandlerReachIndex): a handler func literal plus every
// package-level function it reaches through same-package calls by name,
// transitively — crm's doctor handler reaches json.MarshalWrite only via
// doctorRun → writeDoctorReport, so both hops must be traced. A function that
// renders through the output battery (OutputResult/OutputTable or go-output's
// RenderUnknown/RenderTable/WriteRendered) contributes none of its sites, and
// a write whose target is os.Stderr is not a signal (the construction-error
// channel). A CLI that prints nothing hand-rolled stays unflagged.
//
// Untraced, the same class as the README "Known limitations": handlers passed
// as named functions, Builder-API (v5.Add) handlers, methods (s.write(r)),
// writers held in struct fields, and dot imports.
//
// False-positive budget: 0 on the negative corpora (cmdguard itself,
// examples/taskctl, erraudit, go-structure-linter, branching-flow) — their
// handlers are named functions or render through the battery.
func checkHandRolledOutput(proj *project, meta linter.RuleMeta) []finding.Finding {
	var findings []finding.Finding

	for _, group := range proj.handlerReach {
		for _, site := range group {
			findings = append(findings, newFinding(
				meta,
				handRolledMessage(site.signal),
				site.file.pos(site.call),
			).
				WithConfidence(finding.ConfidenceHigh).
				WithSuggestion(
					"Render through cmdguard.OutputResult/OutputTable (WithOutputFormat registers -o/--output "+
						"and the JSON error envelope) instead of writing raw output to the writer",
				).
				MustBuild())
		}
	}

	slices.SortFunc(findings, compareFindingsByPosition)

	return findings
}

// compareFindingsByPosition orders findings by file, then line, then column
// so the CLI output is deterministic (the reachability index is keyed by
// directory group, whose map iteration order is not).
func compareFindingsByPosition(a, b finding.Finding) int {
	if c := strings.Compare(string(a.Position.File), string(b.Position.File)); c != 0 {
		return c
	}

	if c := a.Position.Line - b.Position.Line; c != 0 {
		return c
	}

	return a.Position.Column - b.Position.Column
}

// handRolledMessage renders the CG012 message for one signal family.
func handRolledMessage(signal string) string {
	switch signal {
	case "write":
		return "hand-rolled command output: a raw Write relays bytes instead of rendering through the output battery"
	case "io.Copy":
		return "hand-rolled command output: io.Copy relays a response body instead of rendering through the output battery"
	default:
		return "hand-rolled command output: " + signal +
			" writes raw output instead of rendering through the output battery"
	}
}
