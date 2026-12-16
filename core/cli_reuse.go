// Repeated-Execute reuse helpers: they clear pflag parse residue from the
// command tree and restore the pristine config struct so one CLI value can
// be executed again in the same process without flags or config from an
// earlier run leaking into the next one.

package core

import (
	"reflect"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

// resetFlagStateForReuse clears pflag parse residue from every command in
// the tree so each Execute starts from the registered defaults. pflag marks
// a flag Changed forever after its first parse and never restores the value,
// so without this reset a second Execute on a reused CLI silently inherits
// the previous parse's flags, including write-action flags like --apply that
// the new args never mentioned. One-execute-per-process CLIs are unaffected.
func (cli *CLI[T]) resetFlagStateForReuse() {
	// Restore the config struct in place: fields without a tag default are
	// never rewritten by ParseFlags, so parse residue would otherwise survive
	// in cli.config even after the pflag reset below. In-place keeps the
	// pointer stable for the DI scope and contexts already holding it.
	if cli.pristineConfig != nil {
		deepCopyValue(reflect.ValueOf(cli.config).Elem(), reflect.ValueOf(cli.pristineConfig).Elem())
	}

	var reset func(cmd *cobra.Command)

	reset = func(cmd *cobra.Command) {
		resetFlagSet(cmd.Flags())
		resetFlagSet(cmd.PersistentFlags())

		for _, sub := range cmd.Commands() {
			reset(sub)
		}
	}

	reset(cli.rootCmd)
}

// resetFlagSet returns every flag in the set to its default value and marks
// it unchanged, undoing what a previous cobra parse did to it.
//
// stringSlice flags get a rebuilt Value instead of a Set call: pflag slice
// values append on every Set after their first write, and their bracketed
// default form ("[a,b]") is not re-readable by their own CSV parser, so
// Set(DefValue) would corrupt the value (a literal "[]" element).
// Other appending pflag kinds (intSlice and friends, reachable only through
// raw cobra escape-hatch flags) parse their bracketed default as an error and
// therefore keep their residue value; Changed=false alone still stops the
// registry from treating them as explicitly set.
func resetFlagSet(flags *pflag.FlagSet) {
	flags.VisitAll(func(f *pflag.Flag) {
		f.Changed = false

		if f.Value == nil {
			return
		}

		if f.Value.Type() == "stringSlice" {
			resetStringSliceFlagValue(f)

			return
		}

		// Best effort: a custom type that rejects its own default string
		// keeps its current value; Changed=false already stops ParseFlags
		// from treating it as explicitly set.
		_ = f.Value.Set(f.DefValue)
	})
}

// resetStringSliceFlagValue rebuilds a stringSlice flag's Value from its
// definition, resetting pflag's internal append cursor and the value in one
// step. The fresh Value is created in a scratch FlagSet and transplanted onto
// the existing flag: re-registering in place would panic (pflag flags cannot
// be redefined), and Set cannot work (append semantics plus a bracketed
// default form pflag's own CSV parser cannot re-read).
func resetStringSliceFlagValue(f *pflag.Flag) {
	scratch := pflag.NewFlagSet(f.Name, pflag.ContinueOnError)

	def := splitSliceValue(f.DefValue)

	if f.Shorthand != "" {
		scratch.StringSliceP(f.Name, f.Shorthand, def, f.Usage)
	} else {
		scratch.StringSlice(f.Name, def, f.Usage)
	}

	if fresh := scratch.Lookup(f.Name); fresh != nil {
		f.Value = fresh.Value
		f.DefValue = fresh.DefValue
	}
}
