package testutil

import (
	"encoding/json/v2"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// updateGoldenEnv and updateExitGoldenEnv name the golden a re-executed child
// rewrites under -update-golden. The flag is process-wide, so the update
// path is exercised in a child test binary instead of flipping it under
// parallel tests.
const (
	updateGoldenEnv     = "CMDGUARD_TESTUTIL_UPDATE_GOLDEN"
	updateExitGoldenEnv = "CMDGUARD_TESTUTIL_UPDATE_EXIT_GOLDEN"
)

func init() { //nolint:gochecknoinits // the convention flag must be registered before testing's flag.Parse
	RegisterUpdateGoldensFlag()
}

// stubDescriber stands in for a CLI[T] whose contract the harness pins.
type stubDescriber struct {
	contract string
	err      error
}

func (d stubDescriber) WriteDescription(w io.Writer) error {
	if d.err != nil {
		return d.err
	}

	_, err := io.WriteString(w, d.contract)

	return err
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

// assertNotMentioned fails when a report names something it must not.
func assertNotMentioned(t *testing.T, err error, name string) {
	t.Helper()

	if err != nil && strings.Contains(err.Error(), name) {
		t.Errorf("error %q must not mention %q", err.Error(), name)
	}
}

// writeGoldenFile materializes golden content at a fresh temp path.
func writeGoldenFile(t *testing.T, name string, content []byte) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), name)

	if writeErr := os.WriteFile(path, content, goldenFilePerm); writeErr != nil {
		t.Fatalf("writing golden: %v", writeErr)
	}

	return path
}

// runUpdateChild re-executes this test binary with -update-golden and env
// set to value, so the process-wide flag is honored for real without
// touching it in this process.
func runUpdateChild(t *testing.T, env, value, test string) {
	t.Helper()

	cmd := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^"+test+"$", "-update-golden")
	cmd.Env = append(os.Environ(), env+"="+value)

	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("update-golden child failed: %v\n%s", err, out)
	}
}

// exitMatrixRows is the two-row matrix the golden tests pin.
func exitMatrixRows() []ExitCase {
	return []ExitCase{
		{Name: "success", Args: []string{"ok"}, WantCode: 0, WantErrIs: nil},
		{Name: "failure", Args: []string{"fail"}, WantCode: 1, WantErrIs: nil},
	}
}

// exitMatrixObservations is what fakeRunner{code: 1} yields for the rows.
func exitMatrixObservations() []ExitObservation {
	return []ExitObservation{
		{Name: "success", Code: 0, ErrorExitCode: 0, Err: ""},
		{Name: "failure", Code: 1, ErrorExitCode: 1, Err: "command failed"},
	}
}

func TestVerifyDescribeContract(t *testing.T) {
	t.Parallel()

	describeErr := errors.New("describe failed")

	tests := []struct {
		name   string
		cli    DescribeDescriber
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
			want: errNilDescriber,
			subs: []string{"AssertDescribeContract: nil DescribeDescriber"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			goldenPath := filepath.Join(t.TempDir(), "describe.golden.json")
			if tc.golden != "" {
				goldenPath = writeGoldenFile(t, "describe.golden.json", []byte(tc.golden))
			}

			err := VerifyDescribeContract(tc.cli, goldenPath)

			subs := make([]string, 0, len(tc.subs))
			for _, sub := range tc.subs {
				subs = append(subs, strings.ReplaceAll(sub, "{GOLDEN}", goldenPath))
			}

			assertFinding(t, err, tc.want, subs...)
		})
	}
}

func TestVerifyDescribeContractUpdateGolden(t *testing.T) {
	t.Parallel()

	const contract = `{"schema_version":"1"}`

	if goldenPath := os.Getenv(updateGoldenEnv); goldenPath != "" {
		if err := VerifyDescribeContract(stubDescriber{contract: contract}, goldenPath); err != nil {
			t.Fatalf("VerifyDescribeContract with -update-golden: %v", err)
		}

		return
	}

	goldenPath := filepath.Join(t.TempDir(), "nested", "describe.golden.json")

	runUpdateChild(t, updateGoldenEnv, goldenPath, t.Name())

	content, err := os.ReadFile(goldenPath)
	if err != nil {
		t.Fatalf("reading the rewritten golden: %v", err)
	}

	if string(content) != contract {
		t.Errorf("rewritten golden = %q, want the contract %q", content, contract)
	}

	// Without the flag the same call now passes against the rewritten file.
	assertFinding(t, VerifyDescribeContract(stubDescriber{contract: contract}, goldenPath), nil)
}

