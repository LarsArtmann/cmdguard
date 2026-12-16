package core_test

import (
	"context"
	"testing"

	core "github.com/larsartmann/cmdguard/core"
)

func TestCLIExecute(t *testing.T) {
	t.Parallel()
	t.Run("executes command", func(t *testing.T) {
		t.Parallel()

		cli, err := core.NewCLI("test", "Test CLI", testCLIConfig{})
		if err != nil {
			t.Fatalf("NewCLI failed: %v", err)
		}

		executed := false
		cmd, err := core.NewCommand(
			"run",
			core.NoFlags{},
			func(_ context.Context, _ *testCLIConfig, _ core.NoFlags) error {
				executed = true

				return nil
			},
			core.WithShort("Run the command"),
		)
		if err != nil {
			t.Fatalf("NewCommand failed: %v", err)
		}

		err = core.AddCommand(cli, cmd)
		if err != nil {
			t.Fatalf("AddCommand failed: %v", err)
		}

		ctx := t.Context()

		err = cli.ExecuteWithArgs(ctx, []string{"run"})
		if err != nil {
			t.Fatalf("ExecuteWithArgs failed: %v", err)
		}

		if !executed {
			t.Error("command was not executed")
		}
	})
}
