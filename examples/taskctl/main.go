// Package main demonstrates every major cmdguard feature in a production-grade task manager.
//
// Features shown:
//   - Type-safe config with env vars, counting flags, and validated types
//     (Email, URL, LogLevel, Duration, Port)
//   - Dependency injection with lifecycle hooks (HealthCheck, Shutdown)
//   - Per-command typed flags with prompt, required, validate, and values tags
//   - PreRunE validation and PostRunE cleanup
//   - Middleware (spinner + timing + recovery)
//   - Glamour markdown help rendering (glamour.WithHelpTheme sub-module)
//   - Rich output in multiple formats (OutputTable, OutputResult)
//   - Command groups (WithGroup)
//   - Subcommands via NewParentCommand
//   - Error handling with typed errors and exit codes
//   - Graceful shutdown with DI service cleanup (WithGracefulShutdown)
//   - Config file loading (JSON)
//   - Shell completion via WithCompletion
//   - Hidden and deprecated commands
//   - Command aliases
//   - Arg validators (WithNoArgs, WithExactArgs)
//   - BranchingFlowContext for path tracking
//   - Version command
//   - DI audit logging via samber-do-auditlog (WithAuditLog + plugin accessor pattern)
//
// Usage:
//
//	go run examples/taskctl/main.go list
//	go run examples/taskctl/main.go list --format json --all
//	go run examples/taskctl/main.go add --title "Buy groceries" --priority high
//	go run examples/taskctl/main.go done --id 1
//	go run examples/taskctl/main.go stats
//	go run examples/taskctl/main.go doctor
//	go run examples/taskctl/main.go version
package main

import (
	"context"
	"fmt"
	"os"
	"time"

	output "github.com/larsartmann/go-output"
	auditlog "github.com/larsartmann/samber-do-auditlog"

	"github.com/larsartmann/cmdguard/flightrecorder"
	"github.com/larsartmann/cmdguard/glamour"
	"github.com/larsartmann/cmdguard/spinner"
	v5 "github.com/larsartmann/cmdguard/v5/pkg/cmdguard/v5"
	"github.com/larsartmann/cmdguard/v5/pkg/version"
)

func main() {
	os.Exit(v5.ExitCode(run(context.Background(), os.Args[1:])))
}

// run builds the full production CLI and executes args against it: audit
// logging, middleware, flight recorder (started lazily, stopped before
// return), and the post-run audit export. Split from main so tests can drive
// the exact production composition. Construction errors are printed here and
// returned; the execution error is printed by cmdguard exactly once and
// returned unprinted — main only maps it to the process exit code.
func run(ctx context.Context, args []string) error {
	rec := newProductionRecorder()

	cli, err := buildApp(
		rec,
	)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)

		return err
	}

	execErr := cli.ExecuteWithArgs(ctx, args)

	exportAuditLog(cli)

	rec.Stop()

	return execErr
}

// newProductionRecorder returns the production flight recorder: snapshots
// on commands slower than 5s or on errors. Split from main for testability.
func newProductionRecorder() *flightrecorder.Recorder {
	return flightrecorder.New(flightrecorder.Config{
		CaptureOnSlow:  true,
		SlowThreshold:  5 * time.Second,
		CaptureOnError: true,
	})
}

// buildApp composes the full production CLI: audit logging, config file
// loading, validation, graceful shutdown, middleware (spinner + timing +
// recovery), flight recorder, glamour help, and command groups. Split from
// main so tests can exercise the exact production composition; rec is started
// lazily by the middleware and stopped by the caller (see main).
func buildApp(rec *flightrecorder.Recorder) (*v5.CLI[AppConfig], error) {
	// Audit logging — captures DI lifecycle events for observability
	// Set DO_AUDITLOG_ENABLED=true to enable without changing code.
	auditPlugin, err := auditlog.New(auditlog.Config{
		Enabled:     true,
		ContainerID: "taskctl",
	})
	if err != nil {
		return nil, fmt.Errorf("creating audit log plugin: %w", err)
	}

	cli, err := v5.NewCLI[AppConfig](
		"taskctl", "A production-grade task manager CLI", AppConfig{},
		v5.WithCLIVersion(version.Version),
		v5.WithEnvPrefix("TASKCTL_"),
		// Machine-readable output (the agent-driving loop in
		// docs/guides/machine-contract.mdx): Table stays the human default;
		// this option REGISTERS the `--output` flag so agents can pass
		// `--output json` and get the structured error envelope.
		v5.WithOutputFormat(output.FormatTable),
		v5.WithAuditLog(auditPlugin),
		v5.WithAuditMiddleware[AppConfig](auditPlugin),
		v5.WithConfigFile("$HOME/.config/taskctl/config.json"),
		v5.WithConfigValidation(func(cfg *AppConfig) error {
			if cfg.DataDir == "" {
				return fmt.Errorf("data-dir must not be empty")
			}
			return nil
		}),
		v5.WithGracefulShutdown(),
		v5.WithStrictValidation(),
		v5.WithMiddleware(
			spinner.Middleware[AppConfig]("Working..."),
			v5.TimingMiddleware[AppConfig](func(name string, d time.Duration, err error) {
				fmt.Fprintf(os.Stderr, "[timing] %s took %v (err=%v)\n", name, d, err)
			}),
			v5.RecoveryMiddleware[AppConfig](),
		),
		// Flight recorder — captures execution traces for slow or failing
		// commands. Snapshots are written to /tmp and analyzed with:
		//   go tool trace /tmp/cmdguard-*.trace
		flightrecorder.WithFlightRecorderRecorder[AppConfig](rec),
		glamour.WithHelpTheme("dark"),
		v5.WithGroup("tasks", "Task Management"),
		v5.WithGroup("system", "System"),
	)
	if err != nil {
		return nil, fmt.Errorf("creating CLI: %w", err)
	}

	// Global flags available to all commands
	cli.AddGlobalBoolFlag("debug", "D", false, "Enable debug mode")

	// Register DI services
	if err := v5.Provide(cli.Scope(), NewTaskStore); err != nil {
		return nil, fmt.Errorf("registering TaskStore: %w", err)
	}

	// Seed demo data
	seedTasks(cli)

	// Build all commands
	if err := buildCommands(cli); err != nil {
		return nil, fmt.Errorf("building commands: %w", err)
	}

	return cli, nil
}

// exportAuditLog writes the DI audit log to disk when any events were
// captured. AUDIT_LOG_FORMAT selects the export format: html, json, ndjson,
// csv, tsv, mermaid, dot, d2, plantuml, tree, or htmltree (default: html).
func exportAuditLog(cli *v5.CLI[AppConfig]) {
	plugin := v5.AuditLog(cli)
	if plugin == nil || plugin.EventsCount() == 0 {
		return
	}

	format, err := v5.ParseAuditLogFormat(os.Getenv("AUDIT_LOG_FORMAT"))
	if err != nil {
		fmt.Fprintf(os.Stderr, "audit-log format invalid: %v\n", err)

		return
	}

	path := "taskctl-audit." + format.String()
	if err := v5.ExportAuditLog(cli, v5.AuditLogExportConfig{
		Format: format,
		Path:   path,
	}); err != nil {
		fmt.Fprintf(os.Stderr, "audit-log export failed: %v\n", err)

		return
	}

	fmt.Fprintf(os.Stderr, "audit-log written to %s\n", path)
}
