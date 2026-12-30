//nolint:lll // inline Go fixtures are single-line strings by design
package lint

import (
	"context"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/larsartmann/go-finding"
	linter "github.com/larsartmann/go-linter-sdk"
)

// detectOn runs the full Detect pass over a fixture tree.
func detectOn(t *testing.T, files map[string]string) []finding.Finding {
	t.Helper()

	return detectOnDir(t, writeTree(t, files))
}

func detectOnDir(t *testing.T, dir string) []finding.Finding {
	t.Helper()

	findings, err := Detect(context.Background(), dir)
	if err != nil {
		t.Fatalf("Detect: %v", err)
	}

	return findings
}

// assertFinding verifies that a finding with the given rule exists at the
// expected file and line.
func assertFinding(t *testing.T, findings []finding.Finding, rule, file string, line int) {
	t.Helper()

	for _, f := range findings {
		if string(f.Rule) == rule && string(f.Position.File) == file && f.Position.Line == line {
			return
		}
	}

	t.Errorf("expected %s finding at %s:%d, got %v", rule, file, line, summarize(findings))
}

func summarize(findings []finding.Finding) string {
	parts := make([]string, 0, len(findings))

	for _, f := range findings {
		parts = append(parts, string(f.Rule)+"@"+string(f.Position.File)+":"+strconv.Itoa(f.Position.Line))
	}

	return "[" + strings.Join(parts, ", ") + "]"
}

func TestRuleExecuteBypassPositive(t *testing.T) {
	t.Parallel()

	// The exact timesheets shape: CLI dismantled via RootCommand, handed to
	// raw fang.Execute, in a project that imports cmdguard (other file).
	findings := detectOn(t, map[string]string{
		"guard.go": "package cmd\n\nimport cmdguard \"github.com/larsartmann/cmdguard/v5/pkg/cmdguard/v5\"\n\nvar _ = cmdguard.NoFlags{}\n",
		"main.go": `package main

import (
	"context"
	"io"

	"charm.land/fang/v2"
)

func main() {
	ctx := context.Background()
	cli := newCLI()
	err := fang.Execute(ctx, cli.RootCommand(),
		fang.WithErrorHandler(func(_ io.Writer, _ error) {}))
	_ = err
}
`,
	})

	assertFinding(t, findings, RuleExecuteBypass, "main.go", 13)
}

func TestRuleExecuteBypassPositiveViaVariable(t *testing.T) {
	t.Parallel()

	findings := detectOn(t, map[string]string{
		"a.go": "package a\n\nimport \"github.com/larsartmann/cmdguard/v5/pkg/cmdguard/v5\"\n\nvar _ = v5.NoFlags{}\n",
		"main.go": `package main

import (
	"charm.land/fang/v2"
)

func main() {
	cli := newCLI()
	root := cli.RootCommand()
	_ = fang.Execute(nil, root)
}
`,
	})

	assertFinding(t, findings, RuleExecuteBypass, "main.go", 10)
}

func TestRuleExecuteBypassNegative(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		files map[string]string
	}{
		{
			name: "cli.Execute is the blessed path",
			files: map[string]string{
				"main.go": `package main

import (
	"context"

	"charm.land/fang/v2"
	v5 "github.com/larsartmann/cmdguard/v5/pkg/cmdguard/v5"
)

func main() {
	ctx := context.Background()
	cli, _ := v5.NewCLI("app", "app", struct{}{})
	_ = fang.Execute(ctx, nil) // fang without RootCommand: other runner use
	_ = cli.Execute(ctx)
}
`,
			},
		},
		{
			name: "no cmdguard anywhere silences the rule",
			files: map[string]string{
				"main.go": `package main

import "charm.land/fang/v2"

type fakeCLI struct{}

func (fakeCLI) RootCommand() *fakeCmd { return nil }

type fakeCmd struct{}

func main() {
	cli := fakeCLI{}
	_ = fang.Execute(nil, cli.RootCommand())
}
`,
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			for _, f := range detectOn(t, test.files) {
				if string(f.Rule) == RuleExecuteBypass {
					t.Errorf("unexpected %s finding at %s:%d", RuleExecuteBypass, f.Position.File, f.Position.Line)
				}
			}
		})
	}
}

func TestRuleStaleMajorImportPositive(t *testing.T) {
	t.Parallel()

	findings := detectOn(t, map[string]string{
		"cmd.go": "package cmd\n\nimport cmdguard \"github.com/larsartmann/cmdguard/v3/pkg/cmdguard/v3\"\n\nvar _ = cmdguard.NoFlags{}\n",
	})

	assertFinding(t, findings, RuleStaleMajorImport, "cmd.go", 3)
}

