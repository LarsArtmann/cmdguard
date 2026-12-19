package testutil_test

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// coreTestutilDir is the engine module's testutil package, relative to this
// package's directory (a test binary runs with its package dir as cwd).
const coreTestutilDir = "../../core/testutil"

// declKind names how a top-level identifier is declared.
type declKind string

const (
	kindFunc  declKind = "func"
	kindType  declKind = "type"
	kindVar   declKind = "var"
	kindConst declKind = "const"
)

// decl is one exported top-level identifier together with the shape of its
// declaration that the parity test compares between the two packages.
type decl struct {
	kind       declKind
	typeParams int    // number of type parameters
	params     int    // number of parameters (functions)
	results    int    // number of results (functions)
	alias      string // "testutil.Name" when the declaration aliases the core identifier, "" otherwise
	forwards   bool   // a wrapper function whose body calls testutil.<its own name>
}

// TestReexportParity pins the contract of this package: every exported
// top-level identifier of core/testutil is passed on under the same name and
// as the same kind of declaration, so a helper added to core/testutil fails
// here until it is re-exported. Both sides are read from source, so the test
// needs neither reflection nor a type-checker.
func TestReexportParity(t *testing.T) {
	t.Parallel()

	fset := token.NewFileSet()

	core := exportedDecls(t, fset, coreTestutilDir)
	ours := exportedDecls(t, fset, ".")

	for _, anchor := range []string{"AssertEqual", "VerifyExitMatrix", "ExitRunner", "FindDeadSentinels"} {
		if _, ok := core[anchor]; !ok {
			t.Fatalf(
				"core/testutil no longer declares %s: the scan reads the wrong directory (%s)",
				anchor,
				coreTestutilDir,
			)
		}
	}

	tests := []struct {
		name  string
		check func(t *testing.T, core, ours map[string]decl)
	}{
		{"every core/testutil export is re-exported", checkCompleteReexport},
		{"nothing is exported beyond core/testutil", checkNoExtraExports},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			tc.check(t, core, ours)
		})
	}
}

// checkCompleteReexport fails naming every core/testutil export this package
// does not pass on, and every re-export whose declaration shape differs.
func checkCompleteReexport(t *testing.T, core, ours map[string]decl) {
	t.Helper()

	missing := make([]string, 0, len(core))
	mismatched := make([]string, 0, len(core))

	for _, name := range slices.Sorted(maps.Keys(core)) {
		got, ok := ours[name]
		if !ok {
			missing = append(missing, name)

			continue
		}

		if err := core[name].matches(name, got); err != nil {
			mismatched = append(mismatched, fmt.Sprintf("%s: %v", name, err))
		}
	}

	if len(missing) > 0 {
		t.Errorf(
			"%d core/testutil export(s) are not re-exported by this package; add an alias or a wrapper for: %s",
			len(missing),
			strings.Join(missing, ", "),
		)
	}

	if len(mismatched) > 0 {
		t.Errorf(
			"%d re-export(s) do not match their core/testutil declaration:\n%s",
			len(mismatched),
			strings.Join(mismatched, "\n"),
		)
	}
}

// checkNoExtraExports fails naming every identifier this package exports
// that core/testutil does not declare.
func checkNoExtraExports(t *testing.T, core, ours map[string]decl) {
	t.Helper()

	extra := make([]string, 0, len(ours))

	for _, name := range slices.Sorted(maps.Keys(ours)) {
		if _, ok := core[name]; !ok {
			extra = append(extra, name)
		}
	}

	if len(extra) > 0 {
		t.Errorf(
			"this package only re-exports core/testutil; remove or move into core/testutil: %s",
			strings.Join(extra, ", "),
		)
	}
}

// matches reports how got (this package's declaration) fails to re-export d
// (core's declaration) under the given name.
func (d decl) matches(name string, got decl) error {
	wantAlias := "testutil." + name

	if d.kind == kindFunc {
		return d.matchesFunc(wantAlias, got)
	}

	if got.kind != d.kind {
		return fmt.Errorf("declared as %s here, %s in core/testutil", got.kind, d.kind)
	}

	if got.typeParams != d.typeParams {
		return fmt.Errorf("%d type parameter(s) here, %d in core/testutil", got.typeParams, d.typeParams)
	}

	if got.alias != wantAlias {
		return fmt.Errorf("not an alias of %s", wantAlias)
	}

	return nil
}

