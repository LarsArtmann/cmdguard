package testutil_test

import (
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/larsartmann/cmdguard/core/testutil"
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

// exampleDescriber emits a fixed machine contract.
type exampleDescriber struct{}

func (exampleDescriber) WriteDescription(w io.Writer) error {
	_, err := io.WriteString(w, `{"schema_version":"1"}`)

	return err
}

// commitGolden writes a committed golden into a fresh temp dir — the
// stand-in for a consumer's testdata directory — and returns its path.
func commitGolden(name, content string) (string, error) {
	dir, err := os.MkdirTemp("", "cmdguard-testutil-example")
	if err != nil {
		return "", fmt.Errorf("creating a temp dir: %w", err)
	}

	path := filepath.Join(dir, name)

	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		return "", fmt.Errorf("writing the golden: %w", err)
	}

	return path, nil
}

// buildFixture compiles the describe fixture CLI the package's tests use
// too; a consumer passes the path of the CLI it just built instead.
func buildFixture() (string, error) {
	dir, err := os.MkdirTemp("", "cmdguard-testutil-example")
	if err != nil {
		return "", fmt.Errorf("creating a temp dir: %w", err)
	}

	binary := filepath.Join(dir, "fixtureapp")
	if runtime.GOOS == "windows" {
		binary += ".exe"
	}

	out, err := exec.CommandContext(context.Background(), "go", "build", "-o", binary, "./testdata/describeapp").
		CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("building the fixture: %w\n%s", err, out)
	}

	return binary, nil
}

func ExampleVerifyDescribeContract() {
	// A Ginkgo spec has no *testing.T, so it pins the contract through the
	// error-returning core and lets Gomega report the drift:
	//
	//	It("pins the describe contract", func() {
	//		Expect(testutil.VerifyDescribeContract(cli, "testdata/describe.golden.json")).To(Succeed())
	//	})
	goldenPath, err := commitGolden("describe.golden.json", `{"schema_version":"1"}`)
	if err != nil {
		fmt.Println(err)

		return
	}

	defer os.RemoveAll(filepath.Dir(goldenPath))

	fmt.Println(testutil.VerifyDescribeContract(exampleDescriber{}, goldenPath))
	// Output: <nil>
}

func ExampleVerifyDescribeContract_drift() {
	goldenPath, err := commitGolden("describe.golden.json", `{"schema_version":"0"}`)
	if err != nil {
		fmt.Println(err)

		return
	}

	defer os.RemoveAll(filepath.Dir(goldenPath))

	drift := testutil.VerifyDescribeContract(exampleDescriber{}, goldenPath)
	if drift == nil {
		fmt.Println("no drift")

		return
	}

	// The report names the golden and the command that regenerates it.
	fmt.Println(strings.Replace(drift.Error(), goldenPath, "<golden>", 1))
	// Output:
	// describe contract drifted from <golden>
	// regenerate with: go test ./... -run TestDescribeContract -update-golden
}

func ExampleVerifyExitMatrix() {
	// A Ginkgo spec has no *testing.T, so it asserts through the
	// error-returning core and lets Gomega report every broken row:
	//
	//	It("keeps the exit contract", func() {
	//		Expect(testutil.VerifyExitMatrix(ctx, cli, v5.ExitCode, cases)).To(Succeed())
	//	})
	cases := []testutil.ExitCase{
		{Name: "success", Args: []string{"ok"}, WantCode: 0, WantErrIs: nil},
		{Name: "failure", Args: []string{"deploy"}, WantCode: 1, WantErrIs: nil},
	}

	fmt.Println(testutil.VerifyExitMatrix(context.Background(), exampleRunner{}, exampleMapper, cases))
	// Output: <nil>
}

func ExampleVerifyExitMatrix_mismatch() {
	cases := []testutil.ExitCase{
		{Name: "wrong want", Args: []string{"deploy"}, WantCode: 42, WantErrIs: nil},
	}

	// The error names every mismatching case.
	fmt.Println(testutil.VerifyExitMatrix(context.Background(), exampleRunner{}, exampleMapper, cases))
	// Output:
	// exit matrix: 1 of 1 case(s) failed:
	// wrong want: exit hook got 1, want 42 (err="deploy failed")
}

