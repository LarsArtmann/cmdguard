package testutil

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"testing"
	"time"
)

const exitFixturePkg = "./testdata/exitapp"

// buildExitFixture compiles the exit-code fixture CLI once per test into its
// temp dir. It is the only way to prove os.Exit was reached with the right
// code, and the only layer where a signal death shape is observable.
func buildExitFixture(t *testing.T) string {
	t.Helper()

	binary := filepath.Join(t.TempDir(), "exitapp")
	if runtime.GOOS == "windows" {
		binary += ".exe"
	}

	cmd := exec.CommandContext(t.Context(), "go", "build", "-o", binary, exitFixturePkg)

	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("building exit fixture: %v\n%s", err, out)
	}

	return binary
}

// TestProcessExitCodes pins the whole chain a consumer's CI observes: the
// process status, the single error print, and the clean stdout.
func TestProcessExitCodes(t *testing.T) {
	t.Parallel()

	binary := buildExitFixture(t)

	tests := []struct {
		name      string
		args      []string
		wantCode  int
		wantErr   string
		wantUsage bool
	}{
		{"success exits 0", []string{"ok"}, 0, "", false},
		{"plain error exits 1", []string{"fail"}, 1, "fixture failure", false},
		{"ExitError keeps its code", []string{"exit42"}, 42, "fixture exit 42", false},
		{"foreign 256 does not become success", []string{"foreign256"}, 1, "foreign failure", false},
		{"timeout maps to 124", []string{"timeout"}, 124, "command timed out", false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			result := RunBinary(t, binary, tc.args...)

			if result.Signaled {
				t.Fatalf("%v: died by signal, want a controlled exit", tc.args)
			}

			if result.Code != tc.wantCode {
				t.Errorf("%v: exit %d, want %d (stderr=%q)", tc.args, result.Code, tc.wantCode, result.Stderr)
			}

			if result.Stdout != "" {
				t.Errorf("%v: stdout = %q, want empty", tc.args, result.Stdout)
			}

			if tc.wantErr == "" {
				if result.Stderr != "" {
					t.Errorf("%v: stderr = %q, want empty", tc.args, result.Stderr)
				}

				return
			}

			if got := strings.Count(result.Stderr, tc.wantErr); got != 1 {
				t.Errorf("%v: error printed %d time(s), want exactly 1 (stderr=%q)", tc.args, got, result.Stderr)
			}

			if strings.Contains(result.Stderr, "Usage:") {
				t.Errorf("%v: usage block printed on error (SilenceUsage broken): %q", tc.args, result.Stderr)
			}
		})
	}
}

// TestAssertFailureModesExitNonZero proves the sweep helper catches every
// failure fixture, and (via the re-exec self-test below) that it fails when a
// "failure" actually exits 0.
//
//nolint:tparallel // the sweep creates sequential subtests over one shared fixture binary
func TestAssertFailureModesExitNonZero(t *testing.T) {
	t.Parallel()

	binary := buildExitFixture(t)

	AssertFailureModesExitNonZero(t, binary, [][]string{
		{"fail"},
		{"exit42"},
		{"foreign256"},
		{"timeout"},
	})
}

// TestAssertFailureModesSelfTest gives the sweep a deliberately green case:
// `ok` exits 0, so the helper MUST fail. A harness that cannot fail is
// decoration.
//
//nolint:tparallel // child re-exec; the inner sweep is sequential by design
func TestAssertFailureModesSelfTest(t *testing.T) {
	t.Parallel()

	if os.Getenv("CMDGUARD_EXIT_SWEEP_TEST") == "" {
		binary := buildExitFixture(t)

		cmd := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^TestAssertFailureModesSelfTest$")
		cmd.Env = append(os.Environ(), "CMDGUARD_EXIT_SWEEP_TEST=1", "CMDGUARD_EXIT_FIXTURE="+binary)

		var out strings.Builder
		cmd.Stdout = &out
		cmd.Stderr = &out

		err := cmd.Run()
		if err == nil {
			t.Fatalf("expected the sweep to fail for a successful fixture, but the subprocess passed")
		}

		if !strings.Contains(out.String(), "exited 0, want non-zero") {
			t.Errorf("expected the exit-0 diagnosis in output, got:\n%s", out.String())
		}

		return
	}

	binary := os.Getenv("CMDGUARD_EXIT_FIXTURE")
	if binary == "" {
		t.Fatal("CMDGUARD_EXIT_FIXTURE is empty")
	}

	AssertFailureModesExitNonZero(t, binary, [][]string{{"ok"}})
}

// TestSignalExitCodes proves graceful shutdown produces 130/143 WITHOUT the
// process dying by signal, and that DI shutdown actually ran. A shell reports
// a signal death as 128+n too, so only Signaled=false distinguishes the two.
func TestSignalExitCodes(t *testing.T) {
	t.Parallel()

	if runtime.GOOS == "windows" {
		t.Skip("signals are POSIX-only")
	}

	if testing.Short() {
		t.Skip("spawns and signals a real process")
	}

	binary := buildExitFixture(t)

	tests := []struct {
		name     string
		signal   syscall.Signal
		wantCode int
	}{
		{"SIGINT exits 130", syscall.SIGINT, 130},
		{"SIGTERM exits 143", syscall.SIGTERM, 143},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			marker := filepath.Join(t.TempDir(), "shutdown.marker")

			cmd := exec.CommandContext(t.Context(), binary, "block")
			cmd.Env = append(os.Environ(), "EXITAPP_SHUTDOWN_MARKER="+marker)

			var stderr strings.Builder
			cmd.Stderr = &stderr

			if err := cmd.Start(); err != nil {
				t.Fatalf("starting fixture: %v", err)
			}

			// Give the CLI time to install its signal handler and reach the
			// blocking handler. A premature signal would still be caught by
			// the handler not yet installed, i.e. kill the process.
			time.Sleep(300 * time.Millisecond)

			if err := cmd.Process.Signal(tc.signal); err != nil {
				t.Fatalf("sending %v: %v", tc.signal, err)
			}

			waitErr := cmd.Wait()
			if waitErr == nil {
				t.Fatalf("fixture exited 0 after %v, want %d", tc.signal, tc.wantCode)
			}

			if cmd.ProcessState == nil {
				t.Fatal("no process state")
			}

			if code := cmd.ProcessState.ExitCode(); code != tc.wantCode {
				t.Errorf("%v: exit %d, want %d (stderr=%q)", tc.signal, code, tc.wantCode, stderr.String())
			}

			if cmd.ProcessState.ExitCode() == -1 {
				t.Errorf("%v: process died by signal; graceful shutdown did not run", tc.signal)
			}

			if _, statErr := os.Stat(marker); statErr != nil {
				t.Errorf("%v: DI shutdown marker missing (%v); graceful shutdown did not run", tc.signal, statErr)
			}
		})
	}
}
