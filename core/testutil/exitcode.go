package testutil

import (
	"bytes"
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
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

// AssertExitMatrix runs every case through the CLI's in-process exit seam and
// asserts four things per row: the hook's code equals WantCode, a failing run
// called the hook exactly once, a successful run never called it, and the hook
// agrees with mapper(err) — that is, the process code and ExitCode(err) can
// never drift apart.
//
// The harness fails when a row is simply wrong; it cannot fail silently
// because the last assertion compares two independently produced codes.
func AssertExitMatrix(t *testing.T, runner ExitRunner, mapper ExitMapper, cases []ExitCase) {
	t.Helper()

	if len(cases) == 0 {
		t.Fatal("AssertExitMatrix: no cases")
	}

	if mapper == nil {
		t.Fatal("AssertExitMatrix: nil ExitMapper; pass the library's ExitCode")
	}

	casesCopy := cases

	for _, tc := range casesCopy {
		t.Run(tc.Name, func(t *testing.T) {
			obs := observeExitCase(t, runner, mapper, tc)
			if obs.Code != tc.WantCode {
				t.Errorf("%s: exit hook got %d, want %d (err=%q)", tc.Name, obs.Code, tc.WantCode, obs.Err)
			}
		})
	}
}

// AssertExitMatrixGolden is AssertExitMatrix plus a committed golden of every
// observation. With -update-golden (see RegisterUpdateGoldensFlag) it rewrites
// the golden instead of comparing, so a taxonomy change becomes a reviewed
// data diff rather than a silent test edit.
func AssertExitMatrixGolden(t *testing.T, runner ExitRunner, mapper ExitMapper, cases []ExitCase, goldenPath string) {
	t.Helper()

	AssertExitMatrix(t, runner, mapper, cases)

	observations := make([]ExitObservation, 0, len(cases))
	for _, tc := range cases {
		observations = append(observations, observeExitCase(t, runner, mapper, tc))
	}

	got, err := marshalExitObservations(observations)
	if err != nil {
		t.Fatalf("marshalling exit observations: %v", err)
	}

	if updateGoldensRequested() {
		const goldenDirPerm = 0o755

		const goldenFilePerm = 0o600

		if mkErr := os.MkdirAll(filepath.Dir(goldenPath), goldenDirPerm); mkErr != nil {
			t.Fatalf("creating golden dir: %v", mkErr)
		}

		if writeErr := os.WriteFile(goldenPath, got, goldenFilePerm); writeErr != nil {
			t.Fatalf("writing golden: %v", writeErr)
		}

		return
	}

	want, readErr := os.ReadFile(goldenPath)
	if readErr != nil {
		if os.IsNotExist(readErr) {
			t.Fatalf("golden %s missing; run with -update-golden to create it", goldenPath)
		}

		t.Fatalf("reading golden: %v", readErr)
	}

	if !bytes.Equal(got, want) {
		t.Fatalf(
			"exit-code matrix drifted from %s\nregenerate with: go test ./... -run <TestName> -update-golden\ngot:\n%s",
			goldenPath, got,
		)
	}
}

// AssertNonZeroExit asserts that a failing operation maps to a non-zero code,
// for handler-level tests that already hold the error but no CLI.
func AssertNonZeroExit(t *testing.T, mapper ExitMapper, err error) {
	t.Helper()

	if err == nil {
		t.Fatal("AssertNonZeroExit: expected an error, got nil")
	}

	if mapper == nil {
		t.Fatal("AssertNonZeroExit: nil ExitMapper; pass the library's ExitCode")
	}

	if code := mapper(err); code == 0 {
		t.Errorf("error %v maps to exit 0; a failure must never look like success", err)
	}
}

// observeExitCase runs one row and enforces the seam invariants.
func observeExitCase(t *testing.T, runner ExitRunner, mapper ExitMapper, tc ExitCase) ExitObservation {
	t.Helper()

	hookCalls := 0
	hookCode := 0

	err := runner.ExecuteWithArgsToExit(t.Context(), tc.Args, func(code int) {
		hookCalls++
		hookCode = code
	})

	obs := ExitObservation{Name: tc.Name, Code: hookCode, ErrorExitCode: 0, Err: ""}
	if err != nil {
		obs.Err = err.Error()
		obs.ErrorExitCode = mapper(err)
	}

	if tc.WantErrIs != nil {
		if err == nil || !errors.Is(err, tc.WantErrIs) {
			t.Errorf("%s: error %v does not match %v", tc.Name, err, tc.WantErrIs)
		}
	}

	if tc.WantCode == 0 {
		if err != nil {
			t.Errorf("%s: want success, got error %v", tc.Name, err)
		}

		if hookCalls != 0 {
			t.Errorf("%s: successful run called the exit hook %d time(s) with %d", tc.Name, hookCalls, hookCode)
		}

		return obs
	}

	if err == nil {
		t.Errorf("%s: want failure code %d, got success", tc.Name, tc.WantCode)
	}

	if hookCalls != 1 {
		t.Errorf("%s: failing run called the exit hook %d time(s), want exactly 1", tc.Name, hookCalls)
	}

	if obs.ErrorExitCode != obs.Code {
		t.Errorf("%s: hook code %d != ExitCode(err) %d (err=%q)", tc.Name, obs.Code, obs.ErrorExitCode, obs.Err)
	}

	return obs
}

// marshalExitObservations renders observations as stable, indented JSON.
func marshalExitObservations(observations []ExitObservation) ([]byte, error) {
	var buf bytes.Buffer

	enc := jsontext.NewEncoder(&buf, jsontext.WithIndent("  "))

	if err := json.MarshalEncode(enc, observations); err != nil {
		return nil, fmt.Errorf("encoding exit observations: %w", err)
	}

	buf.WriteByte('\n')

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
func RunBinary(t *testing.T, binary string, args ...string) ProcessResult {
	t.Helper()

	var stdout, stderr bytes.Buffer

	//nolint:gosec // G702: binary and args come from the test, not untrusted input
	cmd := exec.CommandContext(
		t.Context(),
		binary,
		args...)
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	result := ProcessResult{Code: 0, Signaled: false, Stdout: "", Stderr: ""}

	err := cmd.Run()
	if err != nil {
		exitErr, ok := errors.AsType[*exec.ExitError](err)
		if !ok {
			t.Fatalf("running %s %v: %v", binary, args, err)
		}

		result.Code = exitErr.ExitCode()
		result.Signaled = result.Code == -1
	}

	result.Stdout = stdout.String()
	result.Stderr = stderr.String()

	return result
}

// AssertFailureModesExitNonZero runs each argument set against a built binary
// and asserts the process fails. It is the only layer that can prove
// ExecuteAndExit actually reached os.Exit with a failure code.
func AssertFailureModesExitNonZero(t *testing.T, binary string, cases [][]string) {
	t.Helper()

	if len(cases) == 0 {
		t.Fatal("AssertFailureModesExitNonZero: no cases")
	}

	for _, args := range cases {
		t.Run(args2name(args), func(t *testing.T) {
			result := RunBinary(t, binary, args...)
			if result.Signaled {
				t.Fatalf("%v: process died by signal, want a controlled failure", args)
			}

			if result.Code == 0 {
				t.Errorf("%v: exited 0, want non-zero (stderr=%q)", args, result.Stderr)
			}
		})
	}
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
