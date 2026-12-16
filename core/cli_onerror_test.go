package core_test

import (
	"context"
	"errors"
	"testing"

	core "github.com/larsartmann/cmdguard/core"
)

func TestWithOnError(t *testing.T) {
	t.Parallel()

	t.Run("fires on execution error", func(t *testing.T) {
		t.Parallel()

		var capturedErr error

		cli, err := core.NewCLI(
			"test", "Test CLI", testCLIConfig{},
			core.WithOnError(func(err error) {
				capturedErr = err
			}),
		)
		if err != nil {
			t.Fatalf("NewCLI failed: %v", err)
		}

		expectedErr := errors.New("boom")
		cmd, err := core.NewCommand(
			"fail",
			core.NoFlags{},
			func(_ context.Context, _ *testCLIConfig, _ core.NoFlags) error {
				return expectedErr
			},
			core.WithShort("Always fails"),
		)
		if err != nil {
			t.Fatalf("NewCommand failed: %v", err)
		}

		if err := core.AddCommand(cli, cmd); err != nil {
			t.Fatalf("AddCommand failed: %v", err)
		}

		ctx := t.Context()

		_ = cli.ExecuteWithArgs(ctx, []string{"fail"})

		if capturedErr == nil {
			t.Fatal("WithOnError callback was not invoked")
		}

		if !errors.Is(capturedErr, expectedErr) {
			t.Errorf("callback received wrong error: got %v, want %v", capturedErr, expectedErr)
		}
	})

	t.Run("does not fire on success", func(t *testing.T) {
		t.Parallel()

		called := false

		cli, err := core.NewCLI(
			"test", "Test CLI", testCLIConfig{},
			core.WithOnError(func(_ error) {
				called = true
			}),
		)
		if err != nil {
			t.Fatalf("NewCLI failed: %v", err)
		}

		cmd, err := core.NewCommand(
			"ok",
			core.NoFlags{},
			func(_ context.Context, _ *testCLIConfig, _ core.NoFlags) error {
				return nil
			},
			core.WithShort("Always succeeds"),
		)
		if err != nil {
			t.Fatalf("NewCommand failed: %v", err)
		}

		if err := core.AddCommand(cli, cmd); err != nil {
			t.Fatalf("AddCommand failed: %v", err)
		}

		ctx := t.Context()

		err = cli.ExecuteWithArgs(ctx, []string{"ok"})
		if err != nil {
			t.Fatalf("ExecuteWithArgs failed: %v", err)
		}

		if called {
			t.Error("WithOnError should not fire on successful execution")
		}
	})
}
