package testutil

import (
	"bytes"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

// goldenDirPerm is the permission of a directory created for a golden file.
const goldenDirPerm = 0o755

// goldenFilePerm is the permission of a golden file the harness writes.
const goldenFilePerm = 0o600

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
func RegisterUpdateGoldensFlag() {
	if flag.Lookup("update-golden") != nil {
		return
	}

	flag.Bool("update-golden", false, "rewrite the describe-contract goldens")
}

// updateGoldensRequested reports whether the binary's -update-golden flag is
// set, regardless of which package registered it.
func updateGoldensRequested() bool {
	f := flag.Lookup("update-golden")

	return f != nil && f.Value.String() == "true"
}

// writeGolden persists got at goldenPath, creating its parent directories.
func writeGolden(goldenPath string, got []byte) error {
	//nolint:gosec // G703: the golden path is chosen by the test, not by untrusted input
	if mkErr := os.MkdirAll(filepath.Dir(goldenPath), goldenDirPerm); mkErr != nil {
		return fmt.Errorf("creating golden dir: %w", mkErr)
	}

	//nolint:gosec // G703: the golden path is chosen by the test, not by untrusted input
	if writeErr := os.WriteFile(goldenPath, got, goldenFilePerm); writeErr != nil {
		return fmt.Errorf("writing golden: %w", writeErr)
	}

	return nil
}

// readGolden loads the committed golden at goldenPath. A missing file
// reports the -update-golden hint instead of the bare stat error.
func readGolden(goldenPath string) ([]byte, error) {
	//nolint:gosec // G703: the golden path is chosen by the test, not by untrusted input
	want, err := os.ReadFile(goldenPath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, finding("golden %s missing; run with -update-golden to create it", goldenPath)
		}

		return nil, fmt.Errorf("reading golden: %w", err)
	}

	return want, nil
}

// compareGolden applies the -update-golden convention to one golden. The
// flag makes it rewrite goldenPath with got and report a match; otherwise
// matched tells whether the committed golden equals got byte for byte. The
// caller owns the drift message.
func compareGolden(got []byte, goldenPath string) (bool, error) {
	if updateGoldensRequested() {
		return true, writeGolden(goldenPath, got)
	}

	want, err := readGolden(goldenPath)
	if err != nil {
		return false, err
	}

	return bytes.Equal(got, want), nil
}

// failFatal fails t with a finding's exact text. It formats with %s because
// t.Fatal would append a newline and double the trailing blank line of a
// finding that embeds rendered JSON.
func failFatal(t *testing.T, err error) {
	t.Helper()

	t.Fatalf("%s", err)
}

// finding renders one harness failure message as an error. A finding is a
// mismatch report, not a wrapped cause: it names the observed values, and
// wrapping the observed error would make errors.Is(finding, tc.WantErrIs)
// true for the very row that says the error does not match.
func finding(format string, args ...any) error {
	return fmt.Errorf(format, args...) //nolint:err113 // a finding reports a mismatch; there is no cause to wrap
}
