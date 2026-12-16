package testutil

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// fakeRunner stands in for a cmdguard CLI without importing it — the same
// structural seam every consumer uses.
type fakeRunner struct {
	behavior string
	code     int
}

func (r fakeRunner) ExecuteWithArgsToExit(_ context.Context, args []string, exit func(int)) error {
	if len(args) > 0 && args[0] == "ok" {
		return nil
	}

	switch r.behavior {
	case "success":
		return nil
	case "no-hook":
		return errors.New("failed without reporting a code")
	default:
		exit(r.code)

		return errors.New("command failed")
	}
}

// fakeMapper models v5.ExitCode's shape: 0 for nil, 1 for a plain failure.
func fakeMapper(err error) int {
	if err == nil {
		return 0
	}

	return 1
}

//nolint:tparallel // the harness runs CLI instances sequentially: Execute is not concurrent-safe
func TestAssertExitMatrix(t *testing.T) {
	t.Parallel()

	AssertExitMatrix(t, fakeRunner{behavior: "success", code: 0}, fakeMapper, []ExitCase{
		{Name: "success", Args: []string{"ok"}, WantCode: 0, WantErrIs: nil},
	})

	AssertExitMatrix(t, fakeRunner{behavior: "failure", code: 1}, fakeMapper, []ExitCase{
		{Name: "failure maps to 1", Args: []string{"fail"}, WantCode: 1, WantErrIs: nil},
	})

	AssertNonZeroExit(t, fakeMapper, errors.New("boom"))
}

func TestAssertExitMatrixGolden(t *testing.T) {
	t.Parallel()

	cases := []ExitCase{
		{Name: "success", Args: []string{"ok"}, WantCode: 0, WantErrIs: nil},
		{Name: "failure", Args: []string{"fail"}, WantCode: 1, WantErrIs: nil},
	}

	goldenPath := filepath.Join(t.TempDir(), "exit_codes.json")

	observations := []ExitObservation{
		{Name: "success", Code: 0, ErrorExitCode: 0, Err: ""},
		{Name: "failure", Code: 1, ErrorExitCode: 1, Err: "command failed"},
	}

	golden, err := marshalExitObservations(observations)
	if err != nil {
		t.Fatalf("marshalExitObservations: %v", err)
	}

	if writeErr := os.WriteFile(goldenPath, golden, 0o600); writeErr != nil {
		t.Fatalf("writing golden: %v", writeErr)
	}

	AssertExitMatrixGolden(t, fakeRunner{behavior: "failure", code: 1}, fakeMapper, cases, goldenPath)
}

// TestAssertExitMatrixSelfTest proves the harness can fail: a deliberately
// wrong expectation must make the child test binary exit non-zero with the
// observed/wanted pair in its output. A harness that cannot fail is decoration.
func TestAssertExitMatrixSelfTest(t *testing.T) {
	t.Parallel()

	if label := os.Getenv("CMDGUARD_EXIT_HARNESS_TEST"); label != "" {
		runExitHarnessFailureCase(t, label)

		return
	}

	cases := []struct {
		label  string
		expect string
	}{
		{"wrong_want", "exit hook got 1, want 42"},
		{"missing_hook", "called the exit hook 0 time(s)"},
	}

	for _, tc := range cases {
		t.Run(tc.label, func(t *testing.T) {
			t.Parallel()

			cmd := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^TestAssertExitMatrixSelfTest$")
			cmd.Env = append(os.Environ(), "CMDGUARD_EXIT_HARNESS_TEST="+tc.label)

			var out strings.Builder
			cmd.Stdout = &out
			cmd.Stderr = &out

			err := cmd.Run()
			if err == nil {
				t.Fatalf("expected the harness to fail for %s, but the subprocess passed", tc.label)
			}

			if !strings.Contains(out.String(), tc.expect) {
				t.Errorf("case %s: expected %q in output, got:\n%s", tc.label, tc.expect, out.String())
			}
		})
	}
}

func runExitHarnessFailureCase(t *testing.T, label string) {
	t.Helper()

	switch label {
	case "wrong_want":
		AssertExitMatrix(t, fakeRunner{behavior: "failure", code: 1}, fakeMapper, []ExitCase{
			{Name: "wrong want", Args: []string{"fail"}, WantCode: 42, WantErrIs: nil},
		})
	case "missing_hook":
		AssertExitMatrix(t, fakeRunner{behavior: "no-hook", code: 0}, fakeMapper, []ExitCase{
			{Name: "missing hook", Args: []string{"fail"}, WantCode: 1, WantErrIs: nil},
		})
	default:
		t.Fatalf("unknown label: %s", label)
	}
}
