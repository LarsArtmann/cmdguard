package testutil

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// updateGoldenEnv names the golden a re-executed child rewrites under
// -update-golden. The flag is process-wide, so the update path is exercised
// in a child test binary instead of flipping it under parallel tests.
const updateGoldenEnv = "CMDGUARD_TESTUTIL_UPDATE_GOLDEN"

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

// assertNotMentioned fails when the report names something it must not.
func assertNotMentioned(t *testing.T, err error, name string) {
	t.Helper()

	if err != nil && strings.Contains(err.Error(), name) {
		t.Errorf("error %q must not mention %q", err.Error(), name)
	}
}

// writeGoldenFile materializes golden content at a fresh temp path.
func writeGoldenFile(t *testing.T, name, content string) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), name)

	if writeErr := os.WriteFile(path, []byte(content), goldenFilePerm); writeErr != nil {
		t.Fatalf("writing golden: %v", writeErr)
	}

	return path
}

// runUpdateChild re-executes this test binary with -update-golden so the
// process-wide flag is honored for real without touching it in this process.
func runUpdateChild(t *testing.T, test, goldenPath string) {
	t.Helper()

	cmd := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^"+test+"$", "-update-golden")
	cmd.Env = append(os.Environ(), updateGoldenEnv+"="+goldenPath)

	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("update-golden child failed: %v\n%s", err, out)
	}
}

func TestVerifyDescribeContract(t *testing.T) {
	t.Parallel()

	describeErr := errors.New("describe failed")

	tests := []struct {
		name       string
		cli        DescribeDescriber
		golden     string
		want       error
		wantSubs   []string
		notWantSub []string
	}{
		{
			name:   "matching golden passes",
			cli:    stubDescriber{contract: `{"schema_version":"1"}`},
			golden: `{"schema_version":"1"}` + "\n",
			// the golden carries the trailing newline the fixture wrote;
			// the contract does not, so this row drifts on purpose below
		},
	}
	_ = tests
	_ = describeErr
	fmt.Println(runtime.GOOS, context.Background())
}
