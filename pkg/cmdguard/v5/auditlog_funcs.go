package v5

import (
	"context"

	auditlog "github.com/larsartmann/samber-do-auditlog"
	"github.com/samber/do/v2"

	core "github.com/larsartmann/cmdguard/core"
)

// The audit log accessors live at package level (not as CLI methods) because
// the plugin type belongs to samber-do-auditlog, which the core module does
// not import. The plugin travels on the CLI's DI-extension slot, set by
// [WithAuditLog].

// auditPluginFor returns the audit log plugin stored on the CLI, or nil when
// audit logging is not enabled.
func auditPluginFor[T any](cli *CLI[T]) *auditlog.Plugin {
	plugin, _ := cli.DIExtension().(*auditlog.Plugin)

	return plugin
}

// AuditLog returns the CLI's audit log plugin, or nil if audit logging is not
// enabled.
func AuditLog[T any](cli *CLI[T]) *auditlog.Plugin {
	return auditPluginFor(cli)
}

// AuditLogReport returns a consolidated audit report snapshot, or nil when
// audit logging is not enabled.
func AuditLogReport[T any](cli *CLI[T]) *auditlog.Report {
	plugin := auditPluginFor(cli)
	if plugin == nil {
		return nil
	}

	report := plugin.Report()

	return &report
}

// RecordAuditHealthCheck runs health checks on all DI services and records
// the results as audit events. Returns nil when audit logging is not enabled.
func RecordAuditHealthCheck[T any](cli *CLI[T], ctx context.Context) map[string]error {
	plugin := auditPluginFor(cli)
	if plugin == nil {
		return nil
	}

	return plugin.RecordHealthCheckWithContext(ctx, cli.Scope().Injector())
}

// WithAuditLog enables DI audit logging via samber-do-auditlog. The plugin's
// injector hooks merge into the DI options at scope construction, and the
// plugin itself is stored on the DI-extension slot for the accessors above.
// A nil plugin is a no-op, matching the historical nil handling.
func WithAuditLog(plugin *auditlog.Plugin) CLIOption {
	if plugin == nil {
		return core.WithOptions()
	}

	return core.WithOptions(
		core.WithInjectorHooks(func(opts *do.InjectorOpts) {
			auditOpts := plugin.Opts()

			opts.HookBeforeRegistration = append(opts.HookBeforeRegistration, auditOpts.HookBeforeRegistration...)
			opts.HookAfterRegistration = append(opts.HookAfterRegistration, auditOpts.HookAfterRegistration...)
			opts.HookBeforeInvocation = append(opts.HookBeforeInvocation, auditOpts.HookBeforeInvocation...)
			opts.HookAfterInvocation = append(opts.HookAfterInvocation, auditOpts.HookAfterInvocation...)
			opts.HookBeforeShutdown = append(opts.HookBeforeShutdown, auditOpts.HookBeforeShutdown...)
			opts.HookAfterShutdown = append(opts.HookAfterShutdown, auditOpts.HookAfterShutdown...)
		}),
		core.WithDIExtension(plugin),
	)
}
