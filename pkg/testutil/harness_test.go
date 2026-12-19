package testutil_test

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/larsartmann/cmdguard/v5/pkg/testutil"
)

// failCaseEnv names the failure a re-executed child triggers through the root
// import path; updateGoldenEnv names the exit-matrix golden a child rewrites
// under -update-golden. The flag is process-wide, so the update path runs in
// a child test binary instead of being flipped under parallel tests.
const (
	failCaseEnv     = "CMDGUARD_ROOT_TESTUTIL_FAIL_CASE"
	updateGoldenEnv = "CMDGUARD_ROOT_TESTUTIL_UPDATE_EXIT_GOLDEN"
)

func init() { //nolint:gochecknoinits // the convention flag must be registered before testing's flag.Parse
	testutil.RegisterUpdateGoldensFlag()
}

// stubDescriber stands in for a CLI[T] whose contract the harness pins — the
// core/testutil fixture, reached through the root import path.
type stubDescriber struct {
	contract string
	err      error
}

var _ testutil.DescribeDescriber = stubDescriber{}

func (d stubDescriber) WriteDescription(w io.Writer) error {
	if d.err != nil {
		return d.err
	}

	_, err := io.WriteString(w, d.contract)

	return err
}

// fakeRunner stands in for a cmdguard CLI without importing it — the same
// structural seam every consumer uses.
type fakeRunner struct {
	behavior string
	code     int
}

var _ testutil.ExitRunner = fakeRunner{}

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

var _ testutil.ExitMapper = fakeMapper

// exitMatrixRows is the two-row matrix the exit tests pin.
func exitMatrixRows() []testutil.ExitCase {
	return []testutil.ExitCase{
		{Name: "success", Args: []string{"ok"}, WantCode: 0},
		{Name: "failure", Args: []string{"fail"}, WantCode: 1},
	}
}

// assertFinding checks the result of a Verify* core: nil when nothing is
// expected, otherwise the sentinel identity (when given) and every substring
// of the report.
func assertFinding(t *testing.T, err, want error, wantSubstrings ...string) {
	t.Helper()

	if want == nil && len(wantSubstrings) == 0 {
		if err != nil {
			t.Fatalf("got error %v, want nil", err)
		}

		return
	}

	if err == nil {
		t.Fatal("got nil, want a finding")
	}

	if want != nil && !errors.Is(err, want) {
		t.Errorf("error %v does not match %v", err, want)
	}

	for _, substring := range wantSubstrings {
		if !strings.Contains(err.Error(), substring) {
			t.Errorf("error %q does not contain %q", err.Error(), substring)
		}
	}
}

// writeGoldenFile materializes golden content at a fresh temp path.
func writeGoldenFile(t *testing.T, name, content string) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), name)

	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("writing golden: %v", err)
	}

	return path
}

// writeFixtureTree materializes files (base name -> content) under dir.
func writeFixtureTree(t *testing.T, dir string, files map[string]string) {
	t.Helper()

	for name, content := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
			t.Fatalf("writing %s: %v", name, err)
		}
	}
}

// runUpdateChild re-executes this test binary with -update-golden and the
// golden path in the environment, so the process-wide flag is honored for
// real without touching it in this process.
func runUpdateChild(t *testing.T, goldenPath string) {
	t.Helper()

	cmd := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^"+t.Name()+"$", "-update-golden")
	cmd.Env = append(os.Environ(), updateGoldenEnv+"="+goldenPath)

	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("update-golden child failed: %v\n%s", err, out)
	}
}

