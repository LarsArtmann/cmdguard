package core

import (
	"context"
	"errors"
	"os"
	"os/signal"
	"syscall"
)

// ExitCodePolicy maps failure classes, timeouts, and cancellation signals to
// process exit codes.
//
// The ZERO VALUE is the default policy: every failure exits 1, exactly the
// behaviour cmdguard had before this type existed. A policy is therefore
// opt-in and never changes a script that switches on $?. Install one with
// WithExitCodePolicy.
type ExitCodePolicy struct {
	// OnTimeout is the code for a run whose deadline expired
	// (context.DeadlineExceeded or ErrCommandTimeout). 0 means "use 1".
	OnTimeout int

	// ByClass maps a JSON error-envelope class ("flag", "config", "command",
	// "service", "output", "validation", ...) to a code. "unknown" is a class
	// like any other. Codes outside 1..255 are ignored, and a missing or nil
	// map keeps every class at 1.
	ByClass map[string]int

	// OnCancel maps the signal that cancelled the run to a code, normally the
	// shell's 128+signal convention (SIGINT 130, SIGTERM 143). A nil map keeps
	// cancellation at 1.
	OnCancel map[os.Signal]int
}

// ExitCode maps err to a process exit code under this policy. sig is the signal
// that cancelled the current run, or nil.
//
// Precedence, first match wins:
//
//	nil error                      -> 0
//	usable ExitCoder code          -> that code
//	timeout + OnTimeout set        -> OnTimeout
//	signal  + OnCancel[sig] set    -> OnCancel[sig]
//	envelope class + ByClass set   -> ByClass[class]
//	anything else                  -> 1
//
// An ExitCoder code wins over the policy because the handler's own error is the
// most specific statement about what happened. Policy codes outside the
// portable 1..255 range are ignored: os.Exit keeps only the low 8 bits, so 256
// would exit 0 and report success.
func (p ExitCodePolicy) ExitCode(err error, sig os.Signal) int {
	if err == nil {
		return 0
	}

	if exitCoder, ok := errors.AsType[ExitCoder](err); ok {
		if code := exitCoder.ExitCode(); isUsableExitCode(code) {
			return code
		}
	}

	if isUsableExitCode(p.OnTimeout) && isTimeoutError(err) {
		return p.OnTimeout
	}

	if sig != nil && isUsableExitCode(p.OnCancel[sig]) {
		return p.OnCancel[sig]
	}

	if isUsableExitCode(p.ByClass[classifyError(err)]) {
		return p.ByClass[classifyError(err)]
	}

	return 1
}

// isUsableExitCode reports whether a code can be handed to os.Exit verbatim:
// 1..255 is the portable failure range. 0 means "no override" (and would be
// success), values above 255 wrap modulo 256, and negatives become 255.
func isUsableExitCode(code int) bool {
	return code >= 1 && code <= 255
}

// isTimeoutError reports whether err's chain means "the deadline expired".
func isTimeoutError(err error) bool {
	return errors.Is(err, context.DeadlineExceeded) || errors.Is(err, ErrCommandTimeout)
}

// WithExitCodePolicy installs an exit-code policy on the CLI.
//
// The zero policy keeps every failure at 1, so this option is additive: it
// cannot change a code a consumer does not ask for. See docs/EXIT_CODES.md for
// the precedence ladder and the recommended class map.
func WithExitCodePolicy(p ExitCodePolicy) CLIOption {
	return func(s *cliSpec) {
		s.exitPolicy = p
	}
}

// exitCode maps err under the CLI's policy and the signal, if any, that
// cancelled the current run.
func (cli *CLI[T]) exitCode(err error) int {
	if err == nil {
		return 0
	}

	return cli.spec.exitPolicy.ExitCode(err, cli.receivedSignal())
}

// rememberSignal stores the signal that cancelled the current run.
func (cli *CLI[T]) rememberSignal(sig os.Signal) {
	cli.sigMu.Lock()
	cli.execSignal = sig
	cli.sigMu.Unlock()
}

// receivedSignal returns the signal that cancelled the current run, or nil.
func (cli *CLI[T]) receivedSignal() os.Signal {
	cli.sigMu.Lock()
	defer cli.sigMu.Unlock()

	return cli.execSignal
}

// watchSignals derives a context that is cancelled on SIGINT or SIGTERM and
// remembers WHICH signal arrived, which the exit-code policy needs to tell 130
// from 143. signal.NotifyContext throws that identity away.
//
// The returned cancel func stops the watcher and releases the signal handler;
// callers must defer it.
func (cli *CLI[T]) watchSignals(ctx context.Context) (context.Context, context.CancelFunc) {
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	cancelled, cancel := context.WithCancel(ctx)
	done := make(chan struct{})

	go func() {
		defer signal.Stop(sigCh)

		select {
		case sig := <-sigCh:
			cli.rememberSignal(sig)
			cancel()
		case <-done:
		}
	}()

	return cancelled, func() {
		close(done)
		cancel()
	}
}
