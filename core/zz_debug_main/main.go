package main

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"

	core "github.com/larsartmann/cmdguard/core"
)

type cfg struct {
	Name string `default:"world" flag:"name" help:"name"`
}

func main() {
	cli, err := core.NewCLI("myapp", "My app", cfg{},
		core.WithRootHandler(func(ctx context.Context, got *cfg) error {
			c, ok := core.ConfigFromContext[cfg](ctx)
			fmt.Printf("handler: ctx=%T err=%v cfg=%v ok=%v name=%s\n", ctx, ctx.Err(), c, ok, got.Name)
			return nil
		}),
		core.WithPostFlagParse(func(c *cobra.Command, _ *cfg) error {
			fmt.Printf("postflagparse cmd=%s persistentPreRunE=%v\n", c.Name(), c.PersistentPreRunE != nil)
			return nil
		}),
	)
	if err != nil {
		panic(err)
	}
	fmt.Printf("root persistentPreRunE set: %v, runE set: %v\n", cli.RootCommand().PersistentPreRunE != nil, cli.RootCommand().RunE != nil)
	if err := cli.ExecuteWithArgs(context.Background(), []string{}); err != nil {
		panic(err)
	}
}
