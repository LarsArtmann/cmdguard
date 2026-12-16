package lint

import (
	"go/ast"
	"go/token"
	"path/filepath"
	"strings"
)

// crossFileIndex carries the package-level identifier facts of one directory
// group. Go scoping makes only package-level names visible across files, so
// the index deliberately tracks top-level declarations only: function-local
// variables can never be the cross-file gap, and leaking their names would
// blur distinct variables into false positives.
//
// It closes the file-scoped tracing gap of CG003/CG004/CG006: constructor in
// one file + misuse in another (e.g. `var cli, err = NewCLI(...)` in
// setup.go, `cli.SetVersion(...)` in main.go).
type crossFileIndex struct {
	// cliVars are package-level variable names assigned from a cmdguard
	// NewCLI call anywhere in the group.
	cliVars map[string]bool
	// execErrs are package-level variable names assigned from an Execute
	// call on a CLI variable.
	execErrs map[string]bool
	// constructorErrs are package-level variable names assigned from a
	// cmdguard constructor error result (NewCLI/NewCommand/NewParentCommand/
	// AddCommand).
	constructorErrs map[string]bool
}

// dirGroupOf keys a file into its name-tracing group: same directory AND
// same testness. Go compiles non-test and _test.go files of a directory into
// separate packages, so merging their namespaces would conflate variables
// that never coexist.
func dirGroupOf(file *sourceFile) string {
	dir := filepath.Dir(file.relPath)

	if strings.HasSuffix(file.relPath, "_test.go") {
		return dir + "\x00test"
	}

	return dir + "\x00prod"
}

// buildCrossFileIndex walks every file once and unions its package-level
// facts per directory group. Called once from analyze so all rules share the
// result without per-check recomputation or lazy-init races.
//
// Two phases: constructor facts first (their receiver is the imported
// package, resolvable per file), then Execute facts (their receiver is a CLI
// variable, which may be declared in another file — hence phase order).
func buildCrossFileIndex(files []sourceFile) map[string]*crossFileIndex {
	index := map[string]*crossFileIndex{}

	groupFor := func(file *sourceFile) *crossFileIndex {
		key := dirGroupOf(file)

		group, ok := index[key]
		if !ok {
			group = &crossFileIndex{
				cliVars:         map[string]bool{},
				execErrs:        map[string]bool{},
				constructorErrs: map[string]bool{},
			}
			index[key] = group
		}

		return group
	}

	for i := range files {
		file := &files[i]
		group := groupFor(file)

		cmdguardPath := firstCmdguardPath(file.imports)

		file.topLevelVarCalls(func(sel *ast.SelectorExpr) bool {
			if cmdguardPath == "" || sel.Sel == nil || !cmdguardConstructors()[sel.Sel.Name] {
				return false
			}

			return file.selectorFrom(sel, cmdguardPath)
		}, func(names []*ast.Ident, call *ast.CallExpr) {
			sel := selectorExprOf(call)
			if sel == nil || sel.Sel == nil {
				return
			}

			if sel.Sel.Name == "NewCLI" {
				// var cli, err = NewCLI(...): cli is the value slot, err the error.
				addFirstIdent(group.cliVars, names)
			}

			// NewCLI/NewCommand/NewParentCommand/AddCommand: the error is
			// the (last) result.
			addLastIdent(group.constructorErrs, names)
		})
	}

	for i := range files {
		file := &files[i]
		group := groupFor(file)

		// A package-level Execute receiver can be a CLI var this file
		// assigned locally or one another file declared package-level.
		cliVars := file.cliVars()

		for name := range group.cliVars {
			cliVars[name] = true
		}

		file.topLevelVarCalls(func(sel *ast.SelectorExpr) bool {
			if sel == nil || sel.Sel == nil || sel.Sel.Name != "Execute" {
				return false
			}

			receiver, ok := sel.X.(*ast.Ident)

			return ok && cliVars[receiver.Name]
		}, func(names []*ast.Ident, _ *ast.CallExpr) {
			addLastIdent(group.execErrs, names)
		})
	}

	return index
}

// cliVarsFor returns the CLI variable names visible in file: its own
// file-scoped NewCLI assignments plus the group's package-level ones.
func (p *project) cliVarsFor(file *sourceFile) map[string]bool {
	vars := file.cliVars()

	if group := p.crossFile[dirGroupOf(file)]; group != nil {
		for name := range group.cliVars {
			vars[name] = true
		}
	}

	return vars
}

