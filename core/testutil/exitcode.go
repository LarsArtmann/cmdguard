package testutil

import (
	"bytes"
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io/fs"
	"os/exec"
	"strings"
	"testing"
)

// ExitRunner is the slice of a cmdguard CLI the exit harness needs: run one
// argument list and hand the mapped process code to the exit hook instead of
// calling os.Exit.
//
// It is structural on purpose. pkg/testutil cannot import pkg/cmdguard/v5:
// v5's tests live in package v5, so testutil -> v5 closes an import cycle.
// Consumers therefore keep their concrete CLI[T] and pass it here.
type ExitRunner interface {
	ExecuteWithArgsToExit(ctx context.Context, args []string, exit func(int)) error
}

// ExitMapper maps an error to the process exit code the CLI would use. Pass
// the library's own function (v5.ExitCode) so the harness and the process
// share one fold and cannot disagree.
type ExitMapper func(error) int

// ExitCase is one row of an exit-code matrix.
//
// WantCode is what the exit hook must receive (0 for a successful run, where
// the hook is never called). WantErrIs optionally pins the error identity for
// errors.Is, e.g. a sentinel a caller is expected to see.
type ExitCase struct {
	Name      string
	Args      []string
	WantCode  int
	WantErrIs error
}

// ExitObservation is one row as observed, and the shape written to a golden.
type ExitObservation struct {
	Name          string `json:"name"`
	Code          int    `json:"code"`
	ErrorExitCode int    `json:"error_exit_code"`
	Err           string `json:"err,omitempty"`
}

// Harness misuse reports. Each carries the exact text its Assert* wrapper
// has always printed, so routing the wrapper through the core cannot change
// a caller's test output.
var (
	errMatrixNoCases    error = errors.New("AssertExitMatrix: no cases")
	errMatrixNilMapper  error = errors.New("AssertExitMatrix: nil ExitMapper; pass the library's ExitCode")
	errMatrixNilRunner  error = errors.New("AssertExitMatrix: nil ExitRunner; pass the CLI")
	errNonZeroNoError   error = errors.New("AssertNonZeroExit: expected an error, got nil")
	errNonZeroNilMapper error = errors.New("AssertNonZeroExit: nil ExitMapper; pass the library's ExitCode")
	errSweepNoCases     error = errors.New("AssertFailureModesExitNonZero: no cases")
)

// exitMatrixDriftFormat is the drift report of the exit-code matrix golden:
// the golden path, the command that regenerates it, and the rendered
// observations, so a spec that cannot rerun still sees the diff.
const exitMatrixDriftFormat = "exit-code matrix drifted from %s\n" +
	"regenerate with: go test ./... -run <TestName> -update-golden\n" +
	"got:\n%s"

// AssertExitMatrix runs every case through the CLI's in-process exit seam and
// asserts four things per row: the hook's code equals WantCode, a failing run
// called the hook exactly once, a successful run never called it, and the hook
// agrees with mapper(err) — that is, the process code and ExitCode(err) can
// never drift apart.
//
// The harness fails when a row is simply wrong; it cannot fail silently
// because the last assertion compares two independently produced codes.
//
// It is the *testing.T wrapper over VerifyExitMatrix: one subtest per case,
// reporting the core's findings.
func AssertExitMatrix(t *testing.T, runner ExitRunner, mapper ExitMapper, cases []ExitCase) {
	t.Helper()

	if err := checkExitMatrix(runner, mapper, cases); err != nil {
		failFatal(t, err)
	}

	for _, tc := range cases {
		t.Run(tc.Name, func(t *testing.T) {
			_, findings := verifyExitCase(t.Context(), runner, mapper, tc)

			reportFindings(t, findings)
		})
	}
}

// VerifyExitMatrix is the error-returning core of AssertExitMatrix, for
// harnesses that have no *testing.T such as a Ginkgo/Gomega fleet:
//
//	Expect(testutil.VerifyExitMatrix(ctx, runner, v5.ExitCode, cases)).To(Succeed())
//
// It runs every case through the CLI's in-process exit seam and checks the
// same four things per row as AssertExitMatrix. It reports nil when every row
// holds; otherwise the error names every mismatching case, one line per
// broken invariant.
func VerifyExitMatrix(ctx context.Context, runner ExitRunner, mapper ExitMapper, cases []ExitCase) error {
	if err := checkExitMatrix(runner, mapper, cases); err != nil {
		return err
	}

	_, failed, findings := observeExitMatrix(ctx, runner, mapper, cases)

	return matrixError("exit matrix", failed, len(cases), findings)
}