// TestAssertionHelpers exercises every assertion helper through the root
// import path with inputs that must pass: the variable aliases and the
// generic wrappers are both wired to the real core functions.
func TestAssertionHelpers(t *testing.T) {
	t.Parallel()

	boom := errors.New("boom")

	tests := []struct {
		name string
		run  func(t *testing.T)
	}{
		{"AssertEqual", func(t *testing.T) { testutil.AssertEqual(t, 1, 1) }},
		{"AssertEqualf", func(t *testing.T) { testutil.AssertEqualf(t, "a", "a", "ctx %d", 1) }},
		{"AssertNotEqual", func(t *testing.T) { testutil.AssertNotEqual(t, 1, 2) }},
		{"AssertNil", func(t *testing.T) { testutil.AssertNil(t, (*int)(nil)) }},
		{"AssertNotNil", func(t *testing.T) { v := 1; testutil.AssertNotNil(t, &v) }},
		{"AssertErrorIs", func(t *testing.T) { testutil.AssertErrorIs(t, fmt.Errorf("wrap: %w", boom), boom) }},
		{"AssertErrorIsf", func(t *testing.T) { testutil.AssertErrorIsf(t, boom, boom, "ctx") }},
		{"AssertErrorContains", func(t *testing.T) { testutil.AssertErrorContains(t, boom, "boo") }},
		{"AssertStderrContains", func(t *testing.T) { testutil.AssertStderrContains(t, "Boom happened", "boom") }},
		{"AssertNoError", func(t *testing.T) { testutil.AssertNoError(t, nil) }},
		{"AssertExpectedError", func(t *testing.T) { testutil.AssertExpectedError(t, boom) }},
		{"AssertPanics", func(t *testing.T) { testutil.AssertPanics(t, func() { panic("boom") }) }},
		{"ExpectPanics", func(t *testing.T) {
			if !testutil.ExpectPanics(t, func() { panic("boom") }) {
				t.Error("ExpectPanics reported no panic")
			}
		}},
		{"AssertDoesNotPanic", func(t *testing.T) { testutil.AssertDoesNotPanic(t, func() {}) }},
		{"AssertFieldEq", func(t *testing.T) { testutil.AssertFieldEq(t, 1, 1, "count") }},
		{"AssertFieldEqString", func(t *testing.T) { testutil.AssertFieldEqString(t, "a", "a", "name") }},
		{"AssertFieldEqQuote", func(t *testing.T) { testutil.AssertFieldEqQuote(t, "a", "a", "name") }},
		{"AssertFieldLen", func(t *testing.T) { testutil.AssertFieldLen(t, []string{"a"}, 1, "items") }},
		{"AssertLen", func(t *testing.T) { testutil.AssertLen(t, []string{"a"}, 1) }},
		{"AssertBoolField", func(t *testing.T) { testutil.AssertBoolField(t, true, true, "enabled") }},
		{"AssertBoolTrue", func(t *testing.T) { testutil.AssertBoolTrue(t, true, "enabled") }},
		{"AssertBoolFalse", func(t *testing.T) { testutil.AssertBoolFalse(t, false, "enabled") }},
		{"AssertStringSlicesEqual", func(t *testing.T) {
			testutil.AssertStringSlicesEqual(t, []string{"a"}, []string{"a"}, "ctx")
		}},
		{"AssertContainsString", func(t *testing.T) { testutil.AssertContainsString(t, []string{"a"}, "a") }},
		{"AssertNotContainsString", func(t *testing.T) { testutil.AssertNotContainsString(t, []string{"a"}, "b") }},
		{"ContainsString", func(t *testing.T) {
			if !testutil.ContainsString([]string{"a"}, "a") {
				t.Error("ContainsString reported a missing element")
			}
		}},
		{
			"AssertStringFieldContains",
			func(t *testing.T) { testutil.AssertStringFieldContains(t, "hello", "ell", "greeting") },
		},
		{"AssertOutputContains", func(t *testing.T) { testutil.AssertOutputContains(t, "hello", "ell") }},
		{"AssertPointerEq", func(t *testing.T) { a := 1; testutil.AssertPointerEq(t, &a, &a) }},
		{"AssertJSONMarshal", func(t *testing.T) { testutil.AssertJSONMarshal(t, []byte(`{"a":1}`), `{"a":1}`) }},
		{"AssertStringerEq", func(t *testing.T) { testutil.AssertStringerEq(t, time.Duration(0), "0s") }},
		{"NoOpCobraRun", func(t *testing.T) { testutil.NoOpCobraRun()(nil, nil) }},
		{"NoOpCobraRunE", func(t *testing.T) { testutil.AssertNoError(t, testutil.NoOpCobraRunE()(nil, nil)) }},
		{
			"NoOpRunE",
			func(t *testing.T) { testutil.AssertNoError(t, testutil.NoOpRunE[int, int](t.Context(), nil, 0)) },
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			tc.run(t)
		})
	}
}