func TestVerifyExitMatrix(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		runner   ExitRunner
		mapper   ExitMapper
		cases    []ExitCase
		want     error
		subs     []string
		notSubs  []string
		notMatch error // the report mentions it, but errors.Is must stay false
	}{
		{
			name:   "every row holds",
			runner: fakeRunner{behavior: "failure", code: 1},
			mapper: fakeMapper,
			cases:  exitMatrixRows(),
		},
		{
			name:   "wrong want code",
			runner: fakeRunner{behavior: "failure", code: 1},
			mapper: fakeMapper,
			cases:  []ExitCase{{Name: "wrong want", Args: []string{"fail"}, WantCode: 42, WantErrIs: nil}},
			subs: []string{
				"exit matrix: 1 of 1 case(s) failed:",
				`wrong want: exit hook got 1, want 42 (err="command failed")`,
			},
		},
		{
			name:   "hook disagrees with the mapper",
			runner: fakeRunner{behavior: "failure", code: 1},
			mapper: func(error) int { return 7 },
			cases:  []ExitCase{{Name: "disagree", Args: []string{"fail"}, WantCode: 1, WantErrIs: nil}},
			subs:   []string{`disagree: hook code 1 != ExitCode(err) 7 (err="command failed")`},
		},
		{
			name:   "error identity mismatch",
			runner: fakeRunner{behavior: "failure", code: 1},
			mapper: fakeMapper,
			cases:  []ExitCase{{Name: "identity", Args: []string{"fail"}, WantCode: 1, WantErrIs: os.ErrNotExist}},
			subs:   []string{"identity: error command failed does not match file does not exist"},
			// A finding that reports the missing identity must not match it.
			notMatch: os.ErrNotExist,
		},
		{
			name:   "want success got error",
			runner: fakeRunner{behavior: "failure", code: 1},
			mapper: fakeMapper,
			cases:  []ExitCase{{Name: "want ok", Args: []string{"fail"}, WantCode: 0, WantErrIs: nil}},
			subs: []string{
				"want ok: want success, got error command failed",
				"want ok: successful run called the exit hook 1 time(s) with 1",
				`want ok: exit hook got 1, want 0 (err="command failed")`,
			},
		},
		{
			name:   "failing row never called the hook",
			runner: fakeRunner{behavior: "no-hook", code: 0},
			mapper: fakeMapper,
			cases:  []ExitCase{{Name: "no hook", Args: []string{"fail"}, WantCode: 1, WantErrIs: nil}},
			subs:   []string{"no hook: failing run called the exit hook 0 time(s), want exactly 1"},
		},
		{
			name: "no cases",
			want: errMatrixNoCases,
			subs: []string{"AssertExitMatrix: no cases"},
		},
		{
			name:   "nil mapper",
			mapper: nil,
			cases:  exitMatrixRows(),
			want:   errMatrixNilMapper,
			subs:   []string{"AssertExitMatrix: nil ExitMapper; pass the library's ExitCode"},
		},
		{
			name:   "nil runner",
			runner: nil,
			mapper: fakeMapper,
			cases:  exitMatrixRows(),
			want:   errMatrixNilRunner,
			subs:   []string{"AssertExitMatrix: nil ExitRunner; pass the CLI"},
		},
		{
			name:   "only the mismatching rows are named",
			runner: fakeRunner{behavior: "failure", code: 1},
			mapper: fakeMapper,
			cases: []ExitCase{
				{Name: "success", Args: []string{"ok"}, WantCode: 0, WantErrIs: nil},
				{Name: "broken", Args: []string{"fail"}, WantCode: 9, WantErrIs: nil},
				{Name: "failure", Args: []string{"fail"}, WantCode: 1, WantErrIs: nil},
			},
			subs:    []string{"exit matrix: 1 of 3 case(s) failed:", "broken: exit hook got 1, want 9"},
			notSubs: []string{"success:", "failure:"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			err := VerifyExitMatrix(t.Context(), tc.runner, tc.mapper, tc.cases)

			assertFinding(t, err, tc.want, tc.subs...)
			for _, name := range tc.notSubs {
				assertNotMentioned(t, err, name)
			}

			if tc.notMatch != nil && errors.Is(err, tc.notMatch) {
				t.Errorf(
					"error %v must not match %v: a finding reports the mismatch, it is not the mismatch",
					err,
					tc.notMatch,
				)
			}
		})
	}
}

