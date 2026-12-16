package core

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

// ParseFlags populates a config struct from parsed flags. A failure wraps
// ErrFlagParseFailed, so the fact table, the Hint line, and an exit-code
// policy's flag class all reach it.
func (r *FlagRegistry) ParseFlags(cmd *cobra.Command, cfg any) error {
	for _, tag := range r.tags {
		err := r.parseFlag(cmd, cfg, tag)
		if err != nil {
			return flagParseErrorf(err, "parsing flags for command %q", cmd.Use)
		}
	}

	return nil
}

// parseFlag reads a flag value and sets it on the config struct.
// Priority: explicit flag > environment variable > default value.
//
// Local-scoped flags (local:"true") exist only on the command they were
// registered on. When the running command does not have such a flag, no
// explicit value is possible, but the declared default (and env override, if
// any) still applies — a default is a default regardless of which command runs.
func (r *FlagRegistry) parseFlag(cmd *cobra.Command, cfg any, tag FlagTag) error {
	flag, err := r.lookupFlag(cmd, tag)
	if err != nil {
		if !tag.Local {
			return fmt.Errorf("looking up flag %q on command %q: %w", tag.Name, cmd.Use, err)
		}

		// Local flag is legitimately absent on this command: no explicit value.
		flag = nil
	}

	var value string

	hasValue := false

	// Priority 1: explicit flag value (only when the flag exists and was set).
	if flag != nil && flag.Changed {
		value = flag.Value.String()
		hasValue = true
	}

	// Priority 2: environment variable
	if !hasValue && tag.Env != "" {
		envName := tag.Env
		if r.envPrefix != "" {
			envName = r.envPrefix + envName
		}

		if envVal, ok := os.LookupEnv(envName); ok {
			value = envVal
			hasValue = true
		}
	}

	// Priority 3: default value
	if !hasValue {
		if tag.Default == "" {
			return nil
		}

		value = tag.Default
	}

	return r.parseAndSetValue(cfg, tag, value)
}

// lookupFlag finds a flag in the command.
func (r *FlagRegistry) lookupFlag(cmd *cobra.Command, tag FlagTag) (*pflag.Flag, error) {
	flag := lookupFlagInCommand(cmd, tag.Name)

	if flag == nil {
		return nil, fmt.Errorf(
			"flag %q not found in command %q: %w",
			tag.Name,
			cmd.Use,
			ErrFlagNotFound,
		)
	}

	return flag, nil
}

// parseAndSetValue parses the flag value via the TypeCodec registry and sets it on config.
func (r *FlagRegistry) parseAndSetValue(cfg any, tag FlagTag, value string) error {
	parsed, err := dispatchParse(r.types, value, tag)
	if err != nil {
		return fmt.Errorf("parsing flag %q with value %q: %w", tag.Name, value, err)
	}

	return setFieldByTag(cfg, tag, parsed, r.types)
}