// TestHelpersCanFail proves the re-exports are the real helpers, not stubs
// that pass: a deliberately wrong expectation through the root import path
// must fail the child test binary, and the failure must be attributed to the
// caller's line rather than to the re-export file.
func TestHelpersCanFail(t *testing.T) {
	t.Parallel()

	if label := os.Getenv(failCaseEnv); label != "" {
		runFailCase(t, label)

		return
	}

	tests := []struct {
		label  string
		expect string
	}{
		{"equal_mismatch", "got 1, want 2"},
		{"error_is_mismatch", "error does not match"},
		{"exit_matrix_mismatch", "exit hook got 1, want 42"},
		{"describe_from_binary", " describe: "},
	}

	for _, tc := range tests {
		t.Run(tc.label, func(t *testing.T) {
			t.Parallel()

			var out strings.Builder

			cmd := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^TestHelpersCanFail$", "-test.v")
			cmd.Env = append(os.Environ(), failCaseEnv+"="+tc.label)
			cmd.Stdout = &out
			cmd.Stderr = &out

			if err := cmd.Run(); err == nil {
				t.Fatalf("expected the %s case to fail, but the child passed", tc.label)
			}

			if !strings.Contains(out.String(), tc.expect) {
				t.Errorf("expected %q in the child output, got:\n%s", tc.expect, out.String())
			}

			if strings.Contains(out.String(), "reexport.go") {
				t.Errorf("failure attributed to the re-export file instead of the caller:\n%s", out.String())
			}
		})
	}
}

// runFailCase is the child half of TestHelpersCanFail: one failing call per
// label, each of which must fail t.
func runFailCase(t *testing.T, label string) {
	switch label {
	case "equal_mismatch":
		testutil.AssertEqual(t, 1, 2)
	case "error_is_mismatch":
		testutil.AssertErrorIs(t, errors.New("a"), errors.New("b"))
	case "exit_matrix_mismatch":
		err := testutil.VerifyExitMatrix(
			t.Context(),
			fakeRunner{behavior: "failure", code: 1},
			fakeMapper,
			[]testutil.ExitCase{{Name: "wrong want", Args: []string{"fail"}, WantCode: 42}},
		)
		if err != nil {
			t.Error(err)
		}
	case "describe_from_binary":
		testutil.DescribeContractFromBinary(t, filepath.Join(t.TempDir(), "missing-binary"))
	default:
		t.Fatalf("unknown label: %s", label)
	}
}

// TestDescribeContract pins the describe harness through the root import
// path: the error-returning core reports every drift, and the *testing.T
// wrapper passes exactly when the core does.
func TestDescribeContract(t *testing.T) {
	t.Parallel()

	describeErr := errors.New("describe failed")

	tests := []struct {
		name   string
		cli    testutil.DescribeDescriber
		golden string // committed golden content; "" leaves the file absent
		want   error  // errors.Is target of the report; nil means a clean pass
		subs   []string
	}{
		{
			name:   "matching golden passes",
			cli:    stubDescriber{contract: `{"schema_version":"1"}`},
			golden: `{"schema_version":"1"}`,
		},
		{
			name:   "drift names the golden and the regenerate command",
			cli:    stubDescriber{contract: `{"schema_version":"2"}`},
			golden: `{"schema_version":"1"}`,
			subs: []string{
				"describe contract drifted from {GOLDEN}",
				"regenerate with: go test ./... -run TestDescribeContract -update-golden",
			},
		},
		{
			name: "missing golden carries the update hint",
			cli:  stubDescriber{contract: `{}`},
			subs: []string{"golden {GOLDEN} missing; run with -update-golden to create it"},
		},
		{
			name:   "describe failure keeps its cause",
			cli:    stubDescriber{err: describeErr},
			golden: `{}`,
			want:   describeErr,
			subs:   []string{"WriteDescription: describe failed"},
		},
		{
			name: "nil describer",
			subs: []string{"AssertDescribeContract: nil DescribeDescriber"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			goldenPath := filepath.Join(t.TempDir(), "describe.golden.json")
			if tc.golden != "" {
				goldenPath = writeGoldenFile(t, "describe.golden.json", tc.golden)
			}

			subs := make([]string, 0, len(tc.subs))
			for _, sub := range tc.subs {
				subs = append(subs, strings.ReplaceAll(sub, "{GOLDEN}", goldenPath))
			}

			err := testutil.VerifyDescribeContract(tc.cli, goldenPath)

			assertFinding(t, err, tc.want, subs...)

			if err == nil {
				testutil.AssertDescribeContract(t, tc.cli, goldenPath)
			}
		})
	}
}

