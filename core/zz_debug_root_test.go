package core

import (
	"context"
	"github.com/spf13/cobra"
	"errors"
	"testing"
)

func TestZZDebugRootConfigContext(t *testing.T) {
	type cfg struct {
		Name string `default:"world" flag:"name" help:"name"`
	}

	cli, err := NewCLI("myapp", "My app", cfg{},
		WithRootHandler(func(ctx context.Context, got *cfg) error {
			t.Logf("handler: ctx=%T err=%v value(configKey)=%#v", ctx, ctx.Err(), ctx.Value(configKey))
			c, ok := ConfigFromContext[cfg](ctx)
			t.Logf("ConfigFromContext: %v %v", c, ok)
			return nil
		}),
		WithPostFlagParse(func(c *cobra.Command, _ *cfg) error {
			t.Logf("postflagparse cmd=%s", c.Name())
			return nil
		}),
	)
	if err != nil {
		t.Fatal(err)
	}
	if err := cli.ExecuteWithArgs(context.Background(), []string{}); err != nil {
		t.Fatal(err)
	}
	_ = errors.Is
}
