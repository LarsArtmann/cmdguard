package v5

import (
	"fmt"

	core "github.com/larsartmann/cmdguard/core"
)

// NewCLI creates a new CLI application with typed config.
// Returns an error if initialization fails (never panics).
// T is the application config type.
//
// The root module wires the styled fang executor by default and turns on the
// v5 batteries (strict validation, signal handling with graceful DI shutdown,
// error hints, strict config keys); each has a Without*/With* opt-out, and
// WithFang(false) drops the styling while keeping the rest. For a module-graph
// slim profile import github.com/larsartmann/cmdguard/core instead: same
// machinery, cobra + samber/do + pflag only, plain cobra execution.
//
// Type parameter T must be specified explicitly; CLIOptions do not need
// type parameters:
//
//	cli, err := cmdguard.NewCLI[AppConfig]("myapp", "My app", AppConfig{},
//	    cmdguard.WithCLIVersion("1.0.0"),
//	    cmdguard.WithEnvPrefix("MYAPP_"),
//	    cmdguard.WithStrictValidation(),
//	)
func NewCLI[T any](name, short string, defaults T, opts ...CLIOption) (*CLI[T], error) {
	return core.NewCLI[T](name, short, defaults, append([]CLIOption{WithFang(true)}, opts...)...)
}

// NewApp constructs a CLI and lets build register its commands before
// returning it. It is the one-call entry point for the common shape:
//
//	cli, err := cmdguard.NewApp("app", "My app", AppConfig{},
//		func(cli *cmdguard.CLI[AppConfig]) error {
//			return cmdguard.AddCommands(cli, listCmd, addCmd)
//		},
//		cmdguard.WithBatteries(),
//	)
//	if err != nil {
//		return err
//	}
//	cli.ExecuteAndExit(ctx)
//
// A nil build is valid (root-only CLI). A build error is returned wrapped and
// the partially built CLI is discarded, so callers never execute a half-wired
// application.
func NewApp[T any](
	name, short string,
	defaults T,
	build func(*CLI[T]) error,
	opts ...CLIOption,
) (*CLI[T], error) {
	cli, err := NewCLI(name, short, defaults, opts...)
	if err != nil {
		return nil, err
	}

	if build != nil {
		err = build(cli)
		if err != nil {
			return nil, fmt.Errorf("building CLI %q: %w", name, err)
		}
	}

	return cli, nil
}