// checkExitMatrix rejects a matrix call that cannot verify anything, with
// the messages AssertExitMatrix has always printed.
func checkExitMatrix(runner ExitRunner, mapper ExitMapper, cases []ExitCase) error {
	if len(cases) == 0 {
		return errMatrixNoCases
	}

	if mapper == nil {
		return errMatrixNilMapper
	}

	if runner == nil {
		return errMatrixNilRunner
	}

	return nil
}

// observeExitMatrix runs every case once and returns the observations, the
// number of cases that broke an invariant, and all their findings.
func observeExitMatrix(
	ctx context.Context,
	runner ExitRunner,
	mapper ExitMapper,
	cases []ExitCase,
) ([]ExitObservation, int, []error) {
	observations := make([]ExitObservation, 0, len(cases))
	failed := 0

	var findings []error

	for _, tc := range cases {
		obs, caseFindings := verifyExitCase(ctx, runner, mapper, tc)
		observations = append(observations, obs)

		if len(caseFindings) == 0 {
			continue
		}

		failed++

		findings = append(findings, caseFindings...)
	}

	return observations, failed, findings
}

// matrixError folds one matrix run into a single error that names every
// mismatching case (each finding starts with its case name). It reports nil
// when no case failed.
func matrixError(label string, failed, total int, findings []error) error {
	if failed == 0 {
		return nil
	}

	return fmt.Errorf("%s: %d of %d case(s) failed:\n%w", label, failed, total, errors.Join(findings...))
}

// AssertExitMatrixGolden is AssertExitMatrix plus a committed golden of every
// observation. With -update-golden (see RegisterUpdateGoldensFlag) it rewrites
// the golden instead of comparing, so a taxonomy change becomes a reviewed
// data diff rather than a silent test edit.
//
// It is the *testing.T wrapper over VerifyExitMatrixGolden.
func AssertExitMatrixGolden(t *testing.T, runner ExitRunner, mapper ExitMapper, cases []ExitCase, goldenPath string) {
	t.Helper()

	AssertExitMatrix(t, runner, mapper, cases)

	observations := make([]ExitObservation, 0, len(cases))
	for _, tc := range cases {
		obs, findings := observeExitCase(t.Context(), runner, mapper, tc)
		observations = append(observations, obs)

		reportFindings(t, findings)
	}

	if err := compareExitMatrixGolden(observations, goldenPath); err != nil {
		failFatal(t, err)
	}
}

// VerifyExitMatrixGolden is the error-returning core of
// AssertExitMatrixGolden: VerifyExitMatrix plus a committed golden of every
// observation. It reports nil when every row holds and the golden matches.
// With -update-golden (see RegisterUpdateGoldensFlag) it rewrites the golden
// and reports nil instead of comparing, so a taxonomy change becomes a
// reviewed data diff rather than a silent test edit.
func VerifyExitMatrixGolden(
	ctx context.Context,
	runner ExitRunner,
	mapper ExitMapper,
	cases []ExitCase,
	goldenPath string,
) error {
	if err := checkExitMatrix(runner, mapper, cases); err != nil {
		return err
	}

	observations, failed, findings := observeExitMatrix(ctx, runner, mapper, cases)
	if err := matrixError("exit matrix", failed, len(cases), findings); err != nil {
		return err
	}

	return compareExitMatrixGolden(observations, goldenPath)
}

// compareExitMatrixGolden renders the observations and applies the golden
// convention to them.
func compareExitMatrixGolden(observations []ExitObservation, goldenPath string) error {
	got, err := marshalExitObservations(observations)
	if err != nil {
		return fmt.Errorf("marshalling exit observations: %w", err)
	}

	matched, cmpErr := compareGolden(got, goldenPath)
	if cmpErr != nil {
		return cmpErr
	}

	if !matched {
		return finding(exitMatrixDriftFormat, goldenPath, got)
	}

	return nil
}

// AssertNonZeroExit asserts that a failing operation maps to a non-zero code,
// for handler-level tests that already hold the error but no CLI.
func AssertNonZeroExit(t *testing.T, mapper ExitMapper, err error) {
	t.Helper()

	verifyErr := VerifyNonZeroExit(mapper, err)
	if verifyErr == nil {
		return
	}

	// A missing error or mapper cannot be continued past — the caller would
	// dereference a nil error next — so those two keep failing fast.
	if errors.Is(verifyErr, errNonZeroNoError) || errors.Is(verifyErr, errNonZeroNilMapper) {
		failFatal(t, verifyErr)
	}

	t.Error(verifyErr)
}