// writeSite is one write-signal call site with the file it sits in, kept for
// the CG012 finding position and message.
type writeSite struct {
	file   *sourceFile
	call   *ast.CallExpr
	signal string
}

// pkgFunc is one package-level function declaration with its file, the unit
// of the handler reachability closure. Methods are excluded: a bare-ident
// call can never reach one.
type pkgFunc struct {
	file *sourceFile
	decl *ast.FuncDecl
}

// handlerReachFor returns the write-signal sites reachable from any command
// handler in file's directory group, or nil when the group has none.
func (p *project) handlerReachFor(file *sourceFile) []writeSite {
	return p.handlerReach[dirGroupOf(file)]
}

// buildHandlerReachIndex walks every prod file once and returns, per
// directory group, the write-signal call sites reachable from any
// NewCommand/NewParentCommand handler func literal — through same-package
// calls by name, transitively. Called once from analyze so CG011 and CG012
// share one reachability computation.
//
// Tracing is deliberately name-based and closure-bounded, the CG003/CG004/CG006
// discipline applied to call graphs: only bare-identifier calls to
// package-level functions of the same directory group are followed. Methods,
// foreign-package calls, and handlers passed as named functions (idents, not
// literals) or through the Builder API stay untraced — the documented CG012
// limitation class, which is also what keeps the negative corpora (whose
// handlers are named functions) clean.
func buildHandlerReachIndex(files []sourceFile) map[string][]writeSite {
	groups := map[string][]*sourceFile{}

	for i := range files {
		file := &files[i]
		if strings.HasSuffix(file.relPath, "_test.go") {
			continue
		}

		key := dirGroupOf(file)
		groups[key] = append(groups[key], file)
	}

	index := make(map[string][]writeSite, len(groups))

	for key, groupFiles := range groups {
		if sites := reachableWriteSites(groupFiles); len(sites) > 0 {
			index[key] = sites
		}
	}

	return index
}

// reachableWriteSites computes the write-signal sites one directory group's
// handlers reach: each handler literal body plus every package-level function
// it reaches through bare-ident calls, with one exemption — a function whose
// body renders through the output battery contributes none of its sites.
func reachableWriteSites(groupFiles []*sourceFile) []writeSite {
	funcs := collectGroupFuncs(groupFiles)

	var sites []writeSite

	seen := map[token.Pos]bool{}

	addSite := func(site writeSite) {
		if seen[site.call.Pos()] {
			return
		}

		seen[site.call.Pos()] = true
		sites = append(sites, site)
	}

	scanBody := func(file *sourceFile, body *ast.BlockStmt) {
		if bodyHasBatteryRender(body) {
			return
		}

		ast.Inspect(body, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}

			if signal := writeSignalOf(file, call); signal != "" {
				addSite(writeSite{file: file, call: call, signal: signal})
			}

			return true
		})
	}

	for _, file := range groupFiles {
		cmdguardPath := firstCmdguardPath(file.imports)
		if cmdguardPath == "" {
			continue
		}

		for _, body := range handlerLiteralsIn(file, cmdguardPath) {
			scanBody(file, body)
			scanHandlerCallees(body, funcs, scanBody)
		}
	}

	return sites
}

// collectGroupFuncs indexes one directory group's package-level functions by
// name — the only units a bare-ident call can reach.
func collectGroupFuncs(groupFiles []*sourceFile) map[string]*pkgFunc {
	funcs := make(map[string]*pkgFunc, len(groupFiles))

	for _, file := range groupFiles {
		for _, decl := range file.file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Recv != nil || fn.Name == nil || fn.Body == nil {
				continue
			}

			funcs[fn.Name.Name] = &pkgFunc{file: file, decl: fn}
		}
	}

	return funcs
}

// scanHandlerCallees walks the transitive same-package call closure of one
// handler literal, scanning each reached function for write signals.
func scanHandlerCallees(body *ast.BlockStmt, funcs map[string]*pkgFunc, scanBody func(*sourceFile, *ast.BlockStmt)) {
	visited := map[string]bool{}
	queue := bareIdentCalls(body)

	for len(queue) > 0 {
		name := queue[0]
		queue = queue[1:]

		if visited[name] {
			continue
		}

		visited[name] = true

		fn, ok := funcs[name]
		if !ok {
			continue
		}

		scanBody(fn.file, fn.decl.Body)
		queue = append(queue, bareIdentCalls(fn.decl.Body)...)
	}
}