// TestExitMatrix pins the exit-code harness through the root import path:
// VerifyExitMatrix names every broken invariant, and AssertExitMatrix passes
// exactly when the core does.
func TestExitMatrix(t *testing.T) {
	t.Parallel()

	runner := fakeRunner{behavior: "failure", code: 1}

	tests := []struct {
		name   string
		runner testutil.ExitRunner
		mapper testutil.ExitMapper
		cases  []testutil.ExitCase
		subs   []string
	}{
		{
			name:   "every row holds",
			runner: runner,
			mapper: fakeMapper,
			cases:  exitMatrixRows(),
		},
		{
			name:   "wrong want code",
			runner: runner,
			mapper: fakeMapper,
			cases:  []testutil.ExitCase{{Name: "wrong want", Args: []string{"fail"}, WantCode: 42}},
			subs: []string{
				"exit matrix: 1 of 1 case(s) failed:",
				`wrong want: exit hook got 1, want 42 (err="command failed")`,
			},
		},
		{
			name:   "hook disagrees with the mapper",
			runner: runner,
			mapper: func(error) int { return 7 },
			cases:  []testutil.ExitCase{{Name: "disagree", Args: []string{"fail"}, WantCode: 1}},
			subs:   []string{`disagree: hook code 1 != ExitCode(err) 7 (err="command failed")`},
		},
		{
			name:   "failing row never called the hook",
			runner: fakeRunner{behavior: "no-hook", code: 0},
			mapper: fakeMapper,
			cases:  []testutil.ExitCase{{Name: "no hook", Args: []string{"fail"}, WantCode: 1}},
			subs:   []string{"no hook: failing run called the exit hook 0 time(s), want exactly 1"},
		},
		{
			name:   "no cases",
			runner: runner,
			mapper: fakeMapper,
			subs:   []string{"AssertExitMatrix: no cases"},
		},
		{
			name:   "nil mapper",
			runner: runner,
			cases:  exitMatrixRows(),
			subs:   []string{"AssertExitMatrix: nil ExitMapper; pass the library's ExitCode"},
		},
		{
			name:   "nil runner",
			mapper: fakeMapper,
			cases:  exitMatrixRows(),
			subs:   []string{"AssertExitMatrix: nil ExitRunner; pass the CLI"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			err := testutil.VerifyExitMatrix(t.Context(), tc.runner, tc.mapper, tc.cases)

			assertFinding(t, err, nil, tc.subs...)

			if err == nil {
				testutil.AssertExitMatrix(t, tc.runner, tc.mapper, tc.cases)
			}
		})
	}
}

// TestExitMatrixGolden pins the golden half of the exit harness through the
// root import path. A child test binary writes the golden under
// -update-golden (the flag this package's init registered); this process then
// compares against it.
func TestExitMatrixGolden(t *testing.T) {
	t.Parallel()

	runner := fakeRunner{behavior: "failure", code: 1}

	// Child half: the -update-golden run that writes the golden.
	if goldenPath := os.Getenv(updateGoldenEnv); goldenPath != "" {
		err := testutil.VerifyExitMatrixGolden(t.Context(), runner, fakeMapper, exitMatrixRows(), goldenPath)
		if err != nil {
			t.Fatalf("VerifyExitMatrixGolden with -update-golden: %v", err)
		}

		return
	}

	goldenPath := filepath.Join(t.TempDir(), "nested", "exit_codes.json")

	runUpdateChild(t, goldenPath)

	t.Run("AssertExitMatrixGolden passes against the written golden", func(t *testing.T) {
		t.Parallel()

		testutil.AssertExitMatrixGolden(t, runner, fakeMapper, exitMatrixRows(), goldenPath)
	})

	t.Run("VerifyExitMatrixGolden passes against the written golden", func(t *testing.T) {
		t.Parallel()

		assertFinding(
			t,
			testutil.VerifyExitMatrixGolden(t.Context(), runner, fakeMapper, exitMatrixRows(), goldenPath),
			nil,
		)
	})

	t.Run("a changed case is a drift", func(t *testing.T) {
		t.Parallel()

		cases := append(exitMatrixRows(), testutil.ExitCase{Name: "extra", Args: []string{"fail"}, WantCode: 1})

		assertFinding(
			t,
			testutil.VerifyExitMatrixGolden(t.Context(), runner, fakeMapper, cases, goldenPath),
			nil,
			"exit-code matrix drifted from "+goldenPath,
		)
	})
}