// VerifyNonZeroExit is the error-returning core of AssertNonZeroExit: it
// reports nil when mapper maps err to a non-zero code, and an error when the
// failure would look like success — for handler-level checks that already
// hold the error but no CLI, and for harnesses without a *testing.T:
//
//	Expect(testutil.VerifyNonZeroExit(v5.ExitCode, err)).To(Succeed())
func VerifyNonZeroExit(mapper ExitMapper, err error) error {
	if err == nil {
		return errNonZeroNoError
	}

	if mapper == nil {
		return errNonZeroNilMapper
	}

	if code := mapper(err); code == 0 {
		return finding("error %v maps to exit 0; a failure must never look like success", err)
	}

	return nil
}

// verifyExitCase is observeExitCase plus the expected code: the want-code
// finding comes last, the order the harness has always printed.
func verifyExitCase(ctx context.Context, runner ExitRunner, mapper ExitMapper, tc ExitCase) (ExitObservation, []error) {
	obs, findings := observeExitCase(ctx, runner, mapper, tc)

	if obs.Code != tc.WantCode {
		findings = append(
			findings,
			finding("%s: exit hook got %d, want %d (err=%q)", tc.Name, obs.Code, tc.WantCode, obs.Err),
		)
	}

	return obs, findings
}

// observeExitCase runs one row and returns what it observed together with
// every seam invariant the row broke.
func observeExitCase(
	ctx context.Context,
	runner ExitRunner,
	mapper ExitMapper,
	tc ExitCase,
) (ExitObservation, []error) {
	hookCalls := 0
	hookCode := 0

	err := runner.ExecuteWithArgsToExit(ctx, tc.Args, func(code int) {
		hookCalls++
		hookCode = code
	})

	obs := ExitObservation{Name: tc.Name, Code: hookCode, ErrorExitCode: 0, Err: ""}
	if err != nil {
		obs.Err = err.Error()
		obs.ErrorExitCode = mapper(err)
	}

	var findings []error

	if tc.WantErrIs != nil {
		if err == nil || !errors.Is(err, tc.WantErrIs) {
			findings = append(findings, finding("%s: error %v does not match %v", tc.Name, err, tc.WantErrIs))
		}
	}

	if tc.WantCode == 0 {
		if err != nil {
			findings = append(findings, finding("%s: want success, got error %v", tc.Name, err))
		}

		if hookCalls != 0 {
			findings = append(
				findings,
				finding("%s: successful run called the exit hook %d time(s) with %d", tc.Name, hookCalls, hookCode),
			)
		}

		return obs, findings
	}

	if err == nil {
		findings = append(findings, finding("%s: want failure code %d, got success", tc.Name, tc.WantCode))
	}

	if hookCalls != 1 {
		findings = append(
			findings,
			finding("%s: failing run called the exit hook %d time(s), want exactly 1", tc.Name, hookCalls),
		)
	}

	if obs.ErrorExitCode != obs.Code {
		findings = append(
			findings,
			finding("%s: hook code %d != ExitCode(err) %d (err=%q)", tc.Name, obs.Code, obs.ErrorExitCode, obs.Err),
		)
	}

	return obs, findings
}

// reportFindings fails t with one line per finding — the shape the harness
// always printed: one file:line-prefixed line per broken invariant.
func reportFindings(t *testing.T, findings []error) {
	t.Helper()

	for _, f := range findings {
		t.Error(f)
	}
}

// marshalExitObservations renders observations as stable, indented JSON.
func marshalExitObservations(observations []ExitObservation) ([]byte, error) {
	var buf bytes.Buffer

	enc := jsontext.NewEncoder(&buf, jsontext.WithIndent("  "))

	if err := json.MarshalEncode(enc, observations); err != nil {
		return nil, fmt.Errorf("encoding exit observations: %w", err)
	}

	// Exactly one trailing newline: the encoder may already end with one,
	// and a golden is compared byte for byte.
	if buf.Len() == 0 || buf.Bytes()[buf.Len()-1] != '\n' {
		buf.WriteByte('\n')
	}

	return buf.Bytes(), nil
}

// ProcessResult is the outcome of running a CLI binary once.
//
// Signaled reports a death by signal, which os.ProcessState.ExitCode surfaces
// as -1. A shell still reports such a death as 128+signal, so only
// Signaled=false with Code=130 proves a graceful SIGINT shutdown.
type ProcessResult struct {
	Code     int
	Signaled bool
	Stdout   string
	Stderr   string
}

// RunBinary runs a built CLI binary with args and captures its exit status and
// both streams. It uses Run (not Output) because Output refuses a non-zero exit
// and would hide the very code under test.
//
// It is the *testing.T wrapper over RunBinaryResult.
func RunBinary(t *testing.T, binary string, args ...string) ProcessResult {
	t.Helper()

	result, err := RunBinaryResult(t.Context(), binary, args...)
	if err != nil {
		failFatal(t, err)
	}

	return result
}

