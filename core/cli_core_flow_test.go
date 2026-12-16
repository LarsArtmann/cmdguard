package core_test

import (
	"context"
	"testing"

	core "github.com/larsartmann/cmdguard/core"
)

func TestCLIFlowContext(t *testing.T) {
	t.Parallel()
	t.Run("FlowContext is nil before Execute", func(t *testing.T) {
		t.Parallel()

		cli, err := core.NewCLI("test", "Test", testCLIConfig{})
		if err != nil {
			t.Fatalf("NewCLI failed: %v", err)
		}

		if cli.FlowContext() != nil {
			t.Error("FlowContext should be nil before Execute")
		}
	})

	t.Run("FlowContext is set after Execute", func(t *testing.T) {
		t.Parallel()

		cli, err := core.NewCLI("test", "Test", testCLIConfig{})
		if err != nil {
			t.Fatalf("NewCLI failed: %v", err)
		}

		cmd := newTestCLICommand[testCLIConfig](t, "run")

		err = core.AddCommand(cli, cmd)
		if err != nil {
			t.Fatalf("AddCommand failed: %v", err)
		}

		err = cli.ExecuteWithArgs(t.Context(), []string{"run"})
		if err != nil {
			t.Fatalf("ExecuteWithArgs failed: %v", err)
		}

		if cli.FlowContext() == nil {
			t.Error("FlowContext should not be nil after Execute")
		}
	})

	t.Run("FlowContext is root context", func(t *testing.T) {
		t.Parallel()

		cli, err := core.NewCLI("test", "Test", testCLIConfig{})
		if err != nil {
			t.Fatalf("NewCLI failed: %v", err)
		}

		cmd := newTestCLICommand[testCLIConfig](t, "run")

		err = core.AddCommand(cli, cmd)
		if err != nil {
			t.Fatalf("AddCommand failed: %v", err)
		}

		err = cli.ExecuteWithArgs(t.Context(), []string{"run"})
		if err != nil {
			t.Fatalf("ExecuteWithArgs failed: %v", err)
		}

		fc := cli.FlowContext()
		if fc == nil {
			t.Fatal("FlowContext is nil")
		}

		if !fc.IsRoot() {
			t.Error("FlowContext should be root after Execute")
		}
	})
}

func TestCLIFlowContextIntegration(t *testing.T) {
	t.Parallel()
	t.Run("command can access flow context", func(t *testing.T) {
		t.Parallel()

		cli, err := core.NewCLI("test", "Test", testCLIConfig{})
		if err != nil {
			t.Fatalf("NewCLI failed: %v", err)
		}

		var accessedFlowCtx bool

		cmd, err := core.NewCommand(
			"check",
			core.NoFlags{},
			func(ctx context.Context, _ *testCLIConfig, _ core.NoFlags) error {
				bfc, ok := core.GetBranchingFlowContext(ctx)
				accessedFlowCtx = ok && bfc != nil

				return nil
			},
			core.WithShort("Check flow context"),
		)
		if err != nil {
			t.Fatalf("NewCommand failed: %v", err)
		}

		err = core.AddCommand(cli, cmd)
		if err != nil {
			t.Fatalf("AddCommand failed: %v", err)
		}

		err = cli.ExecuteWithArgs(t.Context(), []string{"check"})
		if err != nil {
			t.Fatalf("ExecuteWithArgs failed: %v", err)
		}

		if !accessedFlowCtx {
			t.Error("command should be able to access flow context")
		}
	})

	t.Run("flow context has correct root name", func(t *testing.T) {
		t.Parallel()

		cli, err := core.NewCLI("myapp", "My App", testCLIConfig{})
		if err != nil {
			t.Fatalf("NewCLI failed: %v", err)
		}

		cmd := newTestCLICommand[testCLIConfig](t, "run")

		err = core.AddCommand(cli, cmd)
		if err != nil {
			t.Fatalf("AddCommand failed: %v", err)
		}

		err = cli.ExecuteWithArgs(t.Context(), []string{"run"})
		if err != nil {
			t.Fatalf("ExecuteWithArgs failed: %v", err)
		}

		fc := cli.FlowContext()
		if fc == nil {
			t.Fatal("FlowContext is nil")
		}

		if fc.PathString() != "" {
			t.Errorf("root path should be empty, got %q", fc.PathString())
		}
	})
}
