package core_test

import (
	"context"
	"testing"

	core "github.com/larsartmann/cmdguard/core"
)

func TestInitializeErrorPaths(t *testing.T) {
	t.Parallel()
	t.Run("NewCLI with custom scope works", func(t *testing.T) {
		t.Parallel()

		scope := core.NewScope("custom")

		cli, err := core.NewCLI(
			"test", "Test CLI", testCLIConfig{},
			core.WithCLIScope(scope),
		)
		if err != nil {
			t.Fatalf("NewCLI with custom scope failed: %v", err)
		}

		if cli.Scope() != scope {
			t.Error("expected scope to be the custom scope")
		}
	})

	t.Run("AddCommand with nil pointer flags creates prototype", func(t *testing.T) {
		t.Parallel()

		cli, err := core.NewCLI("test", "Test CLI", testCLIConfig{})
		if err != nil {
			t.Fatalf("NewCLI failed: %v", err)
		}

		type ptrFlags struct {
			Name string `default:"test" flag:"name" help:"Name"`
		}

		cmd, err := core.NewCommand(
			"ptrcmd",
			&ptrFlags{},
			func(_ context.Context, _ *testCLIConfig, _ *ptrFlags) error {
				return nil
			},
			core.WithShort("Command with pointer flags"),
		)
		if err != nil {
			t.Fatalf("NewCommand failed: %v", err)
		}

		err = core.AddCommand(cli, cmd)
		if err != nil {
			t.Fatalf("AddCommand with nil pointer flags failed: %v", err)
		}
	})

	t.Run("AddCommand with nested subcommands", func(t *testing.T) {
		t.Parallel()

		cli, err := core.NewCLI("test", "Test CLI", testCLIConfig{})
		if err != nil {
			t.Fatalf("NewCLI failed: %v", err)
		}

		childCmd := newTestCLICommandWithShort[testCLIConfig](t, "child", "Child command")
		parentCmd := newTestParentCommand(
			t,
			"parent",
			"Parent command",
			"Parent command long description",
			childCmd,
		)

		err = core.AddCommand(cli, parentCmd)
		if err != nil {
			t.Fatalf("AddCommand with nested subcommands failed: %v", err)
		}
	})

	t.Run("AddCommand with command missing RunE and subcommands", func(t *testing.T) {
		t.Parallel()

		_, err := core.NewCommand[testCLIConfig](
			"norun", core.NoFlags{}, nil,
			core.WithShort("Command without RunE"),
		)
		if err == nil {
			t.Fatal("expected error for command without RunE and no subcommands")
		}
	})

	t.Run("AddCommand with empty Use field", func(t *testing.T) {
		t.Parallel()

		_, err := core.NewCommand(
			"",
			core.NoFlags{},
			noOpRunE[testCLIConfig],
		)
		if err == nil {
			t.Fatal("expected error for empty Use field")
		}
	})

	t.Run("AddCommand with flags containing multiple fields", func(t *testing.T) {
		t.Parallel()

		cli, err := core.NewCLI("test", "Test CLI", testCLIConfig{})
		if err != nil {
			t.Fatalf("NewCLI failed: %v", err)
		}

		type multiFlags struct {
			Name    string `default:"World" flag:"name"    help:"Name"`
			Count   int    `default:"1"     flag:"count"   help:"Count"`
			Verbose bool   `default:"false" flag:"verbose" help:"Verbose"`
		}

		cmd, err := core.NewCommand(
			"multi",
			multiFlags{},
			func(_ context.Context, _ *testCLIConfig, _ multiFlags) error {
				return nil
			},
			core.WithShort("Multi-flag command"),
		)
		if err != nil {
			t.Fatalf("NewCommand failed: %v", err)
		}

		err = core.AddCommand(cli, cmd)
		if err != nil {
			t.Fatalf("AddCommand with multiple flags failed: %v", err)
		}
	})
}
