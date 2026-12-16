package lint

import (
	"context"
	"fmt"
	"go/ast"
	"strings"

	"github.com/larsartmann/go-finding"
	linter "github.com/larsartmann/go-linter-sdk"
)

// Rule ID constants. IDs are stable once shipped: suppressions
// (//cmdguard-lint:ignore <ID> <reason>) and --enable/--disable filters key on
// them. Never renumber. CG009 is reserved by the CT1 idea (TODO_LIST.md).
const (
	RuleExecuteBypass           = "CG001"
	RuleStaleMajorImport        = "CG002"
	RulePanicOnConstructor      = "CG003"
	RuleSetVersionRuntime       = "CG004"
	RuleDuplicateVersionOpts    = "CG005"
	RuleExecuteErrorReprint     = "CG006"
	RuleMissingDescription      = "CG007"
	RuleMissingVersion          = "CG008"
	RuleOsExitLiteral           = "CG010"
	RuleOutputBatteryNotAdopted = "CG011"
	RuleHandRolledOutput        = "CG012"
)

// ToolName is the finding attribution for every rule in this linter.
const ToolName = "cmdguard-lint"

// CategoryUsage is this linter's custom rule category: findings about how a
// codebase consumes (or under-consumes) cmdguard, as opposed to defects in
// the code itself. The go-linter-sdk explicitly supports domain categories.
const CategoryUsage = linter.Category("usage")

// ruleDefCapacity is the allocation hint for the rule table; the slice grows
// if a future rule group exceeds it.
const ruleDefCapacity = 8

// ruleDef couples a rule's declarative identity with its check. The table in
// allRuleDefs is the single source of truth: AllRules, NewRegistry, and
// Detect all derive from it.
type ruleDef struct {
	meta  linter.RuleMeta
	check func(proj *project, meta linter.RuleMeta) []finding.Finding
}

// allRuleDefs returns every rule with its identity header and detection
// closure. Each check's doc comment carries the rule's origin and trust
// signals; the meta is passed into the check so findings are stamped without
// package-level rule variables. The table is the single source of truth:
// AllRules, NewRegistry, and Detect all derive from it.
func allRuleDefs() []ruleDef {
	defs := make([]ruleDef, 0, ruleDefCapacity)

	defs = append(defs, contractRuleDefs()...)
	defs = append(defs, uxBaselineRuleDefs()...)
	defs = append(defs, exitCodeRuleDefs()...)

	return defs
}

// exitCodeRuleDefs protect cmdguard's exit-code contract: the process status
// must come from one fold (ExitCode), never from a hardcoded literal.
func exitCodeRuleDefs() []ruleDef {
	return []ruleDef{
		{
			meta: linter.RuleMeta{
				ID:   RuleOsExitLiteral,
				Name: "hardcoded os.Exit",
				Description: "os.Exit with a literal code bypasses cmdguard's exit-code contract, cannot be asserted " +
					"through ExecuteToExit, and a value above 255 silently becomes a different code",
				Cat:      linter.CategoryCorrectness,
				Sev:      finding.SeverityWarning,
				ToolName: ToolName,
			},
			check: checkOsExitLiteral,
		},
	}
}

