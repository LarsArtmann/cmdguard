// Package v5 is the batteries-on wrapper around the cmdguard core module
// (github.com/larsartmann/cmdguard/core): it wires the fang-styled executor
// by default, adds go-output rendering, the koanf multi-format config loader,
// and audit-log plugin support, and re-exports the entire core API through
// type aliases and thin wrappers so existing imports keep compiling.
//
// For a dependency-slim import graph (cobra + samber/do/v2 + pflag only,
// ~9 net-new modules instead of ~80), import github.com/larsartmann/cmdguard/core
// directly — same typed flags, DI, describe contract, and exit codes, with
// plain-Cobra execution (see docs/adr/002-core-module-split.md).
//
// # Quick Start
//
//	cli, err := cmdguard.NewCLI[AppConfig]("myapp", "My app", AppConfig{},
//	    cmdguard.WithCLIVersion("1.0.0"),
//	    cmdguard.WithConfigFile("config.yaml"),
//	    cmdguard.WithBatteries(),
//	)
//	if err != nil {
//		return err
//	}
//	cli.ExecuteAndExit(context.Background())
//
// All functions return errors; nothing in this package panics.
package v5