// TestNonZeroExit pins the handler-level check through the root import path.
func TestNonZeroExit(t *testing.T) {
	t.Parallel()

	boom := errors.New("boom")

	tests := []struct {
		name   string
		mapper testutil.ExitMapper
		err    error
		subs   []string
	}{
		{
			name:   "non-zero code passes",
			mapper: fakeMapper,
			err:    boom,
		},
		{
			name:   "zero code looks like success",
			mapper: func(error) int { return 0 },
			err:    boom,
			subs:   []string{"error boom maps to exit 0; a failure must never look like success"},
		},
		{
			name:   "nil error",
			mapper: fakeMapper,
			subs:   []string{"AssertNonZeroExit: expected an error, got nil"},
		},
		{
			name: "nil mapper",
			err:  boom,
			subs: []string{"AssertNonZeroExit: nil ExitMapper; pass the library's ExitCode"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			err := testutil.VerifyNonZeroExit(tc.mapper, tc.err)

			assertFinding(t, err, nil, tc.subs...)

			if err == nil {
				testutil.AssertNonZeroExit(t, tc.mapper, tc.err)
			}
		})
	}
}

// TestProcessHelpers pins the process layer through the root import path.
// This test binary is the "CLI": with an unknown flag it exits 2.
func TestProcessHelpers(t *testing.T) {
	t.Parallel()

	failingArgs := []string{"-test.run=^$", "-test.not-a-flag"}

	t.Run("RunBinary reports the exit status", func(t *testing.T) {
		t.Parallel()

		result := testutil.RunBinary(t, os.Args[0], failingArgs...)

		testutil.AssertEqual(t, result.Code, 2)
	})

	t.Run("RunBinaryResult captures a successful run", func(t *testing.T) {
		t.Parallel()

		result, err := testutil.RunBinaryResult(t.Context(), os.Args[0], "-test.run=^$")

		testutil.AssertNoError(t, err)
		testutil.AssertEqual(t, result.Code, 0)
		testutil.AssertOutputContains(t, result.Stdout, "PASS")
	})

	t.Run("VerifyFailureModesExitNonZero passes for a failing argument set", func(t *testing.T) {
		t.Parallel()

		assertFinding(t, testutil.VerifyFailureModesExitNonZero(t.Context(), os.Args[0], [][]string{failingArgs}), nil)
	})

	t.Run("AssertFailureModesExitNonZero passes for a failing argument set", func(t *testing.T) {
		t.Parallel()

		testutil.AssertFailureModesExitNonZero(t, os.Args[0], [][]string{failingArgs})
	})

	t.Run("a green argument set is named", func(t *testing.T) {
		t.Parallel()

		err := testutil.VerifyFailureModesExitNonZero(t.Context(), os.Args[0], [][]string{{"-test.run=^$"}})

		assertFinding(t, err, nil, "failure-mode sweep: 1 of 1 case(s) failed:", "exited 0, want non-zero")
	})

	t.Run("CaptureDescribeContract reports a binary that cannot start", func(t *testing.T) {
		t.Parallel()

		_, err := testutil.CaptureDescribeContract(t.Context(), filepath.Join(t.TempDir(), "missing-binary"))

		assertFinding(t, err, nil, " describe: ")
	})
}

// TestFindDeadSentinels pins the sentinel scanner and its result types
// through the root import path on a throwaway mini-package.
func TestFindDeadSentinels(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()

	writeFixtureTree(t, dir, map[string]string{
		"sentinel.go": `package probe

import "errors"

var ErrDead = errors.New("dead")

var ErrWired = errors.New("wired")

func consume() error { return ErrWired }
`,
	})

	scan, err := testutil.FindDeadSentinels(dir, "")

	testutil.AssertNoError(t, err)
	testutil.AssertEqual(t, scan.Declarations, 2)

	dead := make([]string, 0, len(scan.Findings))
	for _, finding := range scan.Findings {
		dead = append(dead, finding.Name)
	}

	testutil.AssertStringSlicesEqual(t, dead, []string{"ErrDead"}, "dead sentinels")
}

// TestRegisterUpdateGoldensFlag pins the flag helper through the root import
// path: a second registration must stay a no-op instead of panicking.
func TestRegisterUpdateGoldensFlag(t *testing.T) {
	t.Parallel()

	testutil.RegisterUpdateGoldensFlag()
	testutil.RegisterUpdateGoldensFlag()

	if flag.Lookup("update-golden") == nil {
		t.Error("update-golden flag is not registered")
	}
}