// RunBinaryResult is the error-returning core of RunBinary, for harnesses
// that have no *testing.T such as a Ginkgo/Gomega fleet:
//
//	result, err := testutil.RunBinaryResult(ctx, binary, "deploy")
//
// It runs a built CLI binary with args and captures its exit status and both
// streams. An error means the process could not run at all; every exit code,
// including a signal death, is a result. It uses Run (not Output) because
// Output refuses a non-zero exit and would hide the very code under test.
func RunBinaryResult(ctx context.Context, binary string, args ...string) (ProcessResult, error) {
	var stdout, stderr bytes.Buffer

	//nolint:gosec // G702: binary and args come from the test, not untrusted input
	cmd := exec.CommandContext(
		ctx,
		binary,
		args...)
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	result := ProcessResult{Code: 0, Signaled: false, Stdout: "", Stderr: ""}

	runErr := cmd.Run()
	if runErr != nil {
		exitErr, ok := errors.AsType[*exec.ExitError](runErr)
		if !ok {
			return result, fmt.Errorf("running %s %v: %w", binary, args, withNotFound(runErr))
		}

		result.Code = exitErr.ExitCode()
		result.Signaled = result.Code == -1
	}

	result.Stdout = stdout.String()
	result.Stderr = stderr.String()

	return result, nil
}

// withNotFound makes a missing binary match exec.ErrNotFound with Go's
// standard wording. exec.Command with a path that contains a slash reports
// the raw "no such file or directory", which does not match exec.ErrNotFound.
func withNotFound(err error) error {
	if errors.Is(err, exec.ErrNotFound) || !errors.Is(err, fs.ErrNotExist) {
		return err
	}

	return fmt.Errorf("%w: %w", exec.ErrNotFound, err)
}

// AssertFailureModesExitNonZero runs each argument set against a built binary
// and asserts the process fails. It is the only layer that can prove
// ExecuteAndExit actually reached os.Exit with a failure code.
//
// It is the *testing.T wrapper over VerifyFailureModesExitNonZero: one
// subtest per argument set.
func AssertFailureModesExitNonZero(t *testing.T, binary string, cases [][]string) {
	t.Helper()

	if len(cases) == 0 {
		failFatal(t, errSweepNoCases)
	}

	for _, args := range cases {
		t.Run(args2name(args), func(t *testing.T) {
			if err := verifyFailureMode(t.Context(), binary, args); err != nil {
				t.Error(err)
			}
		})
	}
}

// VerifyFailureModesExitNonZero is the error-returning core of
// AssertFailureModesExitNonZero, for harnesses that have no *testing.T such
// as a Ginkgo/Gomega fleet:
//
//	Expect(testutil.VerifyFailureModesExitNonZero(ctx, binary, failureArgs)).To(Succeed())
//
// It runs each argument set against a built binary and requires a
// controlled, non-zero exit — the only layer that can prove ExecuteAndExit
// actually reached os.Exit with a failure code. It reports nil when every
// case fails as required; otherwise the error names every argument set that
// did not.
func VerifyFailureModesExitNonZero(ctx context.Context, binary string, cases [][]string) error {
	if len(cases) == 0 {
		return errSweepNoCases
	}

	failed := 0

	var findings []error

	for _, args := range cases {
		err := verifyFailureMode(ctx, binary, args)
		if err == nil {
			continue
		}

		failed++

		findings = append(findings, err)
	}

	return matrixError("failure-mode sweep", failed, len(cases), findings)
}

// verifyFailureMode runs one argument set against binary and reports nil
// when the process fails in a controlled, non-zero way.
func verifyFailureMode(ctx context.Context, binary string, args []string) error {
	result, err := RunBinaryResult(ctx, binary, args...)
	if err != nil {
		return err
	}

	if result.Signaled {
		return finding("%s: process died by signal, want a controlled failure", args2label(args))
	}

	if result.Code == 0 {
		return finding("%s: exited 0, want non-zero (stderr=%q)", args2label(args), result.Stderr)
	}

	return nil
}

// args2label renders an argument list for a finding: "deploy --fast", or
// "(no arguments)".
func args2label(args []string) string {
	if len(args) == 0 {
		return "(no arguments)"
	}

	return strings.Join(args, " ")
}

// args2name renders an argument list as a subtest name.
func args2name(args []string) string {
	if len(args) == 0 {
		return "no-args"
	}

	var name strings.Builder

	for i, arg := range args {
		if i > 0 {
			name.WriteByte('_')
		}

		name.WriteString(arg)
	}

	return name.String()
}