// contractRuleDefs protect cmdguard's documented execution and error contract
// (CG001-CG006). They catch regressions introduced by consumers pulling the
// CLI apart or re-implementing behavior cmdguard already owns.
func contractRuleDefs() []ruleDef {
	return []ruleDef{
		{
			meta: linter.RuleMeta{
				ID:   RuleExecuteBypass,
				Name: "execute bypass",
				Description: "fang.Execute runs the raw cobra tree, bypassing cli.Execute and its signal handling, graceful " +
					"shutdown, cleanup hooks, and single-error-display contract",
				Cat:      linter.CategoryCorrectness,
				Sev:      finding.SeverityCritical,
				ToolName: ToolName,
			},
			check: checkExecuteBypass,
		},
		{
			meta: linter.RuleMeta{
				ID:   RuleStaleMajorImport,
				Name: "stale cmdguard major",
				Description: "importing a frozen cmdguard major blocks all fixes and sub-module features; migrate to the current " +
					"major",
				Cat:      CategoryUsage,
				Sev:      finding.SeverityError,
				ToolName: ToolName,
			},
			check: checkStaleMajorImport,
		},
		{
			meta: linter.RuleMeta{
				ID:   RulePanicOnConstructor,
				Name: "panic on constructor error",
				Description: "panicking on a cmdguard constructor error re-introduces the panic cmdguard removed by design; " +
					"return the error instead",
				Cat:      linter.CategoryCorrectness,
				Sev:      finding.SeverityError,
				ToolName: ToolName,
			},
			check: checkPanicOnConstructor,
		},
		{
			meta: linter.RuleMeta{
				ID:   RuleSetVersionRuntime,
				Name: "runtime SetVersion",
				Description: "cli.SetVersion mutates after construction; pass WithCLIVersion to NewCLI (and use the " +
					"VersionCommand helper) instead",
				Cat:      CategoryUsage,
				Sev:      finding.SeverityWarning,
				ToolName: ToolName,
			},
			check: checkSetVersionRuntime,
		},
		{
			meta: linter.RuleMeta{
				ID:   RuleDuplicateVersionOpts,
				Name: "duplicate version options",
				Description: "WithCLIVersion and WithFangOptions(fang.WithVersion(...)) in one NewCLI call pass duplicate fang " +
					"version options",
				Cat:      linter.CategoryCorrectness,
				Sev:      finding.SeverityError,
				ToolName: ToolName,
			},
			check: checkDuplicateVersionOpts,
		},
		{
			meta: linter.RuleMeta{
				ID:   RuleExecuteErrorReprint,
				Name: "execute error reprinted",
				Description: "the error returned by cli.Execute is already displayed by cmdguard; re-printing it double-reports " +
					"the failure",
				Cat:      CategoryUsage,
				Sev:      finding.SeverityWarning,
				ToolName: ToolName,
			},
			check: checkExecuteErrorReprint,
		},
	}
}

// uxBaselineRuleDefs enforce the v5 end-goal baseline (CG007-CG008): a CLI is
// only superb if every command is discoverable and the binary can identify its
// own build.
func uxBaselineRuleDefs() []ruleDef {
	return []ruleDef{
		{
			meta: linter.RuleMeta{
				ID:   RuleMissingDescription,
				Name: "missing short description",
				Description: "a command without WithShort renders as a blank line in --help: it is invisible in command " +
					"lists and fails WithStrictValidation",
				Cat:      CategoryUsage,
				Sev:      finding.SeverityWarning,
				ToolName: ToolName,
			},
			check: checkMissingShortDescription,
		},
		{
			meta: linter.RuleMeta{
				ID:          RuleMissingVersion,
				Name:        "missing CLI version",
				Description: "NewCLI without WithCLIVersion ships a binary that cannot identify its build or answer --version",
				Cat:         CategoryUsage,
				Sev:         finding.SeverityWarning,
				ToolName:    ToolName,
			},
			check: checkMissingCLIVersion,
		},
		{
			meta: linter.RuleMeta{
				ID:   RuleOutputBatteryNotAdopted,
				Name: "output battery not adopted",
				Description: "NewCLI without WithOutputFormat while a command handler hand-rolls output: no -o/--output " +
					"flag, none of the go-output formats, and no JSON error envelope",
				Cat:      CategoryUsage,
				Sev:      finding.SeverityWarning,
				ToolName: ToolName,
			},
			check: checkOutputBatteryNotAdopted,
		},
		{
			meta: linter.RuleMeta{
				ID:   RuleHandRolledOutput,
				Name: "hand-rolled command output",
				Description: "a command handler writes raw json/fmt/encoder output instead of rendering through the " +
					"output battery (OutputResult/OutputTable or go-output)",
				Cat:      CategoryUsage,
				Sev:      finding.SeverityWarning,
				ToolName: ToolName,
			},
			check: checkHandRolledOutput,
		},
	}
}

// AllRules returns every rule in table order. Filter with linter.FilterRules
// for --enable/--disable semantics.
//
// The values are plain RuleFuncs: coverage evidence cannot ride a RuleFunc
// value (the SDK's CoverageReporter lookup needs the addressable wrapper, the
// same reason OptIn rules stay coverage-silent), so registry runs that should
// report filesScanned must register via NewRegistry.
func AllRules() []linter.RuleFunc {
	defs := allRuleDefs()

	rules := make([]linter.RuleFunc, 0, len(defs))

	for _, def := range defs {
		rules = append(rules, ruleFor(def.meta, def.check).RuleFunc)
	}

	return rules
}

// NewRegistry builds a registry with every rule registered, stamped with the
// cmdguard-lint tool name. This is the entry point for the go-linter-sdk
// execution paths (Registry.Run, DetectorFromRegistry); rules are registered
// as addressable pointers so the SDK's CoverageReporter lookup succeeds and
// reports carry real filesScanned evidence.
func NewRegistry() *linter.Registry {
	registry := linter.NewRegistry(linter.WithToolName(ToolName))

	for _, def := range allRuleDefs() {
		registry.Register(ruleFor(def.meta, def.check))
	}

	return registry
}

