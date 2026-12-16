package v5

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"testing"

	"charm.land/fang/v2"
	output "github.com/larsartmann/go-output"

	"github.com/larsartmann/cmdguard/v5/pkg/testutil"
)

// newFailingCLI builds a one-command CLI whose handler fails with a hinted
// sentinel error.
func newFailingCLI(t *testing.T, opts ...CLIOption) *CLI[testConfig] {
	t.Helper()

	cliOpts := append([]CLIOption{WithFang(false)}, opts...)

	cli, err := NewCLI("app", "App", testConfig{}, cliOpts...)
	testutil.AssertNoError(t, err)

	cmd, err := NewCommand(
		"fail",
		NoFlags{},
		func(_ context.Context, _ *testConfig, _ NoFlags) error {
			return fmt.Errorf("%w: name", ErrRequiredFlag)
		},
		WithShort("Fail on purpose"),
	)
	testutil.AssertNoError(t, err)
	testutil.AssertNoError(t, AddCommand(cli, cmd))

	return cli
}

func TestExecute_PrintsHintWhenFangDisabled(t *testing.T) {
	t.Parallel()

	cli := newFailingCLI(t)

	var stderr bytes.Buffer

	cli.RootCommand().SetErr(&stderr)

	err := cli.ExecuteWithArgs(context.Background(), []string{"fail"})
	if err == nil {
		t.Fatal("expected the command error")
	}

	assertStringContains(t, stderr.String(), "Hint: "+ErrorHint(ErrRequiredFlag))
}

func TestExecute_SuppressesHintWhenDisabled(t *testing.T) {
	t.Parallel()

	cli := newFailingCLI(t, WithoutErrorHints())

	var stderr bytes.Buffer

	cli.RootCommand().SetErr(&stderr)

	err := cli.ExecuteWithArgs(context.Background(), []string{"fail"})
	if err == nil {
		t.Fatal("expected the command error")
	}

	assertStringContains(t, stderr.String(), "required flag not set")

	if bytes.Contains(stderr.Bytes(), []byte("Hint: ")) {
		t.Errorf("expected no hint line, got: %s", stderr.String())
	}
}

func TestWriteErrorWithHint_AppendsHint(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer

	writeErrorWithHint(&buf, fang.Styles{}, fmt.Errorf("%w: name", ErrRequiredFlag))

	assertStringContains(t, buf.String(), "required flag not set")
	assertStringContains(t, buf.String(), "Hint: "+ErrorHint(ErrRequiredFlag))
}

func TestWriteErrorWithHint_NoHintForUnknownError(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer

	writeErrorWithHint(&buf, fang.Styles{}, errors.New("something unexpected"))

	assertStringContains(t, buf.String(), "something unexpected")

	if bytes.Contains(buf.Bytes(), []byte("Hint: ")) {
		t.Errorf("expected no hint for an unknown error, got: %s", buf.String())
	}
}


