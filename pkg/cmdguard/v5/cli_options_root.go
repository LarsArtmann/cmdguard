package v5

import (
	output "github.com/larsartmann/go-output"

	core "github.com/larsartmann/cmdguard/core"
)

// WithConfigFile adds config file loading with the given search paths.
// Paths are tried in order; the first existing file wins.
// Environment variables and ~ are expanded in paths.
// Supports JSON, YAML, and TOML formats with automatic detection by file
// extension. The multi-format KoanfLoader lives here, in the batteries-on
// root module; core accepts any loader through [WithConfigFileLoader].
func WithConfigFile(paths ...string) CLIOption {
	return core.WithConfigFileLoader(NewKoanfLoader(paths...), paths...)
}

// WithOutputFormat sets the default output format for structured output.
// The format names are go-output's Format values (see its registries for the
// live set); core validates them against the same 16-name enum, and the root
// drift test pins the two lists together.
func WithOutputFormat(defaultFormat output.Format) CLIOption {
	return core.WithOutputFormatName(string(defaultFormat))
}
