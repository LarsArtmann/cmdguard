package testutil

import (
	"context"
	"fmt"
	"testing"

	"github.com/larsartmann/cmdguard/core/testutil"
)

// Types re-exported from core/testutil. Every type is an alias, so describers,
// cases, observations and scans flow between the v5.1.0 import path and
// core/testutil without conversion.

// DescribeDescriber is the slice of *v5.CLI[T] the harness needs. Structural
// on purpose: consumers keep their concrete CLI[T] type at the call site.
type DescribeDescriber = testutil.DescribeDescriber

// ExitRunner is the slice of a cmdguard CLI the exit harness needs: run one
// argument list and hand the mapped process code to the exit hook instead of
// calling os.Exit.
//
// It is structural on purpose. pkg/testutil cannot import pkg/cmdguard/v5:
// v5's tests live in package v5, so testutil -> v5 closes an import cycle.
// Consumers therefore keep their concrete CLI[T] and pass it here.
type ExitRunner = testutil.ExitRunner

// ExitMapper maps an error to the process exit code the CLI would use. Pass
// the library's own function (v5.ExitCode) so the harness and the process
// share one fold and cannot disagree.
type ExitMapper = testutil.ExitMapper

// ExitCase is one row of an exit-code matrix.
//
// WantCode is what the exit hook must receive (0 for a successful run, where
// the hook is never called). WantErrIs optionally pins the error identity for
// errors.Is, e.g. a sentinel a caller is expected to see.
type ExitCase = testutil.ExitCase

// ExitObservation is one row as observed, and the shape written to a golden.
type ExitObservation = testutil.ExitObservation

// ProcessResult is the outcome of running a CLI binary once.
//
// Signaled reports a death by signal, which os.ProcessState.ExitCode surfaces
// as -1. A shell still reports such a death as 128+signal, so only
// Signaled=false with Code=130 proves a graceful SIGINT shutdown.
type ProcessResult = testutil.ProcessResult

// SentinelFinding describes a package-level sentinel error variable that is
// declared but never referenced outside its own declaration (and any
// allow-listed bookkeeping file).
type SentinelFinding = testutil.SentinelFinding

// SentinelScan is the outcome of one FindDeadSentinels pass over a tree.
type SentinelScan = testutil.SentinelScan

// Functions re-exported by variable. A variable alias IS the core function,
// so the *testing.T helpers keep their t.Helper() attribution and messages.

// RegisterUpdateGoldensFlag wires the -update-golden convention flag into a
// test binary. It is a NO-OP when any package in the binary already
// registered the flag (the core v5 drift tests own their own registration);
// a double registration panics at init with "flag redefined", which is how
// the 2026-11-11 CI red on a docs-only commit happened. Call it from an
// init in the package whose goldens the harness guards:
//
//	func init() { testutil.RegisterUpdateGoldensFlag() }
//
// VerifyDescribeContract, VerifyExitMatrixGolden and their Assert* wrappers
// always honor the flag whether this binary registered it here or somewhere
// else.
var RegisterUpdateGoldensFlag = testutil.RegisterUpdateGoldensFlag

// VerifyDescribeContract is the error-returning core of
// AssertDescribeContract, for harnesses that have no *testing.T such as a
// Ginkgo/Gomega fleet:
//
//	Expect(testutil.VerifyDescribeContract(cli, "testdata/describe.json")).To(Succeed())
//
// It reports nil when the CLI's machine contract (the `describe` JSON)
// matches the committed golden file, and the drift otherwise. With
// -update-golden (see RegisterUpdateGoldensFlag) it rewrites the golden and
// reports nil.
//
// The golden captures the FULL command tree: every command's flags, env
// names, defaults, required/secret markers, and the schema version.
var VerifyDescribeContract = testutil.VerifyDescribeContract

// AssertDescribeContract fails the test when the CLI's machine contract
// (the `describe` JSON) drifts from the committed golden file. With
// -update-golden it rewrites the golden instead.
//
// The golden captures the FULL command tree: every command's flags, env
// names, defaults, required/secret markers, and the schema version. A
// consumer CI runs one line per CLI:
//
//	testutil.AssertDescribeContract(t, cli, "testdata/describe.json")
var AssertDescribeContract = testutil.AssertDescribeContract

// CaptureDescribeContract is the error-returning core of
// DescribeContractFromBinary: it runs a built CLI binary with its hidden
// `describe` command and returns the JSON contract — the CI-side capture
// for consumers whose CLI is exercised as a process, not a library.
var CaptureDescribeContract = testutil.CaptureDescribeContract

// DescribeContractFromBinary runs a built CLI binary with its hidden
// `describe` command and returns the JSON contract — the CI-side capture
// for consumers whose CLI is exercised as a process, not a library.
var DescribeContractFromBinary = testutil.DescribeContractFromBinary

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
var AssertExitMatrix = testutil.AssertExitMatrix

