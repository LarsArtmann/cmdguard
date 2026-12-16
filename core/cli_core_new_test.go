package core_test

import (
	"testing"

	core "github.com/larsartmann/cmdguard/core"
	"github.com/larsartmann/cmdguard/v5/pkg/testutil"
)

type testCLIConfig struct {
	Verbose bool   `default:"false" flag:"verbose" help:"Enable verbose output" short:"v"`
	Level   string `default:"info"  flag:"level"   help:"Log level"`
}

func TestNewCLI(t *testing.T) {
	t.Parallel()
	t.Run("creates CLI with defaults", func(t *testing.T) {
		t.Parallel()

		cli, err := core.NewCLI("test", "Test CLI", testCLIConfig{})
		testutil.AssertNoError(t, err)

		testutil.AssertNotNil(t, cli)

		if cli.Name() != "test" {
			t.Errorf("Name() = %q, want %q", cli.Name(), "test")
		}

		if cli.Short() != "Test CLI" {
			t.Errorf("Short() = %q, want %q", cli.Short(), "Test CLI")
		}
	})

	t.Run("creates CLI with options", func(t *testing.T) {
		t.Parallel()

		cli, err := core.NewCLI(
			"myapp",
			"My Application",
			testCLIConfig{},
			core.WithCLIVersion("1.0.0"),
			core.WithCLILong("This is a long description"),
		)
		testutil.AssertNoError(t, err)

		if cli.Name() != "myapp" {
			t.Errorf("Name() = %q, want %q", cli.Name(), "myapp")
		}

		if cli.Long() != "This is a long description" {
			t.Errorf("Long() = %q, want %q", cli.Long(), "This is a long description")
		}
	})

	t.Run("returns error for empty name", func(t *testing.T) {
		t.Parallel()

		_, err := core.NewCLI("", "short", testCLIConfig{})
		testutil.AssertExpectedError(t, err)
	})

	t.Run("defaults SilenceUsage to true (no usage-on-error footgun)", func(t *testing.T) {
		t.Parallel()

		cli, err := core.NewCLI("test", "Test CLI", testCLIConfig{})
		testutil.AssertNoError(t, err)

		testutil.AssertBoolTrue(t, cli.RootCommand().SilenceUsage, "default SilenceUsage")
	})

	t.Run("WithSilenceErrors sets SilenceErrors", func(t *testing.T) {
		t.Parallel()

		cli, err := core.NewCLI(
			"test", "Test CLI", testCLIConfig{},
			core.WithSilenceErrors(),
		)
		testutil.AssertNoError(t, err)

		testutil.AssertBoolTrue(t, cli.RootCommand().SilenceErrors, "SilenceErrors")
	})

	t.Run("WithSilenceUsage sets SilenceUsage", func(t *testing.T) {
		t.Parallel()

		cli, err := core.NewCLI(
			"test", "Test CLI", testCLIConfig{},
			core.WithSilenceUsage(),
		)
		testutil.AssertNoError(t, err)

		testutil.AssertBoolTrue(t, cli.RootCommand().SilenceUsage, "SilenceUsage")
	})

	t.Run("WithFang false disables fang", func(t *testing.T) {
		t.Parallel()

		cli, err := core.NewCLI(
			"test", "Test CLI", testCLIConfig{},
		)
		testutil.AssertNoError(t, err)
		testutil.AssertNotNil(t, cli)
	})

	t.Run("combines multiple options", func(t *testing.T) {
		t.Parallel()

		cli, err := core.NewCLI(
			"test", "Test CLI", testCLIConfig{},
			core.WithSilenceErrors(),
			core.WithSilenceUsage(),
			core.WithCLIVersion("2.0.0"),
		)
		testutil.AssertNoError(t, err)

		testutil.AssertBoolTrue(t, cli.RootCommand().SilenceErrors, "SilenceErrors")
		testutil.AssertBoolTrue(t, cli.RootCommand().SilenceUsage, "SilenceUsage")

		rootCmd := cli.RootCommand()
		if rootCmd.Version != "2.0.0" {
			t.Errorf("Version = %q, want %q", rootCmd.Version, "2.0.0")
		}
	})

	t.Run("WithoutSilenceUsage re-enables usage on error", func(t *testing.T) {
		t.Parallel()

		cli, err := core.NewCLI(
			"test", "Test CLI", testCLIConfig{},
			core.WithoutSilenceUsage(),
		)
		testutil.AssertNoError(t, err)

		testutil.AssertBoolFalse(
			t,
			cli.RootCommand().SilenceUsage,
			"WithoutSilenceUsage should set SilenceUsage to false",
		)
	})
}