func TestRuleStaleMajorImportNegative(t *testing.T) {
	t.Parallel()

	findings := detectOn(t, map[string]string{
		"cmd.go": "package cmd\n\nimport v4 \"github.com/larsartmann/cmdguard/v5/pkg/cmdguard/v5\"\n\nvar _ = v5.NoFlags{}\n",
		"sub.go": "package cmd\n\nimport \"github.com/larsartmann/cmdguard/spinner\"\n\nvar _ = spinner.Spin\n",
	})

	for _, f := range findings {
		if string(f.Rule) == RuleStaleMajorImport {
			t.Errorf("unexpected %s finding at %s:%d", RuleStaleMajorImport, f.Position.File, f.Position.Line)
		}
	}
}

func TestRulePanicOnConstructorPositive(t *testing.T) {
	t.Parallel()

	findings := detectOn(t, map[string]string{
		"helpers.go": `package cmd

import (
	"fmt"

	cmdguard "github.com/larsartmann/cmdguard/v5/pkg/cmdguard/v5"
)

func mustNewCommand(use string) cmdguard.Command[struct{}, struct{}] {
	cmd, err := cmdguard.NewCommand(use, struct{}{}, nil)
	if err != nil {
		panic(fmt.Sprintf("mustNewCommand(%q): %v", use, err))
	}

	return cmd
}
`,
	})

	assertFinding(t, findings, RulePanicOnConstructor, "helpers.go", 12)
}

func TestRulePanicOnConstructorPositiveAddCommand(t *testing.T) {
	t.Parallel()

	findings := detectOn(t, map[string]string{
		"reg.go": `package cmd

import (
	v5 "github.com/larsartmann/cmdguard/v5/pkg/cmdguard/v5"
)

func register(cli *v5.CLI[struct{}], cmd v5.Command[struct{}, struct{}]) {
	if err := v5.AddCommand(cli, cmd); err != nil {
		panic(err)
	}
}
`,
	})

	assertFinding(t, findings, RulePanicOnConstructor, "reg.go", 9)
}

func TestRulePanicOnConstructorNegative(t *testing.T) {
	t.Parallel()

	findings := detectOn(t, map[string]string{
		"ok.go": `package cmd

import (
	"fmt"

	v5 "github.com/larsartmann/cmdguard/v5/pkg/cmdguard/v5"
)

// Errors are returned, not panicked on.
func newCommand(use string) (v5.Command[struct{}, struct{}], error) {
	cmd, err := v5.NewCommand(use, struct{}{}, nil)
	if err != nil {
		return cmd, fmt.Errorf("building %q: %w", use, err)
	}

	return cmd, nil
}

// Panic on an unrelated error stays unflagged.
func other(path string) {
	if _, err := osStat(path); err != nil {
		panic(err)
	}
}
`,
	})

	for _, f := range findings {
		if string(f.Rule) == RulePanicOnConstructor {
			t.Errorf("unexpected %s finding at %s:%d", RulePanicOnConstructor, f.Position.File, f.Position.Line)
		}
	}
}

func TestRuleSetVersionPositive(t *testing.T) {
	t.Parallel()

	findings := detectOn(t, map[string]string{
		"guard.go": `package cmd

import (
	v5 "github.com/larsartmann/cmdguard/v5/pkg/cmdguard/v5"
)

func setup() {
	cli, err := v5.NewCLI("app", "app", struct{}{})
	if err != nil {
		return
	}

	cli.SetVersion("1.2.3")
}
`,
	})

	assertFinding(t, findings, RuleSetVersionRuntime, "guard.go", 13)
}

func TestRuleSetVersionNegativeUnrelatedReceiver(t *testing.T) {
	t.Parallel()

	findings := detectOn(t, map[string]string{
		"other.go": `package other

type thing struct{}

func (thing) SetVersion(v string) {}

func setup() {
	t := thing{}
	t.SetVersion("1.0.0")
}
`,
	})

	for _, f := range findings {
		if string(f.Rule) == RuleSetVersionRuntime {
			t.Errorf("unexpected %s finding at %s:%d", RuleSetVersionRuntime, f.Position.File, f.Position.Line)
		}
	}
}

func TestRuleDuplicateVersionOptsPositive(t *testing.T) {
	t.Parallel()

	findings := detectOn(t, map[string]string{
		"main.go": `package main

import (
	"charm.land/fang/v2"
	v5 "github.com/larsartmann/cmdguard/v5/pkg/cmdguard/v5"
)

func build() {
	_, _ = v5.NewCLI("app", "app", struct{}{},
		v5.WithCLIVersion("1.2.3"),
		v5.WithFangOptions(fang.WithVersion("1.2.3")),
	)
}
`,
	})

	assertFinding(t, findings, RuleDuplicateVersionOpts, "main.go", 9)
}

