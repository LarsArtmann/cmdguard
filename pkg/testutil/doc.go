// Package testutil re-exports github.com/larsartmann/cmdguard/core/testutil so
// the import path consumers on v5.1.0 are pointed at,
// github.com/larsartmann/cmdguard/v5/pkg/testutil, keeps compiling after the
// helpers moved into the engine module (ADR-002, 2026-12-16).
//
// Every exported identifier of core/testutil is passed on: types are type
// aliases, non-generic functions are variable aliases and generic functions
// are thin forwarding wrappers. A value built through one import path is
// therefore the same value through the other, and the *testing.T helpers
// report a failure at the caller's line either way.
//
// New code may import the core path directly. This package is part of the
// root module, so a consumer that wants only the helpers pays for the root
// module's dependency graph; core/testutil does not have that cost.
package testutil