func ExampleVerifyExitMatrixGolden() {
	// A Ginkgo spec commits the observed codes as a golden:
	//
	//	It("pins the exit-code taxonomy", func() {
	//		Expect(testutil.VerifyExitMatrixGolden(ctx, cli, v5.ExitCode, cases, "testdata/exit_codes.json")).To(Succeed())
	//	})
	//
	// The harness itself writes the golden under -update-golden.
	goldenPath, err := commitGolden("exit_codes.json", `[
  {
    "name": "success",
    "code": 0,
    "error_exit_code": 0
  },
  {
    "name": "failure",
    "code": 1,
    "error_exit_code": 1,
    "err": "deploy failed"
  }
]
`)
	if err != nil {
		fmt.Println(err)

		return
	}

	defer os.RemoveAll(filepath.Dir(goldenPath))

	cases := []testutil.ExitCase{
		{Name: "success", Args: []string{"ok"}, WantCode: 0, WantErrIs: nil},
		{Name: "failure", Args: []string{"deploy"}, WantCode: 1, WantErrIs: nil},
	}

	fmt.Println(
		testutil.VerifyExitMatrixGolden(context.Background(), exampleRunner{}, exampleMapper, cases, goldenPath),
	)
	// Output: <nil>
}

func ExampleVerifyNonZeroExit() {
	// A handler-level check that already holds the error but no CLI:
	//
	//	Expect(testutil.VerifyNonZeroExit(v5.ExitCode, err)).To(Succeed())
	boom := errors.New("deploy failed")

	fmt.Println(testutil.VerifyNonZeroExit(exampleMapper, boom))
	fmt.Println(testutil.VerifyNonZeroExit(func(error) int { return 0 }, boom))
	// Output:
	// <nil>
	// error deploy failed maps to exit 0; a failure must never look like success
}

func ExampleRunBinaryResult() {
	// The process layer, for a spec that runs the built CLI:
	//
	//	result, err := testutil.RunBinaryResult(ctx, binary, "deploy")
	//	Expect(err).NotTo(HaveOccurred())
	//	Expect(result.Code).To(Equal(1))
	binary, err := buildFixture()
	if err != nil {
		fmt.Println(err)

		return
	}

	defer os.RemoveAll(filepath.Dir(binary))

	result, err := testutil.RunBinaryResult(context.Background(), binary, "deploy")

	fmt.Println("code:", result.Code, "signaled:", result.Signaled, "err:", err)
	// Output: code: 1 signaled: false err: <nil>
}

func ExampleCaptureDescribeContract() {
	// The CI-side capture for a CLI that is exercised as a process:
	//
	//	contract, err := testutil.CaptureDescribeContract(ctx, binary)
	//	Expect(err).NotTo(HaveOccurred())
	binary, err := buildFixture()
	if err != nil {
		fmt.Println(err)

		return
	}

	defer os.RemoveAll(filepath.Dir(binary))

	contract, err := testutil.CaptureDescribeContract(context.Background(), binary)
	if err != nil {
		fmt.Println(err)

		return
	}

	var doc struct {
		Name string `json:"name"`
	}

	if err := json.Unmarshal([]byte(contract), &doc); err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("contract of", doc.Name)
	// Output: contract of fixtureapp
}

func ExampleVerifyFailureModesExitNonZero() {
	// The only layer that proves os.Exit was reached with a failure code:
	//
	//	Expect(testutil.VerifyFailureModesExitNonZero(ctx, binary, failureArgs)).To(Succeed())
	binary, err := buildFixture()
	if err != nil {
		fmt.Println(err)

		return
	}

	defer os.RemoveAll(filepath.Dir(binary))

	failureArgs := [][]string{{"nope"}, {"greet", "--bogus"}}

	fmt.Println(testutil.VerifyFailureModesExitNonZero(context.Background(), binary, failureArgs))
	fmt.Println(testutil.VerifyFailureModesExitNonZero(context.Background(), binary, [][]string{{"greet"}}))
	// Output:
	// <nil>
	// failure-mode sweep: 1 of 1 case(s) failed:
	// greet: exited 0, want non-zero (stderr="")
}
