package core_test

import (
	"context"
	"testing"

	core "github.com/larsartmann/cmdguard/core"
)

func newTestCLICommand[C any](t *testing.T, use string) core.Command[C, core.NoFlags] {
	t.Helper()

	cmd, err := core.NewCommand(use, core.NoFlags{}, noOpRunE[C],
		core.WithShort("run the "+use+" command"),
	)
	if err != nil {
		t.Fatal(err)
	}

	return cmd
}

func newTestCLICommandWithShort[C any](t *testing.T, use, short string) core.Command[C, core.NoFlags] {
	t.Helper()

	cmd, err := core.NewCommand(
		use, core.NoFlags{}, noOpRunE[C],
		core.WithShort(short),
	)
	if err != nil {
		t.Fatal(err)
	}

	return cmd
}

func newTestParentCommand[C any](
	t *testing.T,
	use, short, long string,
	children ...core.Command[C, core.NoFlags],
) core.Command[C, core.NoFlags] {
	t.Helper()

	cmd, err := core.NewParentCommand[C](
		use, long, core.NoFlags{},
		core.WithSubcommands(children...),
		core.WithShort(short),
	)
	if err != nil {
		t.Fatal(err)
	}

	return cmd
}

func noOpRunE[C any](_ context.Context, _ *C, _ core.NoFlags) error {
	return nil
}

func NoOpRunEWithFlags[C, F any]() func(context.Context, *C, F) error {
	return func(_ context.Context, _ *C, _ F) error {
		return nil
	}
}

func RecordingHook[C, F any](order *[]string, msg string) func(context.Context, *C, F) error {
	return func(_ context.Context, _ *C, _ F) error {
		*order = append(*order, msg)

		return nil
	}
}

func testParseError[T any](t *testing.T, parseFn func() (T, error), typeName string) {
	t.Helper()

	_, err := parseFn()
	if err == nil {
		t.Fatalf("expected error for %s", typeName)
	}
}

func testHostPortPortInt(t *testing.T, hp core.HostPort, expected int) {
	t.Helper()

	if hp.Port().Int() != expected {
		t.Errorf("Port().Int() = %d, want %d", hp.Port().Int(), expected)
	}
}

// addCommand registers a Command on a CLI and fails the test on error.
// Delegates to testutil.AddCommand to keep the canonical helper in one place.
func addCommand[T, F any](t *testing.T, cli *core.CLI[T], cmd core.Command[T, F]) {
	t.Helper()

	if err := core.AddCommand(cli, cmd); err != nil {
		t.Fatalf("AddCommand: %v", err)
	}
}

// newTestCLI builds a CLI[testCLIConfig] with no options. Centralizes the
// trivial "test", "Test", testCLIConfig{} + t.Fatalf pattern.
func newTestCLI(t *testing.T) *core.CLI[testCLIConfig] {
	t.Helper()

	cli, err := core.NewCLI("test", "Test", testCLIConfig{})
	if err != nil {
		t.Fatalf("NewCLI failed: %v", err)
	}

	return cli
}

