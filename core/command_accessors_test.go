package core

import (
	"context"
	"testing"

	"github.com/larsartmann/cmdguard/v5/pkg/testutil"
)

// Moved from the root module's coverage_test.go in the core/root split: the
// accessors read commandSpec fields, which only the core package can name.

func TestCommandAccessors(t *testing.T) {
	t.Parallel()

	t.Run("Version returns version", func(t *testing.T) {
		t.Parallel()

		cmd, err := NewCommand(
			"test",
			NoFlags{},
			func(ctx context.Context, cfg *struct{}, flags NoFlags) error { return nil },
			func(s *commandSpec) { s.version = "1.2.3" },
		)
		testutil.AssertNoError(t, err)
		testutil.AssertEqual(t, "1.2.3", cmd.Version())
	})

	t.Run("SilenceErrors returns silenceErrors", func(t *testing.T) {
		t.Parallel()

		cmd, err := NewCommand(
			"test",
			NoFlags{},
			func(ctx context.Context, cfg *struct{}, flags NoFlags) error { return nil },
			func(s *commandSpec) { s.silenceErrors = true },
		)
		testutil.AssertNoError(t, err)
		testutil.AssertBoolTrue(t, cmd.SilenceErrors(), "should be true")
	})

	t.Run("SilenceUsage returns silenceUsage", func(t *testing.T) {
		t.Parallel()

		cmd, err := NewCommand(
			"test",
			NoFlags{},
			func(ctx context.Context, cfg *struct{}, flags NoFlags) error { return nil },
			func(s *commandSpec) { s.silenceUsage = true },
		)
		testutil.AssertNoError(t, err)
		testutil.AssertBoolTrue(t, cmd.SilenceUsage(), "should be true")
	})

	t.Run("Group returns group", func(t *testing.T) {
		t.Parallel()

		cmd, err := NewCommand(
			"test",
			NoFlags{},
			func(ctx context.Context, cfg *struct{}, flags NoFlags) error { return nil },
			WithGroupID("mygroup"),
		)
		testutil.AssertNoError(t, err)
		testutil.AssertEqual(t, "mygroup", cmd.Group())
	})
}
