package core

import (
	"bytes"
	"context"
	"io"
	"strings"
	"testing"

	"github.com/larsartmann/cmdguard/core/testutil"
)

func TestWithRootHandler_NilHandlerFailsConstruction(t *testing.T) {
	t.Parallel()

	cli, err := NewCLI("myapp", "My app", rootHandlerConfig{}, WithRootHandler[rootHandlerConfig](nil))

	testutil.AssertExpectedError(t, err)
	testutil.AssertErrorIs(t, err, ErrMissingHandler)

	if cli != nil {
		t.Errorf("NewCLI returned a CLI %v alongside the error, want nil", cli)
	}

	testutil.AssertErrorContains(t, err, "WithRootHandler")
}

// TestWithRootHandler_TypeMismatchLeavesRootWithoutHandler mirrors the
// sealed-interface contract of the other typed CLI options: a handler whose
// config type is not the CLI's is ignored, never a runtime panic.
func TestWithRootHandler_TypeMismatchLeavesRootWithoutHandler(t *testing.T) {
	t.Parallel()

	type otherConfig struct {
		Other string `default:"x" flag:"other" help:"other"`
	}

	handlerCalled := false

	cli, err := NewCLI("myapp", "My app", rootHandlerConfig{},
		WithRootHandler(func(_ context.Context, _ *otherConfig) error {
			handlerCalled = true

			return nil
		}),
	)
	testutil.AssertNoError(t, err)

	if cli.RootCommand().RunE != nil {
		t.Error("root RunE is set for a handler whose config type does not match the CLI")
	}

	var out bytes.Buffer

	cli.RootCommand().SetOut(&out)
	cli.RootCommand().SetErr(io.Discard)

	testutil.AssertNoError(t, cli.ExecuteWithArgs(t.Context(), []string{}))

	if handlerCalled {
		t.Error("type-mismatched root handler was called")
	}

	if !strings.Contains(out.String(), "Usage:") {
		t.Errorf("root without a matching handler printed %q, want help", out.String())
	}
}