// VerifyExitMatrix is the error-returning core of AssertExitMatrix, for
// harnesses that have no *testing.T such as a Ginkgo/Gomega fleet:
//
//	Expect(testutil.VerifyExitMatrix(ctx, runner, v5.ExitCode, cases)).To(Succeed())
//
// It runs every case through the CLI's in-process exit seam and checks the
// same four things per row as AssertExitMatrix. It reports nil when every row
// holds; otherwise the error names every mismatching case, one line per
// broken invariant.
var VerifyExitMatrix = testutil.VerifyExitMatrix

// AssertExitMatrixGolden is AssertExitMatrix plus a committed golden of every
// observation. With -update-golden (see RegisterUpdateGoldensFlag) it rewrites
// the golden instead of comparing, so a taxonomy change becomes a reviewed
// data diff rather than a silent test edit.
//
// It is the *testing.T wrapper over VerifyExitMatrixGolden.
var AssertExitMatrixGolden = testutil.AssertExitMatrixGolden

// VerifyExitMatrixGolden is the error-returning core of
// AssertExitMatrixGolden: VerifyExitMatrix plus a committed golden of every
// observation. It reports nil when every row holds and the golden matches.
// With -update-golden (see RegisterUpdateGoldensFlag) it rewrites the golden
// and reports nil instead of comparing, so a taxonomy change becomes a
// reviewed data diff rather than a silent test edit.
var VerifyExitMatrixGolden = testutil.VerifyExitMatrixGolden

// AssertNonZeroExit asserts that a failing operation maps to a non-zero code,
// for handler-level tests that already hold the error but no CLI.
var AssertNonZeroExit = testutil.AssertNonZeroExit

// VerifyNonZeroExit is the error-returning core of AssertNonZeroExit: it
// reports nil when mapper maps err to a non-zero code, and an error when the
// failure would look like success — for handler-level checks that already
// hold the error but no CLI, and for harnesses without a *testing.T:
//
//	Expect(testutil.VerifyNonZeroExit(v5.ExitCode, err)).To(Succeed())
var VerifyNonZeroExit = testutil.VerifyNonZeroExit

// RunBinary runs a built CLI binary with args and captures its exit status and
// both streams. It uses Run (not Output) because Output refuses a non-zero exit
// and would hide the very code under test.
//
// It is the *testing.T wrapper over RunBinaryResult.
var RunBinary = testutil.RunBinary

// RunBinaryResult is the error-returning core of RunBinary, for harnesses
// that have no *testing.T such as a Ginkgo/Gomega fleet:
//
//	result, err := testutil.RunBinaryResult(ctx, binary, "deploy")
//
// It runs a built CLI binary with args and captures its exit status and both
// streams. An error means the process could not run at all; every exit code,
// including a signal death, is a result. It uses Run (not Output) because
// Output refuses a non-zero exit and would hide the very code under test.
var RunBinaryResult = testutil.RunBinaryResult

// AssertFailureModesExitNonZero runs each argument set against a built binary
// and asserts the process fails. It is the only layer that can prove
// ExecuteAndExit actually reached os.Exit with a failure code.
//
// It is the *testing.T wrapper over VerifyFailureModesExitNonZero: one
// subtest per argument set.
var AssertFailureModesExitNonZero = testutil.AssertFailureModesExitNonZero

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
var VerifyFailureModesExitNonZero = testutil.VerifyFailureModesExitNonZero

// FindDeadSentinels scans every Go package under dir (skipping _test.go
// files and vendor/testdata/hidden trees) and reports package-level Err*/
// err* variables that are initialized by a call — or carry an explicit
// error type — but are never referenced outside their declaration and
// allowFile (a base file name whose whole purpose is sentinel bookkeeping,
// e.g. the core error-facts table; pass "" for none). Reference checks are
// package-scoped: unexported sentinels referenced only from another package
// are dead, and a sentinel referenced only from a test file never counts as
// wired. Exported Err* sentinels are additionally kept alive by any
// qualified identifier (pkg.ErrX) anywhere in the tree — another package in
// the module or an external consumer may be the only wire — so deleting
// one still requires an rg-level check of real consumers.
//
// The scan mirrors the 2026-11-22 dead-sentinel audit that removed five
// editor/nil sentinels the v5 scaffold had mechanically re-added: a
// sentinel must be wired (returned, wrapped, or classified) or deleted.
var FindDeadSentinels = testutil.FindDeadSentinels

// Assertion helpers without type parameters, re-exported by variable.

// AssertErrorIs fails the test if err does not match target via errors.Is.
var AssertErrorIs = testutil.AssertErrorIs

// AssertErrorIsf fails the test if err does not match target with formatted message.
var AssertErrorIsf = testutil.AssertErrorIsf

// AssertErrorContains fails the test if err does not contain all given substrings.
var AssertErrorContains = testutil.AssertErrorContains

// AssertStderrContains fails the test if stderr does not contain all given substrings (case-insensitive).
var AssertStderrContains = testutil.AssertStderrContains

// ContainsString checks if a slice contains a specific string.
// NOTE: prefer slices.Contains directly in new code; StringSliceContains alias was deleted (do not reintroduce).
var ContainsString = testutil.ContainsString

// NoOpCobraRun returns a no-op Run function for cobra.Command.
var NoOpCobraRun = testutil.NoOpCobraRun

