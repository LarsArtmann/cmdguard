package v5

import (
	"context"
	"fmt"
	"io"

	"charm.land/fang/v2"
	"charm.land/lipgloss/v2"
	"github.com/spf13/cobra"

	core "github.com/larsartmann/cmdguard/core"
)

// This file is the root module's fang integration: the styled executor the
// batteries-on default wires through core's Executor seam, plus the fang
// options that accumulate their state in the ExecutorPlan's Bag. The core
// module never imports fang; deleting this file (and WithFang(true) from
// NewCLI) leaves a plain-cobra CLI with the same typed-flag machinery.

// writeErrorWithHint is the default styled error handler. It renders the
// error exactly as fang normally would, then appends one actionable hint line
// when cmdguard knows how to fix the failure.
func writeErrorWithHint(w io.Writer, styles fang.Styles, err error) {
	fang.DefaultErrorHandler(w, styles, err)

	hint := ErrorHint(err)
	if hint == "" {
		return
	}

	_, _ = fmt.Fprintf(w, "Hint: %s\n", hint)
}

// fangExecute runs the command tree through fang, translating the neutral
// ExecutorPlan into fang options. Later options win in fang, so the plan's
// silent-errors handler is appended last to override both the user's handler
// and the default hint handler — matching the pre-split append order.
type (
	fangOptionsKey struct{}

	fangErrorHandlerKey struct{}

	fangColorSchemeKey struct{}
)

// Execute dispatches to fang with the plan-derived options.
func fangExecute(ctx context.Context, cmd *cobra.Command, plan core.ExecutorPlan) error {
	var opts []fang.Option

	if userOpts, ok := plan.Bag[fangOptionsKey{}].([]fang.Option); ok {
		opts = append(opts, userOpts...)
	}

	if plan.Version != "" {
		opts = append(opts, fang.WithVersion(plan.Version))
	}

	if plan.Commit != "" {
		opts = append(opts, fang.WithCommit(plan.Commit))
	}

	if handler, ok := plan.Bag[fangErrorHandlerKey{}].(func(io.Writer, fang.Styles, error)); ok {
		opts = append(opts, fang.WithErrorHandler(handler))
	}

	if plan.ErrorHints && !plan.CustomErrorView {
		opts = append(opts, fang.WithErrorHandler(writeErrorWithHint))
	}

	if plan.SilentErrors {
		opts = append(opts, fang.WithErrorHandler(func(_ io.Writer, _ fang.Styles, _ error) {}))
	}

	if err := fang.Execute(ctx, cmd, opts...); err != nil {
		return fmt.Errorf("fang execute: %w", err)
	}

	return nil
}

// WithFang enables or disables fang-based styled output.
func WithFang(enabled bool) CLIOption {
	if !enabled {
		return core.WithExecutor(nil)
	}

	return core.WithExecutor(fangExecute)
}

// WithFangOptions sets fang options for the CLI's Execute method.
func WithFangOptions(opts ...fang.Option) CLIOption {
	return core.WithExecOption(func(p *core.ExecutorPlan) {
		existing, _ := p.Bag[fangOptionsKey{}].([]fang.Option)
		p.Bag[fangOptionsKey{}] = append(existing, opts...)
	})
}

// WithFangErrorHandler sets a custom error display function for fang. When
// set, cmdguard does not install its default hint-rendering handler; the
// custom handler owns the entire error view.
func WithFangErrorHandler(handler func(w io.Writer, styles fang.Styles, err error)) CLIOption {
	return core.WithExecOption(func(p *core.ExecutorPlan) {
		p.Bag[fangErrorHandlerKey{}] = handler
		p.CustomErrorView = true
	})
}

// WithFangColorScheme sets a custom color scheme for fang.
func WithFangColorScheme(cs func(lightDark lipgloss.LightDarkFunc) fang.ColorScheme) CLIOption {
	return core.WithExecOption(func(p *core.ExecutorPlan) {
		p.Bag[fangColorSchemeKey{}] = cs
	})
}
