package lint

import (
	"regexp"
	"strings"

	"github.com/larsartmann/go-finding"
)

// suppressionDirective is the in-source suppression comment format:
//
//	//cmdguard-lint:ignore CG001 <required reason>
//
// The directive suppresses the given rule for a finding positioned on the
// same line, or on the line directly below the directive (the common
// "directive above the call" style). A directive without a reason is invalid
// and suppresses nothing.
const suppressionDirective = "//cmdguard-lint:ignore"

var suppressionPattern = regexp.MustCompile(
	`^//cmdguard-lint:ignore\s+([A-Z]+[0-9]+)\s+(\S.*)$`,
)

// applySuppressions drops findings whose position carries an active
// suppression directive.
func applySuppressions(proj *project, findings []finding.Finding) []finding.Finding {
	if len(findings) == 0 {
		return nil
	}

	directives := map[string]map[int]map[string]bool{} // relPath -> line -> ruleIDs

	for i := range proj.files {
		file := &proj.files[i]

		for lineIdx, line := range file.lines {
			ruleID, ok := parseSuppressionLine(line)
			if !ok {
				continue
			}

			if directives[file.relPath] == nil {
				directives[file.relPath] = map[int]map[string]bool{}
			}

			// A directive applies to its own line (0-based index) and the line
			// below it, and directives stack: a trailing directive on a line
			// that also carries a finding for a rule suppressed by the
			// directive above must not erase that rule (last-write-wins would).
			for _, covered := range []int{lineIdx + 1, lineIdx + 2} {
				if directives[file.relPath][covered] == nil {
					directives[file.relPath][covered] = map[string]bool{}
				}

				directives[file.relPath][covered][ruleID] = true
			}
		}
	}

	kept := make([]finding.Finding, 0, len(findings))

	for _, candidate := range findings {
		if candidate.Position.File == "" || candidate.Position.Line <= 0 {
			kept = append(kept, candidate)

			continue
		}

		if directives[string(candidate.Position.File)][candidate.Position.Line][string(candidate.Rule)] {
			continue
		}

		kept = append(kept, candidate)
	}

	return kept
}

// parseSuppressionLine extracts (ruleID, ok) from a source line carrying a
// valid suppression directive. Lines without the directive prefix, without a
// rule ID, or without a reason do not suppress.
func parseSuppressionLine(line string) (string, bool) {
	idx := strings.Index(line, suppressionDirective)
	if idx < 0 {
		return "", false
	}

	match := suppressionPattern.FindStringSubmatch(strings.TrimSpace(line[idx:]))
	if match == nil {
		return "", false
	}

	return match[1], true
}
