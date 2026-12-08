// Test helpers for the taskctl command tests: CLI construction and execution
// shorthands shared across the suite. Construction stays in-memory only; the
// process-wide parts of the production composition wire up at Execute time.
package main

import (
	"context"
	"testing"

	v5 "github.com/larsartmann/cmdguard/v5/pkg/cmdguard/v5"
)

func newTestCLI(t *testing.T) *v5.CLI[AppConfig] {
	t.Helper()

	cli := newBareTestCLI(t)
	seedTasks(cli)

	return cli
}

// mustExec creates a test CLI and executes the given args, failing on error.
func mustExec(t *testing.T, args ...string) {
	t.Helper()

	runAndFailOnError(t, newTestCLI(t), args...)
}

// mustExecOnCLI executes args on an existing CLI, failing on error.
// Use this when tests need to share state (e.g. tasks added in earlier steps).
func mustExecOnCLI(t *testing.T, cli *v5.CLI[AppConfig], args ...string) {
	t.Helper()

	runAndFailOnError(t, cli, args...)
}

// runAndFailOnError executes args on cli and fails the test if any error occurs.
// Shared body for mustExec and mustExecOnCLI.
func runAndFailOnError(t *testing.T, cli *v5.CLI[AppConfig], args ...string) {
	t.Helper()

	if err := cli.ExecuteWithArgs(context.Background(), args); err != nil {
		t.Fatalf("%s: %v", args[0], err)
	}
}

// expectError executes the given args and fails the test if no error is returned.
func expectError(t *testing.T, args ...string) {
	t.Helper()

	cli := newTestCLI(t)
	if err := cli.ExecuteWithArgs(context.Background(), args); err == nil {
		t.Fatalf("expected error for %v, got nil", args)
	}
}

// newBareTestCLI creates the minimal test CLI the command tests rely on:
// version 1.0.0, no env prefix, no production-only flags, no seed tasks. It
// is the shape newEmptyTestCLI had before the contract test moved to the
// production wiring; command tests keep it so their behavior does not change.
func newBareTestCLI(t *testing.T) *v5.CLI[AppConfig] {
	t.Helper()

	cli, err := v5.NewCLI[AppConfig](
		"taskctl", "A production-grade task manager CLI", AppConfig{},
		v5.WithCLIVersion("1.0.0"),
		v5.WithStrictValidation(),
		v5.WithGroup("tasks", "Task Management"),
		v5.WithGroup("system", "System"),
	)
	if err != nil {
		t.Fatalf("failed to create CLI: %v", err)
	}

	if err := v5.Provide(cli.Scope(), NewTaskStore); err != nil {
		t.Fatalf("failed to register TaskStore: %v", err)
	}

	if err := buildCommands(cli); err != nil {
		t.Fatalf("failed to build commands: %v", err)
	}

	return cli
}

// newEmptyTestCLI builds the CLI through the exact production wiring main()
// uses (buildApp), which is what TestDescribeContract pins: the version
// stamp, the TASKCTL_ env prefix, the debug and output flags, and every
// registered command. The name is kept for its existing callers, but it now
// seeds demo tasks like the binary does; command tests that need the old
// minimal shape use newBareTestCLI (via newTestCLI).
//
// It only constructs the CLI, so the process-wide parts of the production
// composition stay dormant in parallel tests: signal handlers, the config
// file under $HOME, and the flight recorder are all wired at Execute time,
// never here. Nothing reaches disk: TaskStore is in-memory (its data-dir is
// only logged), and the recorder's output dir is a t.TempDir() from
// newTestRecorder.
func newEmptyTestCLI(t *testing.T) *v5.CLI[AppConfig] {
	t.Helper()

	cli, err := buildApp(newTestRecorder(t))
	if err != nil {
		t.Fatalf("buildApp: %v", err)
	}

	return cli
}
