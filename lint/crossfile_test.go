package lint

import (
	"slices"
	"testing"
)

// crossFileFixtures returns the two-file package used by the cross-file
// tests: setup.go owns the package-level CLI construction, use.go owns the
// misuse that only the directory-group name tracing can connect.
func crossFileFixtures(useGo string) map[string]string {
	return map[string]string{
		"setup.go": `package app

import (
	"context"

	v5 "github.com/larsartmann/cmdguard/v5/pkg/cmdguard/v5"
)

var cli, setupErr = v5.NewCLI("app", "App", cfg{})

type cfg struct{}

func background() context.Context { return context.Background() }
`,
		"use.go": useGo,
	}
}

func TestCrossFileTracing(t *testing.T) {
	t.Parallel()

	t.Run("CG004 constructor in one file, SetVersion in another", func(t *testing.T) {
		t.Parallel()

		findings := detectOn(t, crossFileFixtures(`package app

func patchVersion() {
	cli.SetVersion("2.0.0")
}
`))

		if got := ruleIDsOf(t, findings); !containsRule(got, "CG004") {
			t.Errorf("rules=%v, want CG004 (package-level cli var + cross-file SetVersion)", got)
		}
	})

	t.Run("CG006 package-level Execute error printed in another file", func(t *testing.T) {
		t.Parallel()

		findings := detectOn(t, map[string]string{
			"setup.go": `package app

import (
	"context"

	v5 "github.com/larsartmann/cmdguard/v5/pkg/cmdguard/v5"
)

var cli, setupErr = v5.NewCLI("app", "App", cfg{})

type cfg struct{}

func background() context.Context { return context.Background() }

var execErr = cli.Execute(background())
`,
			"use.go": `package app

import "fmt"

func report() {
	fmt.Println(execErr)
}
`,
		})

		if got := ruleIDsOf(t, findings); !containsRule(got, "CG006") {
			t.Errorf("rules=%v, want CG006 (package-level execErr + cross-file Println)", got)
		}
	})

	t.Run("CG003 package-level constructor error panicked in another file", func(t *testing.T) {
		t.Parallel()

		findings := detectOn(t, crossFileFixtures(`package app

func mustApp() {
	if setupErr != nil {
		panic(setupErr)
	}
}
`))

		if got := ruleIDsOf(t, findings); !containsRule(got, "CG003") {
			t.Errorf("rules=%v, want CG003 (package-level setupErr + cross-file panic)", got)
		}
	})

	t.Run("function-local names do not leak across files", func(t *testing.T) {
		t.Parallel()

		findings := detectOn(t, map[string]string{
			"setup.go": `package app

import v5 "github.com/larsartmann/cmdguard/v5/pkg/cmdguard/v5"

func build() {
	cli, err := v5.NewCLI("app", "App", cfg{})
	_, _ = cli, err
}

type cfg struct{}
`,
			"other.go": `package app

type ownCLI struct{}

func (ownCLI) SetVersion(string) {}

func unrelated(msg string) {
	var cli ownCLI
	cli.SetVersion(msg)
}
`,
		})

		if got := ruleIDsOf(t, findings); containsRule(got, "CG004") {
			t.Errorf("rules=%v, function-local cli from setup.go must not leak into other.go", got)
		}
	})

	t.Run("test and prod files do not merge", func(t *testing.T) {
		t.Parallel()

		findings := detectOn(t, map[string]string{
			"setup.go": `package app

import v5 "github.com/larsartmann/cmdguard/v5/pkg/cmdguard/v5"

var cli, _ = v5.NewCLI("app", "App", cfg{})

type cfg struct{}
`,
			"setup_test.go": `package app

type fakeCLI struct{}

func (fakeCLI) SetVersion(string) {}

func testPatch() {
	var cli fakeCLI
	cli.SetVersion("test")
}
`,
		})

		if got := ruleIDsOf(t, findings); containsRule(got, "CG004") {
			t.Errorf("rules=%v, prod cliVars must not merge into the test package namespace", got)
		}
	})
}

// TestCrossFileTracingKnownBlindSpots pins the README "Known limitations"
// blind spots: these fixtures are exactly the untraced forms the README
// documents, so a future improvement in cross-file name tracing flips these
// assertions consciously (and update the README) instead of silently
// changing behavior.
func TestCrossFileTracingKnownBlindSpots(t *testing.T) {
	t.Parallel()

	t.Run("assigned, not declared: CG004 is blind in the other file", func(t *testing.T) {
		t.Parallel()

		findings := detectOn(t, map[string]string{
			"setup.go": `package app

import v5 "github.com/larsartmann/cmdguard/v5/pkg/cmdguard/v5"

var cli *v5.CLI[cfg]

type cfg struct{}

func init() {
	cli, _ = v5.NewCLI("app", "App", cfg{})
}
`,
			"use.go": `package app

func patchVersion() {
	cli.SetVersion("2.0.0")
}
`,
		})

		if got := ruleIDsOf(t, findings); containsRule(got, "CG004") {
			t.Errorf("rules=%v, README Known limitations says CG004 is blind for an assigned-not-declared CLI var", got)
		}
	})

	t.Run("wrapped constructor: CG004 is blind everywhere", func(t *testing.T) {
		t.Parallel()

		findings := detectOn(t, map[string]string{
			"setup.go": `package app

import v5 "github.com/larsartmann/cmdguard/v5/pkg/cmdguard/v5"

var cli = mustCLI()

type cfg struct{}

func mustCLI() *v5.CLI[cfg] { return nil }
`,
			"use.go": `package app

func patchVersion() {
	cli.SetVersion("2.0.0")
}
`,
		})

		if got := ruleIDsOf(t, findings); containsRule(got, "CG004") {
			t.Errorf("rules=%v, README Known limitations says CG004 is blind everywhere for a wrapped-constructor CLI var", got)
		}
	})

	t.Run("dot import, package-level constructor: CG004 and CG003 are both blind in other files", func(t *testing.T) {
		t.Parallel()

		findings := detectOn(t, map[string]string{
			"setup.go": `package app

import . "github.com/larsartmann/cmdguard/v5/pkg/cmdguard/v5"

var cli, err = NewCLI("app", "App", cfg{})

type cfg struct{}

func failFast() {
	if err != nil {
		panic(err)
	}
}
`,
			"use.go": `package app

import . "github.com/larsartmann/cmdguard/v5/pkg/cmdguard/v5"

func patchVersion() {
	cli.SetVersion("2.0.0")
}
`,
		})

		if got := ruleIDsOf(t, findings); containsRule(got, "CG004") || containsRule(got, "CG003") {
			t.Errorf("rules=%v, README Known limitations: a package-level bare NewCLI(...) under a dot import is untraced in the package's other files", got)
		}
	})

	t.Run("dot import, same function: CG003 still reports", func(t *testing.T) {
		t.Parallel()

		findings := detectOn(t, map[string]string{
			"main.go": `package app

import . "github.com/larsartmann/cmdguard/v5/pkg/cmdguard/v5"

type cfg struct{}

func run() {
	cli, err := NewCLI("app", "App", cfg{})
	if err != nil {
		panic(err)
	}
	cli.SetVersion("2.0.0")
}
`,
		})

		if got := ruleIDsOf(t, findings); !containsRule(got, "CG003") {
			t.Errorf("rules=%v, README Known limitations: CG003 still fires inside the function that calls the bare NewCLI(...) under a dot import", got)
		}
	})
}

func containsRule(values []string, want string) bool {
	return slices.Contains(values, want)
}