// handlerLiteralsIn returns the func-literal bodies passed as top-level
// arguments of NewCommand/NewParentCommand calls in the file. Named handlers
// (an identifier argument) and option-carried hooks (a literal nested inside
// a WithPreRunE option call) stay untraced — the documented limitation class.
func handlerLiteralsIn(file *sourceFile, cmdguardPath string) []*ast.BlockStmt {
	var literals []*ast.BlockStmt

	ast.Inspect(file.file, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}

		if !file.isSelectorCall(call, cmdguardPath, "NewCommand") &&
			!file.isSelectorCall(call, cmdguardPath, "NewParentCommand") {
			return true
		}

		for _, arg := range call.Args {
			if lit, ok := arg.(*ast.FuncLit); ok && lit.Body != nil {
				literals = append(literals, lit.Body)
			}
		}

		return true
	})

	return literals
}

// execErrIdentsFor returns the error identifiers of Execute calls visible in
// file: its own file-scoped ones plus the group's package-level ones.
func (p *project) execErrIdentsFor(file *sourceFile, cliVars map[string]bool) map[string]bool {
	errs := collectExecuteErrIdents(file.file, cliVars)

	if group := p.crossFile[dirGroupOf(file)]; group != nil {
		for name := range group.execErrs {
			errs[name] = true
		}
	}

	return errs
}

// constructorErrIdentsFor returns the constructor-error identifiers visible
// in file from the group's package-level declarations (function-body locals
// stay with the body-local analysis of the check itself).
func (p *project) constructorErrIdentsFor(file *sourceFile) map[string]bool {
	if group := p.crossFile[dirGroupOf(file)]; group != nil {
		return group.constructorErrs
	}

	return nil
}

// cmdguardConstructors returns the constructor symbol set shared by the
// panic check and the cross-file index (fresh map per call; called once per
// analyze, so the allocation is irrelevant).
func cmdguardConstructors() map[string]bool {
	return map[string]bool{
		"NewCLI":           true,
		"NewCommand":       true,
		"NewParentCommand": true,
		"AddCommand":       true,
	}
}

// topLevelVarCalls visits package-level var declarations whose value is a
// selector call the match function accepts. For `var a, b = f()` (one call,
// many names) visit receives all names; for `var a = f(), b = g()` it
// receives each call with its aligned name. Declarations that are not calls
// are skipped.
func (f *sourceFile) topLevelVarCalls(
	match func(*ast.SelectorExpr) bool,
	visit func(names []*ast.Ident, call *ast.CallExpr),
) {
	for _, decl := range f.file.Decls {
		gen, ok := decl.(*ast.GenDecl)
		if !ok || gen.Tok != token.VAR {
			continue
		}

		for _, spec := range gen.Specs {
			valueSpec, ok := spec.(*ast.ValueSpec)
			if !ok {
				continue
			}

			for i, value := range valueSpec.Values {
				call, ok := value.(*ast.CallExpr)
				if !ok {
					continue
				}

				sel := selectorExprOf(call)
				if sel == nil || !match(sel) {
					continue
				}

				visit(alignedNames(valueSpec, i), call)
			}
		}
	}
}

// alignedNames resolves which declared identifiers a spec's i-th value
// feeds: index-aligned when counts match, all names for a single
// multi-return call, and none when the shape is unclear.
func alignedNames(spec *ast.ValueSpec, i int) []*ast.Ident {
	switch {
	case len(spec.Values) == len(spec.Names):
		if i < len(spec.Names) {
			return spec.Names[i : i+1]
		}
	case len(spec.Values) == 1 && len(spec.Names) > 1:
		return spec.Names
	}

	return nil
}

// addFirstIdent records the leading identifier of names (the value slot of
// a (value, error) call) into the set, skipping blank identifiers.
func addFirstIdent(set map[string]bool, names []*ast.Ident) {
	if len(names) == 0 {
		return
	}

	first := names[0]
	if first != nil && first.Name != "_" {
		set[first.Name] = true
	}
}

// addLastIdent records the final identifier of names (the error slot of a
// (value, error) call) into the set, skipping blank identifiers.
func addLastIdent(set map[string]bool, names []*ast.Ident) {
	if len(names) == 0 {
		return
	}

	last := names[len(names)-1]
	if last != nil && last.Name != "_" {
		set[last.Name] = true
	}
}