func TestRuleDuplicateVersionOptsNegative(t *testing.T) {
	t.Parallel()

	findings := detectOn(t, map[string]string{
		"main.go": `package main

import (
	"charm.land/fang/v2"
	v5 "github.com/larsartmann/cmdguard/v5/pkg/cmdguard/v5"
)

func build() {
	_, _ = v5.NewCLI("app", "app", struct{}{},
		v5.WithCLIVersion("1.2.3"),
		v5.WithFangOptions(fang.WithColors()),
	)
}
`,
	})

	for _, f := range findings {
		if string(f.Rule) == RuleDuplicateVersionOpts {
			t.Errorf("unexpected %s finding at %s:%d", RuleDuplicateVersionOpts, f.Position.File, f.Position.Line)
		}
	}
}

func TestRuleExecuteErrorReprintPositive(t *testing.T) {
	t.Parallel()

	findings := detectOn(t, map[string]string{
		"main.go": `package main

import (
	"context"
	"fmt"

	v5 "github.com/larsartmann/cmdguard/v5/pkg/cmdguard/v5"
)

func main() {
	ctx := context.Background()
	cli, _ := v5.NewCLI("app", "app", struct{}{})
	if err := cli.Execute(ctx); err != nil {
		fmt.Println(err)
	}
}
`,
	})

	assertFinding(t, findings, RuleExecuteErrorReprint, "main.go", 14)
}

func TestRuleExecuteErrorReprintNegative(t *testing.T) {
	t.Parallel()

	// fmt.Errorf wrapping is the supported exit-code mapping path; fang
	// errors are not cmdguard Execute errors.
	findings := detectOn(t, map[string]string{
		"main.go": `package main

import (
	"context"
	"fmt"

	"charm.land/fang/v2"
	v5 "github.com/larsartmann/cmdguard/v5/pkg/cmdguard/v5"
)

func main() {
	ctx := context.Background()
	cli, _ := v5.NewCLI("app", "app", struct{}{})
	if err := cli.Execute(ctx); err != nil {
		wrapped := fmt.Errorf("run failed: %w", err)
		_ = wrapped
	}

	if fangErr := fangHelp(); fangErr != nil {
		fmt.Println(fangErr)
	}
}

func fangHelp() error { return nil }

var _ = fang.Version
`,
	})

	for _, f := range findings {
		if string(f.Rule) == RuleExecuteErrorReprint {
			t.Errorf("unexpected %s finding at %s:%d", RuleExecuteErrorReprint, f.Position.File, f.Position.Line)
		}
	}
}

func TestDetectRunsAllRulesWithUniqueIDs(t *testing.T) {
	t.Parallel()

	all := AllRules()

	want := []string{
		RuleExecuteBypass,
		RuleStaleMajorImport,
		RulePanicOnConstructor,
		RuleSetVersionRuntime,
		RuleDuplicateVersionOpts,
		RuleExecuteErrorReprint,
		RuleMissingDescription,
		RuleMissingVersion,
		RuleOsExitLiteral,
		RuleOutputBatteryNotAdopted,
		RuleHandRolledOutput,
	}

	if len(all) != len(want) {
		t.Fatalf("expected %d rules, got %d", len(want), len(all))
	}

	ids := make([]string, 0, len(all))

	for _, rule := range all {
		ids = append(ids, rule.Meta.ID)

		if rule.Meta.ToolName != ToolName {
			t.Errorf("rule %s: tool name %q, want %q", rule.Meta.ID, rule.Meta.ToolName, ToolName)
		}

		if rule.Meta.Sev == "" {
			t.Errorf("rule %s: severity must be set", rule.Meta.ID)
		}
	}

	slices.Sort(ids)
	slices.Sort(want)

	if !slices.Equal(ids, want) {
		t.Fatalf("rule IDs = %v, want %v", ids, want)
	}

	for i := 1; i < len(ids); i++ {
		if ids[i] == ids[i-1] {
			t.Errorf("duplicate rule ID %s", ids[i])
		}
	}
}

func TestRegistryRunsRulesAndMatchesDetect(t *testing.T) {
	t.Parallel()

	dir := writeTree(t, map[string]string{
		"stale.go": "package x\n\nimport \"github.com/larsartmann/cmdguard/v3/pkg/cmdguard/v3\"\n\nvar _ = v3.NoFlags{}\n",
	})

	viaRegistry, err := NewRegistry().Run(context.Background(), dir)
	if err != nil {
		t.Fatalf("registry run: %v", err)
	}

	viaDetect := detectOnDir(t, dir)

	if viaRegistry.Len() != len(viaDetect) {
		t.Errorf("registry findings %d != Detect findings %d", viaRegistry.Len(), len(viaDetect))
	}
}

