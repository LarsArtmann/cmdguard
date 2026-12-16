package core_test

import (
	"sync"
	"testing"

	core "github.com/larsartmann/cmdguard/core"
)

func TestWithDILogging(t *testing.T) {
	t.Parallel()

	t.Run("captures DI log output", func(t *testing.T) {
		t.Parallel()

		var mu sync.Mutex
		var logs []string

		cli, err := core.NewCLI(
			"test", "Test", testCLIConfig{},
			core.WithDILogging(func(format string, args ...any) {
				mu.Lock()
				logs = append(logs, format)
				mu.Unlock()
			}),
		)
		if err != nil {
			t.Fatalf("NewCLI failed: %v", err)
		}

		err = cli.ExecuteWithArgs(t.Context(), []string{})
		if err == nil {
			t.Log("Execute completed")
		}

		mu.Lock()
		captured := len(logs)
		mu.Unlock()

		if captured == 0 {
			t.Error("expected DI log output to be captured")
		}
	})

	t.Run("no logging when option not set", func(t *testing.T) {
		t.Parallel()

		cli, err := core.NewCLI("test", "Test", testCLIConfig{})
		if err != nil {
			t.Fatalf("NewCLI failed: %v", err)
		}

		err = cli.ExecuteWithArgs(t.Context(), []string{})
		if err == nil {
			t.Log("Execute completed without logging")
		}
	})
}

func TestNewScopeWithOpts(t *testing.T) {
	t.Parallel()

	t.Run("creates scope with custom opts", func(t *testing.T) {
		t.Parallel()

		scope := core.NewScopeWithOpts("test", nil)
		if scope == nil {
			t.Fatal("NewScopeWithOpts returned nil")
		}

		if scope.Name() != "test" {
			t.Errorf("Name = %q, want %q", scope.Name(), "test")
		}
	})
}
