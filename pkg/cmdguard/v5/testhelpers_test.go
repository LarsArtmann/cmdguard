package v5_test

import (
	"context"
	"testing"

	auditlog "github.com/larsartmann/samber-do-auditlog"

	v5 "github.com/larsartmann/cmdguard/v5/pkg/cmdguard/v5"
)

// Test helpers for the batteries-on wrapper tests (audit log wiring, fang
// styling). The flag-engine tests live in the core module, which has its own
// copy of this file under core/testhelpers_test.go; keep the two in sync in
// spirit, not byte-for-byte.

// testCLIConfig is the minimal config struct used by wrapper-module tests.
type testCLIConfig struct {
	Name string `flag:"name" help:"A name"`
}

// newTestCLICommand builds a leaf command for tree wiring tests.
func newTestCLICommand[C any](t *testing.T, use string) v5.Command[C, v5.NoFlags] {
	t.Helper()

	cmd, err := v5.NewCommand(
		use,
		v5.NoFlags{},
		func(_ context.Context, _ *C, _ v5.NoFlags) error { return nil },
		v5.WithShort("Test command"),
	)
	if err != nil {
		t.Fatalf("NewCommand failed: %v", err)
	}

	return cmd
}

// newTestCLICommandWithShort builds a leaf command with a custom short text.
func newTestCLICommandWithShort[C any](t *testing.T, use, short string) v5.Command[C, v5.NoFlags] {
	t.Helper()

	cmd, err := v5.NewCommand(
		use,
		v5.NoFlags{},
		func(_ context.Context, _ *C, _ v5.NoFlags) error { return nil },
		v5.WithShort(short),
	)
	if err != nil {
		t.Fatalf("NewCommand failed: %v", err)
	}

	return cmd
}

// newTestParentCommand builds a parent command carrying children.
func newTestParentCommand[C any](
	t *testing.T,
	use string,
	children ...v5.Command[C, v5.NoFlags],
) v5.Command[C, v5.NoFlags] {
	t.Helper()

	cmd, err := v5.NewParentCommand[C](
		use,
		"Parent for wiring tests",
		v5.NoFlags{},
		v5.WithShort("Test parent"),
		v5.WithSubcommands(children...),
	)
	if err != nil {
		t.Fatalf("NewParentCommand failed: %v", err)
	}

	return cmd
}

// noOpRunE is a handler that does nothing.
func noOpRunE[C any](_ context.Context, _ *C, _ v5.NoFlags) error {
	return nil
}

// addCommand registers cmd on cli, failing the test on error.
func addCommand[T, F any](t *testing.T, cli *v5.CLI[T], cmd v5.Command[T, F]) {
	t.Helper()

	if err := v5.AddCommand(cli, cmd); err != nil {
		t.Fatalf("AddCommand failed: %v", err)
	}
}

// newTestCLI builds a CLI[testCLIConfig] with no options.
func newTestCLI(t *testing.T) *v5.CLI[testCLIConfig] {
	t.Helper()

	cli, err := v5.NewCLI("test", "Test", testCLIConfig{})
	if err != nil {
		t.Fatalf("NewCLI failed: %v", err)
	}

	return cli
}

// newTestCLIWithAuditLog builds a CLI[testCLIConfig] with WithAuditLog(plugin).
func newTestCLIWithAuditLog(
	t *testing.T,
	plugin *auditlog.Plugin,
) *v5.CLI[testCLIConfig] {
	t.Helper()

	cli, err := v5.NewCLI(
		"test", "Test", testCLIConfig{},
		v5.WithAuditLog(plugin),
	)
	if err != nil {
		t.Fatalf("NewCLI failed: %v", err)
	}

	return cli
}
