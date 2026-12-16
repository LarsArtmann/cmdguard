package core

import (
	"errors"
	"fmt"
	"reflect"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

// Every flag-parse failure carries ErrFlagParseFailed, whoever detects it.
// cmdguard's own parse step wraps through flagParseErrorf, and cobra's parse
// step (unknown flag, missing value, unknown shorthand) is covered by the
// root FlagErrorFunc below. The sentinel is what lets the fact table, the
// Hint line, and ExitCodePolicy.ByClass reach these usage errors.

// flagParseErrorf wraps err with ErrFlagParseFailed in front of the message
// prefix that format describes, e.g. "failed to parse flags: parsing global
// flags: ...". An err that already carries the sentinel gets only the prefix,
// so no message repeats the sentinel text.
func flagParseErrorf(err error, format string, args ...any) error {
	site := fmt.Sprintf(format, args...)

	if errors.Is(err, ErrFlagParseFailed) {
		return fmt.Errorf("%s: %w", site, err)
	}

	return fmt.Errorf("%w: %s: %w", ErrFlagParseFailed, site, err)
}

// setupFlagErrorHook installs cmdguard's flag-error hook on the root command.
//
// Cobra resolves a command's FlagErrorFunc by walking up the parent chain, so
// this one assignment covers every command, including raw cobra subcommands
// added through RootCommand. It is what lets cobra's own parse errors carry
// ErrFlagParseFailed.
func (cli *CLI[T]) setupFlagErrorHook() {
	cli.flagErrorHook = newFlagErrorHook(nil)
	cli.rootCmd.SetFlagErrorFunc(cli.flagErrorHook)
}

// reconcileFlagErrorHooks runs before each Execute. After construction a
// consumer may replace the root's hook or set one on a subcommand through raw
// cobra; such a hook shadows cmdguard's, so it is wrapped rather than dropped
// and its error is the one that gets tagged. A hook cmdguard installed is
// recognized and left alone, so repeated Execute calls never nest wrappers.
func (cli *CLI[T]) reconcileFlagErrorHooks() {
	if cli.flagErrorHook == nil {
		cli.setupFlagErrorHook()
	}

	var walk func(cmd *cobra.Command)

	walk = func(cmd *cobra.Command) {
		if current := cmd.FlagErrorFunc(); !isSameFunc(current, cli.flagErrorHook) {
			cmd.SetFlagErrorFunc(newFlagErrorHook(current))
		}

		for _, sub := range cmd.Commands() {
			walk(sub)
		}
	}

	walk(cli.rootCmd)
}

// newFlagErrorHook returns a FlagErrorFunc that tags cobra's parse error with
// ErrFlagParseFailed. consumer is the hook the consumer installed through raw
// cobra; it stays in the loop and its error is the one being tagged.
func newFlagErrorHook(consumer func(*cobra.Command, error) error) func(*cobra.Command, error) error {
	return func(c *cobra.Command, err error) error {
		if consumer != nil {
			err = consumer(c, err)
		}

		return wrapFlagParseError(c, err)
	}
}

// isSameFunc reports whether a and b are the same function. Func values are
// not comparable in Go, so the code pointer stands in for identity; every hook
// cmdguard installs comes from the one closure in newFlagErrorHook and shares
// that pointer.
func isSameFunc(a, b func(*cobra.Command, error) error) bool {
	return reflect.ValueOf(a).Pointer() == reflect.ValueOf(b).Pointer()
}

// wrapFlagParseError attaches ErrFlagParseFailed to an error from cobra's
// parse step. An unknown long flag close to a name the command accepts also
// gets a "(did you mean --x?)" suggestion. A nil error (a consumer hook that
// swallowed the failure) and an error that already carries the sentinel are
// returned unchanged.
func wrapFlagParseError(c *cobra.Command, err error) error {
	if err == nil || errors.Is(err, ErrFlagParseFailed) {
		return err
	}

	if name, ok := unknownLongFlag(err); ok {
		if suggestion, found := SuggestFlag(acceptedFlagNames(c), name); found {
			return NewFlagErrorWithSuggestion(name, fmt.Errorf("%w: %w", ErrFlagParseFailed, err), suggestion)
		}
	}

	return fmt.Errorf("%w: %w", ErrFlagParseFailed, err)
}

// unknownLongFlag returns the misspelled name behind err when err is pflag's
// unknown-long-flag error. The shorthand variant names a single character,
// too short to match a flag name, so it yields no suggestion.
func unknownLongFlag(err error) (string, bool) {
	notExist, ok := errors.AsType[*pflag.NotExistError](err)
	if !ok || notExist.GetSpecifiedShortnames() != "" || notExist.GetSpecifiedName() == "" {
		return "", false
	}

	return notExist.GetSpecifiedName(), true
}

// acceptedFlagNames lists the flags cmd accepts, the candidates for a
// suggestion. Cobra merges inherited persistent flags into Flags() before it
// parses, so they are included; hidden flags stay hidden.
func acceptedFlagNames(cmd *cobra.Command) []string {
	var names []string

	cmd.Flags().VisitAll(func(flag *pflag.Flag) {
		if !flag.Hidden {
			names = append(names, flag.Name)
		}
	})

	return names
}
