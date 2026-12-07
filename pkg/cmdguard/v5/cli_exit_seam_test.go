package v5

import (
	"context"
	"errors"
	"os"
	"slices"
	"syscall"
	"testing"

	"github.com/larsartmann/cmdguard/v5/pkg/testutil"
)

// recordExitCodes returns an exit hook that records every code it receives.
func recordExitCodes() (func(int), *[]int) {
	codes := &[]int{}

	return func(code int) {
		*codes = append(*codes, code)
	}, codes
}

func newSeamCLI(t *testing.T, run func() error) *CLI[testConfig] {
	t.Helper()

	cli, err := NewCLI("test", "Test", testConfig{}, WithFang(false))
	testutil.AssertNoError(t, err)

	cmd, err := NewCommand(
		"run",
		NoFlags{},
		func(_ context.Context, _ *testConfig, _ NoFlags) error { return run() },
		WithShort("run the seam test command"),
	)
	testutil.AssertNoError(t, err)
	testutil.AssertNoError(t, AddCommand(cli, cmd))

	return cli
}

func TestExecuteToExitHook(t *testing.T) {
	t.Parallel()

	t.Run("success never calls the exit hook", func(t *testing.T) {
		t.Parallel()

		cli := newSeamCLI(t, func() error { return nil })

		exit, codes := recordExitCodes()

		err := cli.ExecuteWithArgsToExit(context.Background(), []string{"run"}, exit)
		testutil.AssertNoError(t, err)
		testutil.AssertEqual(t, len(*codes), 0)
	})

	t.Run("ExitError delivers its code and the error", func(t *testing.T) {
		t.Parallel()

		cli := newSeamCLI(t, func() error {
			exitErr, err := NewExitError(42, errors.New("custom failure"))
			testutil.AssertNoError(t, err)

			return exitErr
		})

		exit, codes := recordExitCodes()

		err := cli.ExecuteWithArgsToExit(context.Background(), []string{"run"}, exit)
		testutil.AssertExpectedError(t, err)
		if !slices.Equal(*codes, []int{42}) {
			t.Fatalf("exit codes = %v, want [42]", *codes)
		}
	})

	t.Run("plain error maps to 1", func(t *testing.T) {
		t.Parallel()

		cli := newSeamCLI(t, func() error { return errors.New("plain failure") })

		exit, codes := recordExitCodes()

		err := cli.ExecuteWithArgsToExit(context.Background(), []string{"run"}, exit)
		testutil.AssertExpectedError(t, err)
		if !slices.Equal(*codes, []int{1}) {
			t.Fatalf("exit codes = %v, want [1]", *codes)
		}
	})

	t.Run("nil hook is tolerated", func(t *testing.T) {
		t.Parallel()

		cli := newSeamCLI(t, func() error { return errors.New("plain failure") })

		err := cli.ExecuteWithArgsToExit(context.Background(), []string{"run"}, nil)
		testutil.AssertExpectedError(t, err)
	})

	t.Run("ExecuteToExit mirrors ExecuteWithArgsToExit", func(t *testing.T) {
		t.Parallel()

		cli := newSeamCLI(t, func() error {
			exitErr, err := NewExitError(7, errors.New("seven"))
			testutil.AssertNoError(t, err)

			return exitErr
		})

		cli.rootCmd.SetArgs([]string{"run"})

		exit, codes := recordExitCodes()

		err := cli.ExecuteToExit(context.Background(), exit)
		testutil.AssertExpectedError(t, err)
		if !slices.Equal(*codes, []int{7}) {
			t.Fatalf("exit codes = %v, want [7]", *codes)
		}
	})
}

func TestExitCodeRepeatedExecute(t *testing.T) {
	t.Parallel()

	cli, err := NewCLI(
		"test", "Test", testConfig{},
		WithFang(false),
		WithExitCodePolicy(ExitCodePolicy{
			OnTimeout: 124,
			ByClass:   map[string]int{"flag": 2},
			OnCancel:  map[os.Signal]int{syscall.SIGINT: 130},
		}),
	)
	testutil.AssertNoError(t, err)

	failing, err := NewCommand(
		"fail42",
		NoFlags{},
		func(_ context.Context, _ *testConfig, _ NoFlags) error {
			exitErr, exitErrErr := NewExitError(42, errors.New("repeated failure"))
			testutil.AssertNoError(t, exitErrErr)

			return exitErr
		},
		WithShort("fail with 42"),
	)
	testutil.AssertNoError(t, err)
	testutil.AssertNoError(t, AddCommand(cli, failing))

	ok, err := NewCommand(
		"ok",
		NoFlags{},
		func(_ context.Context, _ *testConfig, _ NoFlags) error { return nil },
		WithShort("succeed"),
	)
	testutil.AssertNoError(t, err)
	testutil.AssertNoError(t, AddCommand(cli, ok))

	exit, codes := recordExitCodes()

	for _, args := range [][]string{{"fail42"}, {"ok"}, {"fail42"}} {
		runErr := cli.ExecuteWithArgsToExit(context.Background(), args, exit)
		if args[0] == "ok" {
			testutil.AssertNoError(t, runErr)
		} else {
			testutil.AssertExpectedError(t, runErr)
		}
	}

	if !slices.Equal(*codes, []int{42, 42}) {
		t.Errorf("exit codes across repeated runs = %v, want [42 42]", *codes)
	}
}
