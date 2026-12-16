package core_test

import (
	"context"
	"testing"

	"github.com/samber/do/v2"

	core "github.com/larsartmann/cmdguard/core"
)

type realService struct {
	Name string
}

// provideRealService registers a realService factory that constructs an instance
// with the given name. Used by override and clone-scope tests.
func provideRealService(t *testing.T, scope *core.Scope, name string) {
	t.Helper()

	err := core.Provide(scope, func(i do.Injector) (*realService, error) {
		return &realService{Name: name}, nil
	})
	if err != nil {
		t.Fatalf("Provide failed: %v", err)
	}
}

func TestOverride(t *testing.T) {
	t.Parallel()

	t.Run("replaces service provider with mock", func(t *testing.T) {
		t.Parallel()

		scope := core.NewScope("test")

		provideRealService(t, scope, "real")

		err := core.Override(scope, func(i do.Injector) (*realService, error) {
			return &realService{Name: "mock"}, nil
		})
		if err != nil {
			t.Fatalf("Override failed: %v", err)
		}

		svc, err := core.Invoke[*realService](scope)
		if err != nil {
			t.Fatalf("Invoke failed: %v", err)
		}

		if svc.Name != "mock" {
			t.Errorf("Name = %q, want %q", svc.Name, "mock")
		}
	})

	t.Run("returns error for nil scope", func(t *testing.T) {
		t.Parallel()

		err := core.Override(nil, func(i do.Injector) (*realService, error) {
			return &realService{}, nil
		})
		if err == nil {
			t.Fatal("expected error for nil scope")
		}
	})
}

func TestOverrideValue(t *testing.T) {
	t.Parallel()

	t.Run("replaces pre-constructed value", func(t *testing.T) {
		t.Parallel()

		scope := core.NewScope("test")

		err := core.ProvideValue(scope, &realService{Name: "original"})
		if err != nil {
			t.Fatalf("ProvideValue failed: %v", err)
		}

		err = core.OverrideValue(scope, &realService{Name: "overridden"})
		if err != nil {
			t.Fatalf("OverrideValue failed: %v", err)
		}

		svc, err := core.Invoke[*realService](scope)
		if err != nil {
			t.Fatalf("Invoke failed: %v", err)
		}

		if svc.Name != "overridden" {
			t.Errorf("Name = %q, want %q", svc.Name, "overridden")
		}
	})

	t.Run("returns error for nil scope", func(t *testing.T) {
		t.Parallel()

		err := core.OverrideValue(nil, &realService{})
		if err == nil {
			t.Fatal("expected error for nil scope")
		}
	})
}

func TestCloneScope(t *testing.T) {
	t.Parallel()

	t.Run("creates independent scope with same registrations", func(t *testing.T) {
		t.Parallel()

		scope := core.NewScope("test")

		err := core.ProvideValue(scope, &realService{Name: "original"})
		if err != nil {
			t.Fatalf("ProvideValue failed: %v", err)
		}

		cloned := core.CloneScope(scope)

		svc, err := core.Invoke[*realService](cloned)
		if err != nil {
			t.Fatalf("Invoke on cloned failed: %v", err)
		}

		if svc.Name != "original" {
			t.Errorf("cloned Name = %q, want %q", svc.Name, "original")
		}
	})

	t.Run("override in clone does not affect original", func(t *testing.T) {
		t.Parallel()

		scope := core.NewScope("test")

		err := core.ProvideValue(scope, &realService{Name: "original"})
		if err != nil {
			t.Fatalf("ProvideValue failed: %v", err)
		}

		cloned := core.CloneScope(scope)

		err = core.OverrideValue(cloned, &realService{Name: "mocked"})
		if err != nil {
			t.Fatalf("OverrideValue failed: %v", err)
		}

		clonedSvc, err := core.Invoke[*realService](cloned)
		if err != nil {
			t.Fatalf("Invoke on cloned failed: %v", err)
		}

		originalSvc, err := core.Invoke[*realService](scope)
		if err != nil {
			t.Fatalf("Invoke on original failed: %v", err)
		}

		if clonedSvc.Name != "mocked" {
			t.Errorf("cloned Name = %q, want %q", clonedSvc.Name, "mocked")
		}

		if originalSvc.Name != "original" {
			t.Errorf("original Name = %q, want %q", originalSvc.Name, "original")
		}
	})

	t.Run("cloned scope invokes original providers", func(t *testing.T) {
		t.Parallel()

		scope := core.NewScope("test")

		provideRealService(t, scope, "lazy-original")

		cloned := core.CloneScope(scope)

		svc, err := core.Invoke[*realService](cloned)
		if err != nil {
			t.Fatalf("Invoke on cloned failed: %v", err)
		}

		if svc.Name != "lazy-original" {
			t.Errorf("Name = %q, want %q", svc.Name, "lazy-original")
		}
	})

	t.Run("cloned scope supports shutdown", func(t *testing.T) {
		t.Parallel()

		scope := core.NewScope("test")
		cloned := core.CloneScope(scope)

		err := cloned.Shutdown(context.Background())
		if err != nil {
			t.Errorf("Shutdown failed: %v", err)
		}
	})
}