// Detect runs every rule against dir in a single analysis pass and returns
// findings with in-source suppressions applied. This is the canonical fast
// path used by the provider package and the CLI; the per-rule registry path
// re-analyzes per rule but yields the same findings.
func Detect(ctx context.Context, dir string) ([]finding.Finding, error) {
	proj, err := analyze(ctx, dir)
	if err != nil {
		return nil, fmt.Errorf("cmdguard-lint: analyzing %s: %w", dir, err)
	}

	var findings []finding.Finding

	for _, def := range allRuleDefs() {
		findings = append(findings, def.check(proj, def.meta)...)
	}

	return applySuppressions(proj, findings), nil
}

// FilterByIDs applies --enable/--disable semantics to a finding set: findings
// from disabled rules are dropped; when enable is non-empty, only findings
// from enabled rules survive. Both take comma-separated rule IDs (spaces
// tolerated, empty segments ignored) — the same syntax as the CLI flags and
// the provider's enable/disable options, so all three surfaces stay uniform.
func FilterByIDs(findings []finding.Finding, enable, disable string) []finding.Finding {
	enabled := idSet(enable)
	disabled := idSet(disable)

	kept := make([]finding.Finding, 0, len(findings))

	for _, candidate := range findings {
		if disabled[string(candidate.Rule)] {
			continue
		}

		if len(enabled) > 0 && !enabled[string(candidate.Rule)] {
			continue
		}

		kept = append(kept, candidate)
	}

	return kept
}

// idSet splits a comma-separated rule-ID list into a set.
func idSet(value string) map[string]bool {
	set := map[string]bool{}

	for part := range strings.SplitSeq(value, ",") {
		if trimmed := strings.TrimSpace(part); trimmed != "" {
			set[trimmed] = true
		}
	}

	return set
}

// treeWalkingRule pairs a RuleFunc with the file count from its most recent
// scan, implementing the SDK's optional linter.CoverageReporter interface so
// registry reports carry real filesScanned evidence instead of a meaningless
// zero — fleet dashboards cannot otherwise tell "clean tree" from "scanned
// nothing". All rules share the analyze walker (walk.go), so scanned is the
// number of files that pass actually parsed: clean files included, generated
// and unparseable files excluded because they were deliberately not examined.
// SkippedModules stays nil: the walk descends every directory except
// vendor/testdata/hidden ones and tracks no nested go.mod roots.
//
// Coverage cannot ride a linter.RuleFunc value (see AllRules) — NewRegistry
// registers the addressable pointer so the SDK's CoverageReporter lookup
// succeeds.
type treeWalkingRule struct {
	linter.RuleFunc

	scanned int
}

// Coverage reports scan evidence for the most recent analyze pass: the parsed
// file count, and no skipped modules (the walker never stops at nested module
// roots).
func (r *treeWalkingRule) Coverage(_ context.Context, _ string) (int, []string) {
	return r.scanned, nil
}

// ruleFor wraps a check into a coverage-reporting rule with stable identity.
// Checks build findings via newFinding (not the rule variable) to avoid Go
// initialization cycles. The Run closure records the walked file count on the
// rule so Coverage can report it after Check.
func ruleFor(meta linter.RuleMeta, check func(*project, linter.RuleMeta) []finding.Finding) *treeWalkingRule {
	rule := new(treeWalkingRule)

	rule.Meta = meta
	rule.Run = func(ctx context.Context, dir string) ([]finding.Finding, error) {
		proj, err := analyze(ctx, dir)
		if err != nil {
			return nil, fmt.Errorf("cmdguard-lint: analyzing %s: %w", dir, err)
		}

		rule.scanned = len(proj.files)

		return applySuppressions(proj, check(proj, meta)), nil
	}

	return rule
}

// newFinding builds a finding builder pre-stamped with the rule's identity.
// Checks use this instead of the rule variable so package initialization
// stays acyclic.
func newFinding(meta linter.RuleMeta, message string, pos finding.Position) *finding.Builder {
	builder := finding.NewBuilder(finding.RuleName(meta.ID), meta.ToolName, message, meta.Sev, pos)

	if meta.Cat != "" {
		builder = builder.WithCategory(finding.Category(meta.Cat))
	}

	return builder
}

// pos builds a finding position for a node in a scanned file.
func (f *sourceFile) pos(node ast.Node) finding.Position {
	position := f.fset.Position(node.Pos())

	return finding.Pos(finding.FilePath(f.relPath), position.Line, position.Column)
}
