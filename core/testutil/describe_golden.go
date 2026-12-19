package testutil

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"testing"
)

// DescribeDescriber is the slice of *v5.CLI[T] the harness needs. Structural
// on purpose: consumers keep their concrete CLI[T] type at the call site.
type DescribeDescriber interface {
	WriteDescription(w io.Writer) error
}

// errNilDescriber reports a contract check without a CLI to describe.
var errNilDescriber error = errors.New("AssertDescribeContract: nil DescribeDescriber")

// describeDriftFormat is the drift report of the describe contract: the
// golden path and the command that regenerates it.
const describeDriftFormat = "describe contract drifted from %s\n" +
	"regenerate with: go test ./... -run TestDescribeContract -update-golden"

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
func VerifyDescribeContract(cli DescribeDescriber, goldenPath string) error {
	if cli == nil {
		return errNilDescriber
	}

	var buf bytes.Buffer
	if err := cli.WriteDescription(&buf); err != nil {
		return fmt.Errorf("WriteDescription: %w", err)
	}

	matched, err := compareGolden(buf.Bytes(), goldenPath)
	if err != nil {
		return err
	}

	if !matched {
		return finding(describeDriftFormat, goldenPath)
	}

	return nil
}

// AssertDescribeContract fails the test when the CLI's machine contract
// (the `describe` JSON) drifts from the committed golden file. With
// -update-golden it rewrites the golden instead.
//
// The golden captures the FULL command tree: every command's flags, env
// names, defaults, required/secret markers, and the schema version. A
// consumer CI runs one line per CLI:
//
//	testutil.AssertDescribeContract(t, cli, "testdata/describe.json")
func AssertDescribeContract(t *testing.T, cli DescribeDescriber, goldenPath string) {
	t.Helper()

	if err := VerifyDescribeContract(cli, goldenPath); err != nil {
		failFatal(t, err)
	}
}

// CaptureDescribeContract is the error-returning core of
// DescribeContractFromBinary: it runs a built CLI binary with its hidden
// `describe` command and returns the JSON contract — the CI-side capture
// for consumers whose CLI is exercised as a process, not a library.
func CaptureDescribeContract(ctx context.Context, binary string) (string, error) {
	out, err := exec.CommandContext(ctx, binary, "describe").Output()
	if err != nil {
		return "", fmt.Errorf("%s describe: %w", binary, withNotFound(err))
	}

	return string(out), nil
}

// DescribeContractFromBinary runs a built CLI binary with its hidden
// `describe` command and returns the JSON contract — the CI-side capture
// for consumers whose CLI is exercised as a process, not a library.
func DescribeContractFromBinary(t *testing.T, binary string) string {
	t.Helper()

	contract, err := CaptureDescribeContract(t.Context(), binary)
	if err != nil {
		failFatal(t, err)
	}

	return contract
}
