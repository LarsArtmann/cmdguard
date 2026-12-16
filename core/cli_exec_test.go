package core

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"
)

const testTimeout = 5 * time.Second

func TestCLI_Execute(t *testing.T) {
	t.Parallel()
	t.Run("executes help command", func(t *testing.T) {
		t.Parallel()

		cli, err := NewCLI("myapp", "My CLI", testAppConfig{})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		err = cli.ExecuteWithArgs(t.Context(), []string{"--help"})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	t.Run("executes subcommand", func(t *testing.T) {
		t.Parallel()

		executed := false

		cli, err := NewCLI("myapp", "My CLI", testAppConfig{})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		cmd := Command[testAppConfig, NoFlags]{
			spec: commandSpec{use: "greet", short: "greet the user"},
			runE: func(_ context.Context, _ *testAppConfig, _ NoFlags) error {
				executed = true

				return nil
			},
		}
		addCommand(t, cli, cmd)

		err = cli.ExecuteWithArgs(t.Context(), []string{"greet"})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if !executed {
			t.Error("command was not executed")
		}
	})

	t.Run("error: unknown subcommand", func(t *testing.T) {
		t.Parallel()

		cli, err := NewCLI("myapp", "My CLI", testAppConfig{})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		addCommand(t, cli, newTestCmd("valid"))

		err = cli.ExecuteWithArgs(t.Context(), []string{"unknown"})
		if err == nil {
			t.Fatal("expected error, got nil")
		}

		assertErrorContains(t, err, "unknown")
	})

	t.Run("executes with flags", func(t *testing.T) {
		t.Parallel()

		var receivedName string

		type greetFlags struct {
			Name string `default:"World" flag:"name"`
		}

		cli, err := NewCLI("myapp", "My CLI", testAppConfig{})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		cmd := Command[testAppConfig, *greetFlags]{
			spec:  commandSpec{use: "greet", short: "greet the user"},
			flags: &greetFlags{},
			runE: func(_ context.Context, _ *testAppConfig, flags *greetFlags) error {
				receivedName = flags.Name

				return nil
			},
		}
		addCommand(t, cli, cmd)

		err = cli.ExecuteWithArgs(t.Context(), []string{"greet", "--name", "Alice"})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if receivedName != "Alice" {
			t.Errorf("receivedName = %q, want %q", receivedName, "Alice")
		}
	})
}

func TestCLI_ExecuteWithArgs(t *testing.T) {
	t.Parallel()
	t.Run("passes args to command", func(t *testing.T) {
		t.Parallel()

		cli, err := NewCLI("myapp", "My CLI", testAppConfig{})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		addCommand(t, cli, newTestCmd("greet"))

		err = cli.ExecuteWithArgs(t.Context(), []string{"greet"})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})
}

var errTestIntentionalFailure = errors.New("intentional failure")

func TestCLI_ExecuteAndExit(t *testing.T) {
	t.Parallel()

	t.Run("success never invokes the exit hook", func(t *testing.T) {
		t.Parallel()

		cli, err := NewCLI("myapp", "My CLI", testAppConfig{})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		addCommand(t, cli, newTestCmd("greet"))

		exit, codes := recordExitCodes()

		if execErr := cli.ExecuteWithArgsToExit(t.Context(), []string{"greet"}, exit); execErr != nil {
			t.Fatalf("unexpected error: %v", execErr)
		}

		if len(*codes) != 0 {
			t.Errorf("exit hook called %v on success, want no call", *codes)
		}
	})

	t.Run("exits with code 1 on error", func(t *testing.T) {
		t.Parallel()

		cli, err := NewCLI("myapp", "My CLI", testAppConfig{})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		_ = AddCommand(cli, newTestCmd("fail", errTestIntentionalFailure))

		exit, codes := recordExitCodes()

		execErr := cli.ExecuteWithArgsToExit(t.Context(), []string{"fail"}, exit)
		if execErr == nil || !errors.Is(execErr, errTestIntentionalFailure) {
			t.Fatalf("expected the intentional failure, got %v", execErr)
		}

		if !slices.Equal(*codes, []int{1}) {
			t.Errorf("exit codes = %v, want [1]", *codes)
		}
	})
}
