// Command exitapp is a test fixture for cmdguard's process-level exit-code
// tests. It exercises the seam a real CLI uses: ExecuteWithArgsToExit with
// os.Exit, the default batteries (signal handling + graceful DI shutdown), and
// an opt-in ExitCodePolicy for signal and timeout numbers.
package main

import (
	"context"
	"errors"
	"os"
	"syscall"

	"github.com/samber/do/v2"

	v5 "github.com/larsartmann/cmdguard/v5/pkg/cmdguard/v5"
)

type config struct{}

// foreignExitError models a third-party ExitCoder: it never calls a cmdguard
// constructor, so its code is not range-checked at the source.
type foreignExitError struct{ code int }

func (e foreignExitError) Error() string { return "foreign failure" }

func (e foreignExitError) ExitCode() int { return e.code }

// shutdownMarker records that DI graceful shutdown ran by writing a file.
type shutdownMarker struct{ path string }

var _ do.ShutdownerWithError = (*shutdownMarker)(nil)

func (m *shutdownMarker) Shutdown() error {
	if m.path == "" {
		return nil
	}

	return os.WriteFile(m.path, []byte("shutdown"), 0o600)
}

func main() {
	cli, err := v5.NewCLI(
		"exitapp",
		"exit-code fixture",
		config{},
		v5.WithFang(false),
		v5.WithExitCodePolicy(v5.ExitCodePolicy{
			OnTimeout: 124,
			ByClass:   nil,
			OnCancel: map[os.Signal]int{
				syscall.SIGINT:  130,
				syscall.SIGTERM: 143,
			},
		}),
	)
	if err != nil {
		os.Exit(90)
	}

	marker := &shutdownMarker{path: os.Getenv("EXITAPP_SHUTDOWN_MARKER")}

	if provideErr := v5.Provide(cli.Scope(), func(do.Injector) (*shutdownMarker, error) {
		return marker, nil
	}); provideErr != nil {
		os.Exit(91)
	}

	if _, invokeErr := v5.Invoke[*shutdownMarker](cli.Scope()); invokeErr != nil {
		os.Exit(92)
	}

	add := func(name string, run func(context.Context) error) {
		cmd, cmdErr := v5.NewCommand(
			name,
			v5.NoFlags{},
			func(ctx context.Context, _ *config, _ v5.NoFlags) error { return run(ctx) },
			v5.WithShort(name+" fixture command"),
		)
		if cmdErr != nil {
			os.Exit(93)
		}

		if addErr := v5.AddCommand(cli, cmd); addErr != nil {
			os.Exit(94)
		}
	}

	add("ok", func(context.Context) error { return nil })
	add("fail", func(context.Context) error { return errors.New("fixture failure") })
	add("exit42", func(context.Context) error {
		exitErr, exitErrErr := v5.NewExitError(42, errors.New("fixture exit 42"))
		if exitErrErr != nil {
			return exitErrErr
		}

		return exitErr
	})
	add("foreign256", func(context.Context) error { return foreignExitError{code: 256} })
	add("timeout", func(context.Context) error { return v5.ErrCommandTimeout })
	add("block", func(ctx context.Context) error {
		<-ctx.Done()

		return ctx.Err()
	})

	args := os.Args[1:]
	if len(args) == 0 {
		args = []string{"ok"}
	}

	_ = cli.ExecuteWithArgsToExit(context.Background(), args, os.Exit)
}
