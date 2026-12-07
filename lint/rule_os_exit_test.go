//nolint:lll // inline Go fixtures are single-line strings by design
package lint

import (
	"testing"
)

func TestRuleOsExitLiteralPositive(t *testing.T) {
	t.Parallel()

	findings := detectOn(t, map[string]string{
		"guard.go": "package cmd\n\nimport v5 \"github.com/larsartmann/cmdguard/v5/pkg/cmdguard/v5\"\n\nvar _ = v5.NoFlags{}\n",
		"main.go": `package main

import (
	"os"
)

func main() {
	if len(os.Args) == 0 {
		os.Exit(2)
	}
}
`,
	})

	assertFinding(t, findings, RuleOsExitLiteral, "main.go", 9)
}

func TestRuleOsExitLiteralNegative(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		files map[string]string
	}{
		{
			name: "os.Exit(0) is an explicit success",
			files: map[string]string{
				"guard.go": "package cmd\n\nimport v5 \"github.com/larsartmann/cmdguard/v5/pkg/cmdguard/v5\"\n\nvar _ = v5.NoFlags{}\n",
				"main.go": `package main

import "os"

func main() {
	os.Exit(0)
}
`,
			},
		},
		{
			name: "a computed code is not a literal",
			files: map[string]string{
				"guard.go": "package cmd\n\nimport v5 \"github.com/larsartmann/cmdguard/v5/pkg/cmdguard/v5\"\n\nvar _ = v5.NoFlags{}\n",
				"main.go": `package main

import "os"

func main() {
	code := 2
	os.Exit(code)
}
`,
			},
		},
		{
			name: "the seam passes os.Exit as a value, never calls it with a literal",
			files: map[string]string{
				"guard.go": "package cmd\n\nimport v5 \"github.com/larsartmann/cmdguard/v5/pkg/cmdguard/v5\"\n\nvar _ = v5.NoFlags{}\n",
				"main.go": `package main

import (
	"context"
	"os"

	v5 "github.com/larsartmann/cmdguard/v5/pkg/cmdguard/v5"
)

func main() {
	var cli v5.CLI[struct{}]
	_ = cli.ExecuteWithArgsToExit(context.Background(), os.Args[1:], os.Exit)
}
`,
			},
		},
		{
			name: "a project without cmdguard is out of scope",
			files: map[string]string{
				"main.go": `package main

import "os"

func main() {
	os.Exit(3)
}
`,
			},
		},
		{
			name: "test files may exit a re-exec child",
			files: map[string]string{
				"guard.go": "package cmd\n\nimport v5 \"github.com/larsartmann/cmdguard/v5/pkg/cmdguard/v5\"\n\nvar _ = v5.NoFlags{}\n",
				"main_test.go": `package main

import (
	"os"
	"testing"
)

func TestChild(t *testing.T) {
	os.Exit(2)
}
`,
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			findings := detectOn(t, tc.files)
			for _, f := range findings {
				if string(f.Rule) == RuleOsExitLiteral {
					t.Errorf("unexpected CG010 finding at %s:%d: %s", f.Position.File, f.Position.Line, f.Message)
				}
			}
		})
	}
}

func TestRuleOsExitLiteralSuppression(t *testing.T) {
	t.Parallel()

	findings := detectOn(t, map[string]string{
		"guard.go": "package cmd\n\nimport v5 \"github.com/larsartmann/cmdguard/v5/pkg/cmdguard/v5\"\n\nvar _ = v5.NoFlags{}\n",
		"main.go": `package main

import "os"

func main() {
	os.Exit(2) //cmdguard-lint:ignore CG010 fixture deliberately exits a child process
}
`,
	})

	for _, f := range findings {
		if string(f.Rule) == RuleOsExitLiteral {
			t.Errorf("suppressed finding still reported at %s:%d", f.Position.File, f.Position.Line)
		}
	}
}
