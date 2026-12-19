package testutil_test

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/larsartmann/cmdguard/v5/pkg/testutil"
)

// exampleRunner is the structural exit seam every CLI[T] satisfies: hand the
// mapped code to the hook instead of calling os.Exit.
type exampleRunner struct{}

func (exampleRunner) ExecuteWithArgsToExit(_ context.Context, args []string, exit func(int)) error {
	if len(args) > 0 && args[0] == "ok" {
		return nil
	}

	exit(1)

	return errors.New("deploy failed")
}

// exampleMapper mirrors v5.ExitCode's fold: 0 for nil, 1 for a failure.
func exampleMapper(err error) int {
	if err == nil {
		return 0
	}

	return 1
}

// ExampleVerifyExitMatrix pins an exit contract from a harness that has no
// *testing.T — a Ginkgo spec asserts through the error-returning core — using
// the v5.1.0 import path.
func ExampleVerifyExitMatrix() {
	cases := []testutil.ExitCase{
		{Name: "success", Args: []string{"ok"}, WantCode: 0},
		{Name: "failure", Args: []string{"deploy"}, WantCode: 1},
	}

	fmt.Println(testutil.VerifyExitMatrix(context.Background(), exampleRunner{}, exampleMapper, cases))
	// Output: <nil>
}

// ExampleVerifyExitMatrix_mismatch shows the report of a broken row: the
// error names every mismatching case.
func ExampleVerifyExitMatrix_mismatch() {
	cases := []testutil.ExitCase{
		{Name: "wrong want", Args: []string{"deploy"}, WantCode: 42},
	}

	fmt.Println(testutil.VerifyExitMatrix(context.Background(), exampleRunner{}, exampleMapper, cases))
	// Output:
	// exit matrix: 1 of 1 case(s) failed:
	// wrong want: exit hook got 1, want 42 (err="deploy failed")
}

// ExampleVerifyDescribeContract pins the describe contract against a committed
// golden through the v5.1.0 import path; here the golden is written into a
// temp dir that stands in for a testdata directory.
func ExampleVerifyDescribeContract() {
	dir, err := os.MkdirTemp("", "cmdguard-testutil-example")
	if err != nil {
		fmt.Println(err)

		return
	}

	defer os.RemoveAll(dir)

	goldenPath := filepath.Join(dir, "describe.golden.json")

	if err := os.WriteFile(goldenPath, []byte(`{"schema_version":"1"}`), 0o600); err != nil {
		fmt.Println(err)

		return
	}

	// A consumer passes its CLI: it satisfies testutil.DescribeDescriber.
	var describer testutil.DescribeDescriber = exampleDescriber{}

	fmt.Println(testutil.VerifyDescribeContract(describer, goldenPath))
	// Output: <nil>
}

// exampleDescriber emits a fixed machine contract — the stand-in for a
// consumer's CLI[T], which satisfies testutil.DescribeDescriber too.
type exampleDescriber struct{}

func (exampleDescriber) WriteDescription(w io.Writer) error {
	_, err := io.WriteString(w, `{"schema_version":"1"}`)

	return err
}