// matchesFunc applies the function rule: a non-generic function is normally a
// variable alias of the same-named core function (the alias IS that function,
// so the signature cannot differ); a wrapper is accepted only with the same
// number of type parameters, parameters and results as in core/testutil and
// only when it forwards to the same-named core function. A generic function
// has to take the wrapper route.
func (d decl) matchesFunc(wantAlias string, got decl) error {
	if got.kind == kindVar {
		if d.typeParams != 0 {
			return fmt.Errorf("generic function cannot be a variable alias; write a wrapper that calls %s", wantAlias)
		}

		if got.alias != wantAlias {
			return fmt.Errorf("not an alias of %s", wantAlias)
		}

		return nil
	}

	if got.kind != kindFunc {
		return fmt.Errorf("declared as %s here, %s in core/testutil", got.kind, kindFunc)
	}

	if got.typeParams != d.typeParams || got.params != d.params || got.results != d.results {
		return fmt.Errorf(
			"wrapper has %d type parameter(s), %d parameter(s), %d result(s); core/testutil has %d, %d, %d",
			got.typeParams,
			got.params,
			got.results,
			d.typeParams,
			d.params,
			d.results,
		)
	}

	if !got.forwards {
		return fmt.Errorf("wrapper does not call %s", wantAlias)
	}

	return nil
}

// exportedDecls parses the non-test Go files of dir (not recursively, so a
// testdata tree is not read) and returns every exported package-level
// identifier of package testutil with its shape.
func exportedDecls(t *testing.T, fset *token.FileSet, dir string) map[string]decl {
	t.Helper()

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("reading %s: %v", dir, err)
	}

	decls := make(map[string]decl)

	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}

		path := filepath.Join(dir, name)

		file, parseErr := parser.ParseFile(fset, path, nil, 0)
		if parseErr != nil {
			t.Fatalf("parsing %s: %v", path, parseErr)
		}

		if file.Name.Name != "testutil" {
			t.Fatalf("%s is package %s, want testutil", path, file.Name.Name)
		}

		collectDecls(file, decls)
	}

	return decls
}

// collectDecls records every exported package-level declaration of file.
func collectDecls(file *ast.File, decls map[string]decl) {
	for _, node := range file.Decls {
		switch typed := node.(type) {
		case *ast.FuncDecl:
			if typed.Recv != nil || !typed.Name.IsExported() {
				continue
			}

			decls[typed.Name.Name] = decl{
				kind:       kindFunc,
				typeParams: fieldCount(typed.Type.TypeParams),
				params:     fieldCount(typed.Type.Params),
				results:    fieldCount(typed.Type.Results),
				forwards:   callsCore(typed, typed.Name.Name),
			}
		case *ast.GenDecl:
			collectGenDecl(typed, decls)
		}
	}
}

// collectGenDecl records the exported specs of one import-free GenDecl.
func collectGenDecl(node *ast.GenDecl, decls map[string]decl) {
	switch node.Tok {
	case token.TYPE:
		for _, spec := range node.Specs {
			typeSpec, ok := spec.(*ast.TypeSpec)
			if !ok || !typeSpec.Name.IsExported() {
				continue
			}

			decls[typeSpec.Name.Name] = decl{
				kind:       kindType,
				typeParams: fieldCount(typeSpec.TypeParams),
				alias:      aliasTarget(typeSpec.Type),
			}
		}
	case token.VAR, token.CONST:
		kind := kindVar
		if node.Tok == token.CONST {
			kind = kindConst
		}

		for _, spec := range node.Specs {
			valueSpec, ok := spec.(*ast.ValueSpec)
			if !ok {
				continue
			}

			for _, name := range valueSpec.Names {
				if !name.IsExported() {
					continue
				}

				alias := ""
				if len(valueSpec.Names) == 1 && len(valueSpec.Values) == 1 {
					alias = aliasTarget(valueSpec.Values[0])
				}

				decls[name.Name] = decl{kind: kind, alias: alias}
			}
		}
	}
}

// fieldCount counts the names a parameter, result or type-parameter list
// declares: a field without names (`error`) counts once, a field with
// several names (`got, want T`) counts once per name.
func fieldCount(fields *ast.FieldList) int {
	if fields == nil {
		return 0
	}

	count := 0
	for _, field := range fields.List {
		if len(field.Names) == 0 {
			count++

			continue
		}

		count += len(field.Names)
	}

	return count
}

// aliasTarget reports "testutil.Name" when expr is the core identifier Name
// (optionally instantiated, `testutil.X[T]`), and "" for anything else.
func aliasTarget(expr ast.Expr) string {
	switch typed := expr.(type) {
	case *ast.SelectorExpr:
		if pkg, ok := typed.X.(*ast.Ident); ok && pkg.Name == "testutil" {
			return "testutil." + typed.Sel.Name
		}
	case *ast.IndexExpr:
		return aliasTarget(typed.X)
	case *ast.IndexListExpr:
		return aliasTarget(typed.X)
	}

	return ""
}

// callsCore reports whether fn's body calls testutil.name.
func callsCore(fn *ast.FuncDecl, name string) bool {
	if fn.Body == nil {
		return false
	}

	found := false

	ast.Inspect(fn.Body, func(node ast.Node) bool {
		call, ok := node.(*ast.CallExpr)
		if !ok {
			return true
		}

		found = aliasTarget(call.Fun) == "testutil."+name

		return !found
	})

	return found
}
