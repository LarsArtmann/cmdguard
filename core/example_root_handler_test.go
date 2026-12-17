package core_test

import (
	"context"
	"fmt"
	"strings"

	core "github.com/larsartmann/cmdguard/core"
)

func ExampleWithRootHandler() {
	type config struct {
		Upper bool `flag:"upper" help:"Print each path upper-cased"`
	}

	var lines []string

	// The CLI is the tool: `paths ./a ./b` runs the root handler through the
	// same middleware, cleanup and flag validation a registered command gets.
	cli, err := core.NewCLI("paths", "Print the paths given on the command line", config{},
		core.WithRootHandler(func(ctx context.Context, cfg *config) error {
			for _, arg := range core.ArgsFromContext(ctx) {
				if cfg.Upper {
					arg = strings.ToUpper(arg)
				}

				lines = append(lines, arg)
			}

			return nil
		}),
	)
	if err != nil {
		fmt.Println("error:", err)

		return
	}

	err = cli.ExecuteWithArgs(context.Background(), []string{"./a", "./b", "--upper"})
	if err != nil {
		fmt.Println("error:", err)

		return
	}

	fmt.Println(strings.Join(lines, " "))
	// Output: ./A ./B
}