// NoOpCobraRunE returns a no-op RunE function for cobra.Command.
var NoOpCobraRunE = testutil.NoOpCobraRunE

// AssertPanics runs fn and fails the test if it doesn't panic.
var AssertPanics = testutil.AssertPanics

// ExpectPanics runs fn and returns true if it panicked.
var ExpectPanics = testutil.ExpectPanics

// AssertDoesNotPanic runs fn and fails the test if it panics.
var AssertDoesNotPanic = testutil.AssertDoesNotPanic

// AssertFieldEqString fails the test if string field != expected (uses %q for formatting).
var AssertFieldEqString = testutil.AssertFieldEqString

// AssertBoolField fails the test if bool field != expected.
var AssertBoolField = testutil.AssertBoolField

// AssertBoolTrue fails the test if field is not true.
var AssertBoolTrue = testutil.AssertBoolTrue

// AssertBoolFalse fails the test if field is not false.
var AssertBoolFalse = testutil.AssertBoolFalse

// AssertStringSlicesEqual fails the test if got and want have different lengths
// or differ at any index. The context label appears in the length-mismatch message.
var AssertStringSlicesEqual = testutil.AssertStringSlicesEqual

// AssertFlagRegistered fails the test if the flag is not registered.
var AssertFlagRegistered = testutil.AssertFlagRegistered

// AssertFlagNotRegistered fails the test if the flag is registered.
var AssertFlagNotRegistered = testutil.AssertFlagNotRegistered

// AssertStringFieldContains fails the test if string field does not contain substring.
var AssertStringFieldContains = testutil.AssertStringFieldContains

// AssertOutputContains fails the test if output does not contain substring.
// Use for captured CLI command output buffers.
var AssertOutputContains = testutil.AssertOutputContains

// AssertNoError fails the test if err != nil.
var AssertNoError = testutil.AssertNoError

// AssertExpectedError fails the test if err == nil.
var AssertExpectedError = testutil.AssertExpectedError

// AssertContainsString fails the test if slice does not contain s.
var AssertContainsString = testutil.AssertContainsString

// AssertNotContainsString fails the test if slice contains s.
var AssertNotContainsString = testutil.AssertNotContainsString

// AssertJSONMarshal fails the test if json marshal result != expected.
var AssertJSONMarshal = testutil.AssertJSONMarshal

// AssertFieldEqQuote fails the test if got != want for string field (uses %q formatting).
var AssertFieldEqQuote = testutil.AssertFieldEqQuote

// Generic functions re-exported by thin wrapper: a generic function cannot be
// a variable alias. Each wrapper calls t.Helper() so a failure through this
// import path is still reported at the caller's line.

// AssertEqual fails the test if got != want.
func AssertEqual[T comparable](t *testing.T, got, want T) {
	t.Helper()

	testutil.AssertEqual[T](t, got, want)
}

// AssertEqualf fails the test if got != want with formatted message.
func AssertEqualf[T comparable](t *testing.T, got, want T, format string, args ...any) {
	t.Helper()

	testutil.AssertEqualf[T](t, got, want, format, args...)
}

// AssertNotEqual fails the test if got == want.
func AssertNotEqual[T comparable](t *testing.T, got, want T) {
	t.Helper()

	testutil.AssertNotEqual[T](t, got, want)
}

// AssertNil fails the test if v is not nil.
func AssertNil[T any](t *testing.T, v *T) {
	t.Helper()

	testutil.AssertNil[T](t, v)
}

// AssertNotNil fails the test if v is nil.
func AssertNotNil[T any](t *testing.T, v *T) {
	t.Helper()

	testutil.AssertNotNil[T](t, v)
}

// NoOpRunE returns a no-op RunE handler matching cmdguard's generic handler
// signature. Useful in tests and benchmarks that need a benign command body.
func NoOpRunE[T, F any](ctx context.Context, cfg *T, flags F) error {
	return testutil.NoOpRunE[T, F](ctx, cfg, flags)
}

// AssertFieldEq fails the test if field != expected.
func AssertFieldEq[T comparable](t *testing.T, field, expected T, fieldName string) {
	t.Helper()

	testutil.AssertFieldEq[T](t, field, expected, fieldName)
}

// AssertFieldLen fails the test if slice length != expected.
func AssertFieldLen[T any](t *testing.T, slice []T, expected int, fieldName string) {
	t.Helper()

	testutil.AssertFieldLen[T](t, slice, expected, fieldName)
}

// AssertLen is an alias for AssertFieldLen using the field name as description.
func AssertLen[T any](t *testing.T, slice []T, expected int) {
	t.Helper()

	testutil.AssertLen[T](t, slice, expected)
}

// AssertPointerEq fails the test if pointer addresses are not equal.
func AssertPointerEq[T any](t *testing.T, got, want *T) {
	t.Helper()

	testutil.AssertPointerEq[T](t, got, want)
}

// AssertStringerEq fails the test if got.String() != want.
func AssertStringerEq[T fmt.Stringer](t *testing.T, got T, want string) {
	t.Helper()

	testutil.AssertStringerEq[T](t, got, want)
}