func TestVerifyExitMatrixGolden(t *testing.T) {
	t.Parallel()

	committed, err := marshalExitObservations(exitMatrixObservations())
	if err != nil {
		t.Fatalf("marshalExitObservations: %v", err)
	}

	stale, err := marshalExitObservations([]ExitObservation{
		{Name: "stale", Code: 2, ErrorExitCode: 2, Err: "old taxonomy"},
	})
	if err != nil {
		t.Fatalf("marshalExitObservations: %v", err)
	}

	tests := []struct {
		name    string
		golden  []byte // committed golden content; nil leaves the file absent
		cases   []ExitCase
		want    error
		subs    []string
		notSubs []string
	}{
		{
			name:   "matching golden passes",
			golden: committed,
			cases:  exitMatrixRows(),
		},
		{
			name:   "drift reports the rendered rows",
			golden: stale,
			cases:  exitMatrixRows(),
			subs: []string{
				"exit-code matrix drifted from {GOLDEN}",
				"regenerate with: go test ./... -run <TestName> -update-golden",
				`"name": "failure"`,
				`"err": "command failed"`,
			},
			notSubs: []string{"stale"},
		},
		{
			name:  "missing golden carries the update hint",
			cases: exitMatrixRows(),
			subs:  []string{"golden {GOLDEN} missing; run with -update-golden to create it"},
		},
		{
			name: "a failing row is reported before the golden is read",
			cases: []ExitCase{
				{Name: "wrong want", Args: []string{"fail"}, WantCode: 42, WantErrIs: nil},
			},
			subs:    []string{"exit matrix: 1 of 1 case(s) failed:", "wrong want: exit hook got 1, want 42"},
			notSubs: []string{"missing"},
		},
		{
			name: "no cases",
			want: errMatrixNoCases,
			subs: []string{"AssertExitMatrix: no cases"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			goldenPath := filepath.Join(t.TempDir(), "exit_codes.json")
			if tc.golden != nil {
				goldenPath = writeGoldenFile(t, "exit_codes.json", tc.golden)
			}

			err := VerifyExitMatrixGolden(
				t.Context(),
				fakeRunner{behavior: "failure", code: 1},
				fakeMapper,
				tc.cases,
				goldenPath,
			)

			subs := make([]string, 0, len(tc.subs))
			for _, sub := range tc.subs {
				subs = append(subs, strings.ReplaceAll(sub, "{GOLDEN}", goldenPath))
			}

			assertFinding(t, err, tc.want, subs...)
			for _, name := range tc.notSubs {
				assertNotMentioned(t, err, name)
			}
		})
	}
}

func TestVerifyExitMatrixGoldenUpdateGolden(t *testing.T) {
	t.Parallel()

	runner := fakeRunner{behavior: "failure", code: 1}

	if goldenPath := os.Getenv(updateExitGoldenEnv); goldenPath != "" {
		if err := VerifyExitMatrixGolden(t.Context(), runner, fakeMapper, exitMatrixRows(), goldenPath); err != nil {
			t.Fatalf("VerifyExitMatrixGolden with -update-golden: %v", err)
		}

		return
	}

	goldenPath := filepath.Join(t.TempDir(), "nested", "exit_codes.json")

	runUpdateChild(t, updateExitGoldenEnv, goldenPath, t.Name())

	content, err := os.ReadFile(goldenPath)
	if err != nil {
		t.Fatalf("reading the rewritten golden: %v", err)
	}

	want, err := marshalExitObservations(exitMatrixObservations())
	if err != nil {
		t.Fatalf("marshalExitObservations: %v", err)
	}

	if string(content) != string(want) {
		t.Errorf("rewritten golden = %q, want %q", content, want)
	}

	// Without the flag the same call now passes against the rewritten file.
	assertFinding(t, VerifyExitMatrixGolden(t.Context(), runner, fakeMapper, exitMatrixRows(), goldenPath), nil)
}

func TestVerifyNonZeroExit(t *testing.T) {
	t.Parallel()

	boom := errors.New("boom")

	tests := []struct {
		name   string
		mapper ExitMapper
		err    error
		want   error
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
			want:   errNonZeroNoError,
			subs:   []string{"AssertNonZeroExit: expected an error, got nil"},
		},
		{
			name:   "nil mapper",
			mapper: nil,
			err:    boom,
			want:   errNonZeroNilMapper,
			subs:   []string{"AssertNonZeroExit: nil ExitMapper; pass the library's ExitCode"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			assertFinding(t, VerifyNonZeroExit(tc.mapper, tc.err), tc.want, tc.subs...)
		})
	}
}