func TestRegistryCoverageReportsWalkedFiles(t *testing.T) {
	t.Parallel()

	// Three parseable files (one clean), plus a generated file, an
	// unparseable file, and a non-Go file that must not count: Coverage
	// reports what the walk actually examined, not what it touched.
	dir := writeTree(t, map[string]string{
		"one.go":       "package one\n",
		"two.go":       "package two\n\nvar _ = 1\n",
		"sub/three.go": "package sub\n",
		"gen.go":       "// Code generated by tool. DO NOT EDIT.\npackage gen\n",
		"broken.go":    "package broken\n\nfunc {",
		"notes.txt":    "not go\n",
	})

	registry := NewRegistry()
	rules := registry.All()

	// Before any Check the evidence is zero — legal for a tree not yet
	// scanned, and the sentinel the SDK replaces with real counts.
	for _, rule := range rules {
		cov, ok := rule.(linter.CoverageReporter)
		if !ok {
			t.Fatalf("rule %s does not implement linter.CoverageReporter", rule.ID())
		}

		if files, skipped := cov.Coverage(context.Background(), dir); files != 0 || skipped != nil {
			t.Errorf("pre-Check coverage of %s = (%d, %v), want (0, nil)", rule.ID(), files, skipped)
		}
	}

	report, err := registry.Run(context.Background(), dir)
	if err != nil {
		t.Fatalf("registry run: %v", err)
	}

	// Every rule rides the same analyze walker, so each reports the same
	// parsed-file count; the SDK accumulates the per-rule evidence into the
	// report summary.
	for _, rule := range rules {
		cov := rule.(linter.CoverageReporter)

		files, skipped := cov.Coverage(context.Background(), dir)
		if files != 3 {
			t.Errorf(
				"coverage of %s = %d files, want 3 (one.go, two.go, sub/three.go; the generated and broken files were not examined)",
				rule.ID(),
				files,
			)
		}

		if skipped != nil {
			t.Errorf(
				"skipped modules of %s = %v, want nil (the walker tracks no nested go.mod roots)",
				rule.ID(),
				skipped,
			)
		}
	}

	if want := 3 * len(rules); report.Summary.FilesScanned != want {
		t.Errorf(
			"summary filesScanned = %d, want %d (%d rules x 3 files)",
			report.Summary.FilesScanned,
			want,
			len(rules),
		)
	}
}

func TestBuild(t *testing.T) {
	cli, err := v5.NewCLI("app", "App", Config{}, v5.WithCLIVersion("1.0.0"))
	if err != nil {
		t.Fatal(err)
	}

	cmd, err := v5.NewCommand("run", v5.NoFlags{},
		func(ctx context.Context, cfg *Config, _ v5.NoFlags) error {
			return json.MarshalWrite(nil, cfg)
		},
		v5.WithShort("Run"),
	)
	_, _ = cli, cmd, err
}
`,
			},
		},
		{
			name: "methods and struct-field writers are untraced",
			files: map[string]string{
				"main.go": `package main

import (
	"bytes"
	"context"

	v5 "github.com/larsartmann/cmdguard/v5/pkg/cmdguard/v5"
)

type Config struct{}

type renderer struct {
	buf bytes.Buffer
}

func (r *renderer) write(s string) {
	r.buf.WriteString(s)
}

func build() error {
	cli, err := v5.NewCLI("app", "App", Config{}, v5.WithCLIVersion("1.0.0"))
	if err != nil {
		return err
	}

	cmd, err := v5.NewCommand("run", v5.NoFlags{},
		func(ctx context.Context, cfg *Config, _ v5.NoFlags) error {
			r := &renderer{}
			r.write("method writes are untraced")
			return nil
		},
		v5.WithShort("Run"),
	)
	_, _ = cli, cmd, err

	return nil
}
`,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			findings := detectOn(t, tt.files)

			if hasRuleInFile(findings, RuleHandRolledOutput, anyFileOf(tt.files)) {
				t.Fatalf("unexpected %s: %v", RuleHandRolledOutput, summarize(findings))
			}

			if hasRuleInFile(findings, RuleOutputBatteryNotAdopted, anyFileOf(tt.files)) {
				t.Fatalf("unexpected %s: %v", RuleOutputBatteryNotAdopted, summarize(findings))
			}
		})
	}
}

// anyFileOf returns one file name from the fixture map.
func anyFileOf(files map[string]string) string {
	for name := range files {
		return name
	}

	return ""
}