func TestRunBinaryResult(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name         string
		binary       string
		args         []string
		wantCode     int
		wantSignaled bool
		wantOutput   string // substring of Stdout
		wantErr      error  // errors.Is target; nil means the run succeeded
		errSub       string
		posixOnly    bool
	}{
		{
			name:       "exit 0 is a result",
			binary:     os.Args[0],
			args:       []string{"-test.run=^$"},
			wantCode:   0,
			wantOutput: "PASS",
		},
		{
			name:     "a non-zero exit is a result",
			binary:   os.Args[0],
			args:     []string{"-test.run=^$", "-test.not-a-flag"},
			wantCode: 2,
		},
		{
			name:         "a signal death is a result",
			binary:       "sh",
			args:         []string{"-c", "kill -9 $$"},
			wantCode:     -1,
			wantSignaled: true,
			posixOnly:    true,
		},
		{
			name:    "a binary that cannot start is an error",
			binary:  filepath.Join(t.TempDir(), "missing-binary"),
			args:    []string{"deploy"},
			wantErr: exec.ErrNotFound,
			errSub:  "running ",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if tc.posixOnly && runtime.GOOS == "windows" {
				t.Skip("signals are POSIX-only")
			}

			result, err := RunBinaryResult(t.Context(), tc.binary, tc.args...)

			if tc.wantErr != nil {
				assertFinding(t, err, tc.wantErr, tc.errSub)

				return
			}

			if err != nil {
				t.Fatalf("RunBinaryResult: %v", err)
			}

			if result.Code != tc.wantCode {
				t.Errorf("Code = %d, want %d (stderr=%q)", result.Code, tc.wantCode, result.Stderr)
			}

			if result.Signaled != tc.wantSignaled {
				t.Errorf("Signaled = %v, want %v", result.Signaled, tc.wantSignaled)
			}

			if !strings.Contains(result.Stdout, tc.wantOutput) {
				t.Errorf("Stdout = %q, want it to contain %q", result.Stdout, tc.wantOutput)
			}
		})
	}
}

func TestCaptureDescribeContract(t *testing.T) {
	t.Parallel()

	t.Run("captures the fixture contract", func(t *testing.T) {
		t.Parallel()

		contract, err := CaptureDescribeContract(t.Context(), buildDescribeFixture(t))
		if err != nil {
			t.Fatalf("CaptureDescribeContract: %v", err)
		}

		var doc struct {
			Name string `json:"name"`
		}

		if err := json.Unmarshal([]byte(contract), &doc); err != nil {
			t.Fatalf("describe output is not valid JSON: %v\n%s", err, contract)
		}

		if doc.Name != "fixtureapp" {
			t.Errorf("name = %q, want fixtureapp", doc.Name)
		}
	})

	t.Run("a failing describe is an error", func(t *testing.T) {
		t.Parallel()

		if runtime.GOOS == "windows" {
			t.Skip("needs a POSIX shell")
		}

		_, err := CaptureDescribeContract(t.Context(), "sh")

		assertFinding(t, err, nil, "sh describe: ")
	})

	t.Run("a binary that cannot start is an error", func(t *testing.T) {
		t.Parallel()

		missing := filepath.Join(t.TempDir(), "missing-binary")

		_, err := CaptureDescribeContract(t.Context(), missing)

		assertFinding(t, err, exec.ErrNotFound, missing+" describe: ")
	})
}

func TestVerifyFailureModesExitNonZero(t *testing.T) {
	t.Parallel()

	binary := buildExitFixture(t)

	t.Run("every failure mode passes", func(t *testing.T) {
		t.Parallel()

		err := VerifyFailureModesExitNonZero(t.Context(), binary, [][]string{
			{"fail"},
			{"exit42"},
			{"foreign256"},
			{"timeout"},
		})

		assertFinding(t, err, nil)
	})

	t.Run("a green case is named and the others are not", func(t *testing.T) {
		t.Parallel()

		err := VerifyFailureModesExitNonZero(t.Context(), binary, [][]string{
			{"fail"},
			{"ok"},
			{"exit42"},
		})

		assertFinding(t, err, nil, "failure-mode sweep: 1 of 3 case(s) failed:", "ok: exited 0, want non-zero")
		assertNotMentioned(t, err, "exit42:")
	})

	t.Run("no cases", func(t *testing.T) {
		t.Parallel()

		assertFinding(t, VerifyFailureModesExitNonZero(t.Context(), binary, nil), errSweepNoCases)
	})

	t.Run("a signal death is not a controlled failure", func(t *testing.T) {
		t.Parallel()

		if runtime.GOOS == "windows" {
			t.Skip("signals are POSIX-only")
		}

		err := VerifyFailureModesExitNonZero(t.Context(), "sh", [][]string{{"-c", "kill -9 $$"}})

		assertFinding(
			t,
			err,
			nil,
			"failure-mode sweep: 1 of 1 case(s) failed:",
			"process died by signal, want a controlled failure",
		)
	})

	t.Run("a binary that cannot start is reported per case", func(t *testing.T) {
		t.Parallel()

		missing := filepath.Join(t.TempDir(), "missing-binary")

		err := VerifyFailureModesExitNonZero(t.Context(), missing, [][]string{{"deploy"}, {"run"}})

		assertFinding(t, err, exec.ErrNotFound, "failure-mode sweep: 2 of 2 case(s) failed:", "running ")
	})
}
