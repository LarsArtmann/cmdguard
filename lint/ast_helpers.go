package lint

import (
	"go/ast"
	"go/token"
	"strings"
)

// selectorExprOf returns the selector expression naming the called
// function, unwrapping generic instantiations: `pkg.NewCLI[T](...)`
// (IndexExpr) and `pkg.NewCommand[T, F](...)` (IndexListExpr) wrap the
// selector in type arguments. cmdguard's constructors are generic, so
// every rule must see through them or generic call sites go unlinted.
func selectorExprOf(call *ast.CallExpr) *ast.SelectorExpr {
	if call == nil || call.Fun == nil {
		return nil
	}

	switch fun := call.Fun.(type) {
	case *ast.SelectorExpr:
		return fun
	case *ast.IndexExpr:
		sel, _ := fun.X.(*ast.SelectorExpr)

		return sel
	case *ast.IndexListExpr:
		sel, _ := fun.X.(*ast.SelectorExpr)

		return sel
	default:
		return nil
	}
}

// isSelectorCall reports whether call's function expression is a selector
// `pkgName.Sel` where pkgName resolves to importPath in this file (a dot
// import makes every selector match).
func (f *sourceFile) isSelectorCall(call *ast.CallExpr, importPath, symbol string) bool {
	if call == nil || call.Fun == nil {
		return false
	}

	sel := selectorExprOf(call)
	if sel == nil || sel.Sel == nil || sel.Sel.Name != symbol {
		return false
	}

	return f.selectorFrom(sel, importPath)
}

// selectorFrom reports whether sel's receiver expression resolves to the
// given import path in this file.
func (f *sourceFile) selectorFrom(sel *ast.SelectorExpr, importPath string) bool {
	ident, ok := sel.X.(*ast.Ident)
	if !ok {
		return false
	}

	if resolved, ok := f.imports[ident.Name]; ok {
		return resolved == importPath
	}

	// A dot import places the package's symbols in file scope directly, so
	// any bare selector could be from it.
	if _, ok := f.imports["."]; ok {
		return true
	}

	return false
}

// isMethodCallOn reports whether call is `recvIdent.Sel(...)` where recvIdent
// has the given name. This is deliberately name-based (dataflow-lite): the
// caller guarantees recvIdent was traced to the relevant construction site.
func isMethodCallOn(call *ast.CallExpr, recvIdent, method string) bool {
	if call == nil || call.Fun == nil {
		return false
	}

	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok || sel.Sel == nil || sel.Sel.Name != method {
		return false
	}

	ident, ok := sel.X.(*ast.Ident)

	return ok && ident.Name == recvIdent
}

// visitCallAssignments walks every assignment in root whose right side is a
// call matching match, invoking visit with the call and the identifiers
// receiving its results. It handles both the pairwise form (`x := f()`,
// one LHS per RHS) and the multi-value form (`v, err := f()`, two LHS for
// one RHS): in the multi-value form all LHS identifiers belong to the call.
func visitCallAssignments(
	root ast.Node,
	match func(*ast.CallExpr) bool,
	visit func(call *ast.CallExpr, resultIdents []string),
) {
	ast.Inspect(root, func(n ast.Node) bool {
		assign, ok := n.(*ast.AssignStmt)
		if !ok {
			return true
		}

		for i, rhs := range assign.Rhs {
			call, ok := rhs.(*ast.CallExpr)
			if !ok || !match(call) {
				continue
			}

			visit(call, lhsIdentsFor(assign, i))
		}

		return true
	})
}

// lhsIdentsFor returns the LHS identifiers that receive the result of the
// call at assign.Rhs[i].
func lhsIdentsFor(assign *ast.AssignStmt, rhsIndex int) []string {
	var idents []string

	if len(assign.Lhs) > len(assign.Rhs) {
		// Multi-value form: every LHS identifier receives one result of the
		// single call (e.g. `v, err := NewCLI(...)`).
		for _, lhs := range assign.Lhs {
			if ident, ok := lhs.(*ast.Ident); ok {
				idents = append(idents, ident.Name)
			}
		}

		return idents
	}

	if rhsIndex < len(assign.Lhs) {
		if ident, ok := assign.Lhs[rhsIndex].(*ast.Ident); ok {
			idents = append(idents, ident.Name)
		}
	}

	return idents
}

// callArgIsRootCommand reports whether any argument of call is a
// `x.RootCommand()` selector call or an identifier previously assigned from
// one (tracked in rootCommandIdents).
func (f *sourceFile) callArgIsRootCommand(call *ast.CallExpr, rootCommandIdents map[string]bool) bool {
	for _, arg := range call.Args {
		switch expr := arg.(type) {
		case *ast.CallExpr:
			if sel, ok := expr.Fun.(*ast.SelectorExpr); ok && sel.Sel != nil && sel.Sel.Name == "RootCommand" {
				return true
			}
		case *ast.Ident:
			if rootCommandIdents[expr.Name] {
				return true
			}
		}
	}

	return false
}

// collectRootCommandIdents returns the identifiers in the file assigned from
// `x.RootCommand()` calls (e.g. `root := cli.RootCommand()`).
func collectRootCommandIdents(file *ast.File) map[string]bool {
	idents := map[string]bool{}

	visitCallAssignments(file, func(call *ast.CallExpr) bool {
		sel, ok := call.Fun.(*ast.SelectorExpr)

		return ok && sel.Sel != nil && sel.Sel.Name == "RootCommand"
	}, func(_ *ast.CallExpr, resultIdents []string) {
		for _, name := range resultIdents {
			idents[name] = true
		}
	})

	return idents
}

// cliVars returns identifiers assigned from `<cmdguard>.NewCLI(...)` calls in
// the file (the value identifier of each assignment). These are treated as
// cmdguard CLI values for the dataflow-lite rules CG004 and CG006.
func (f *sourceFile) cliVars() map[string]bool {
	vars := map[string]bool{}

	visitCallAssignments(f.file, func(call *ast.CallExpr) bool {
		return f.isSelectorCall(call, firstCmdguardPath(f.imports), "NewCLI")
	}, func(_ *ast.CallExpr, resultIdents []string) {
		if len(resultIdents) > 0 {
			vars[resultIdents[0]] = true
		}
	})

	return vars
}

// firstCmdguardPath returns one import path in the file that belongs to the
// cmdguard core module (major-versioned), preferring the current major. It
// exists so symbol matching (NewCLI, NewCommand, ...) resolves against the
// core package whichever major the file imports.
func firstCmdguardPath(imports map[string]string) string {
	fallback := ""

	for _, importPath := range imports {
		if majorOf(importPath) == CurrentMajor {
			return importPath
		}

		if fallback == "" && majorOf(importPath) != "" {
			fallback = importPath
		}
	}

	return fallback
}

// forFuncs invokes fn for every function body in the file (declarations and
// literals). Rules that reason about intra-function dataflow use this to keep
// their tracking function-scoped.
func forFuncs(file *ast.File, fn func(body *ast.BlockStmt)) {
	ast.Inspect(file, func(n ast.Node) bool {
		switch fnNode := n.(type) {
		case *ast.FuncDecl:
			if fnNode.Body != nil {
				fn(fnNode.Body)
			}
		case *ast.FuncLit:
			if fnNode.Body != nil {
				fn(fnNode.Body)
			}
		}

		return true
	})
}

// cmdguardConstructorErrIdents walks a function body and returns the names of
// identifiers that receive the error return of a cmdguard constructor call
// (`x, err := v5.NewCommand(...)`, `err := v5.AddCommand(...)`, and the
// if-init form `if err := v5.AddCommand(...); err != nil`).
func (f *sourceFile) cmdguardConstructorErrIdents(body *ast.BlockStmt) map[string]bool {
	constructorNames := map[string]bool{
		"NewCLI":           true,
		"NewCommand":       true,
		"NewParentCommand": true,
		"AddCommand":       true,
	}
	cmdguardPath := firstCmdguardPath(f.imports)
	errs := map[string]bool{}

	if cmdguardPath == "" {
		return errs
	}

	visitCallAssignments(body, func(call *ast.CallExpr) bool {
		sel := selectorExprOf(call)
		if sel == nil || sel.Sel == nil {
			// Dot import: constructors land in file scope as bare
			// identifiers (`NewCLI(...)` under `. "…/v5/pkg/cmdguard/v5"`),
			// so the call carries no selector to resolve. Match on the name
			// only when THIS file dot-imports a cmdguard core package —
			// a dot import makes every bare name unambiguous file scope.
			if ident, ok := call.Fun.(*ast.Ident); ok && constructorNames[ident.Name] {
				path, dot := f.imports["."]

				return dot && majorOf(path) != ""
			}

			return false
		}

		if !constructorNames[sel.Sel.Name] {
			return false
		}

		return f.selectorFrom(sel, cmdguardPath)
	}, func(_ *ast.CallExpr, resultIdents []string) {
		// Error result is the last identifier (NewCLI/NewCommand return
		// (value, error); AddCommand returns just error, which is also last).
		if len(resultIdents) > 0 {
			errs[resultIdents[len(resultIdents)-1]] = true
		}
	})

	return errs
}

// collectExecuteErrIdents returns identifiers assigned from
// `<cliVar>.Execute(...)` calls for the given CLI variables.
func collectExecuteErrIdents(file *ast.File, cliVars map[string]bool) map[string]bool {
	errs := map[string]bool{}

	visitCallAssignments(file, func(call *ast.CallExpr) bool {
		for name := range cliVars {
			if isMethodCallOn(call, name, "Execute") {
				return true
			}
		}

		return false
	}, func(_ *ast.CallExpr, resultIdents []string) {
		for _, name := range resultIdents {
			errs[name] = true
		}
	})

	return errs
}

// isFmtPrintCall reports whether call is one of the fmt display functions
// (Print, Println, Printf, Fprint, Fprintln, Fprintf).
func isFmtPrintCall(file *sourceFile, call *ast.CallExpr) bool {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok || sel.Sel == nil {
		return false
	}

	switch sel.Sel.Name {
	case "Print", "Println", "Printf", "Fprint", "Fprintln", "Fprintf":
		return file.selectorFrom(sel, "fmt")
	default:
		return false
	}
}

// condIsErrNotNil reports whether cond has the shape `IDENT != nil` or
// `nil != IDENT`, returning the identifier name when it does.
func condIsErrNotNil(cond ast.Expr) (string, bool) {
	bin, ok := cond.(*ast.BinaryExpr)
	if !ok || bin.Op != token.NEQ {
		return "", false
	}

	left, lok := bin.X.(*ast.Ident)
	right, rok := bin.Y.(*ast.Ident)

	if lok && rok {
		if right.Name == "nil" && left.Name != "nil" {
			return left.Name, true
		}

		if left.Name == "nil" && right.Name != "nil" {
			return right.Name, true
		}
	}

	return "", false
}

// importPathOf resolves a selector's receiver identifier to its import path
// in this file, or "" when the receiver is not a package name (a variable,
// a nested selector, or an unresolvable alias). Dot imports resolve to ""
// here: a bare selector cannot be attributed to them, which is the same
// documented blindness class the cross-file tracing already carries.
func (f *sourceFile) importPathOf(sel *ast.SelectorExpr) string {
	if sel == nil || sel.X == nil {
		return ""
	}

	ident, ok := sel.X.(*ast.Ident)
	if !ok {
		return ""
	}

	return f.imports[ident.Name]
}

// jsonImportPaths are the stdlib json packages whose writer-bound calls are
// write signals. encoding/json/v2 is the GOEXPERIMENT=jsonv2 package cmdguard
// consumers (crm) use for one-line receipts.
var jsonImportPaths = map[string]bool{ //nolint:gochecknoglobals // static table of stdlib paths
	"encoding/json":    true,
	"encoding/json/v2": true,
}

// isStderrOrDiscardTarget reports whether expr is the os.Stderr selector or
// the io.Discard selector: targets whose writes are not command output (the
// construction-error channel and the drain sink).
func (f *sourceFile) isStderrOrDiscardTarget(expr ast.Expr) bool {
	sel, ok := expr.(*ast.SelectorExpr)
	if !ok || sel.Sel == nil {
		return false
	}

	switch sel.Sel.Name {
	case "Stderr":
		return f.importPathOf(sel) == "os"
	case "Discard":
		return f.importPathOf(sel) == "io"
	default:
		return false
	}
}

// writeSignalOf classifies call as a command-output write signal and names
// the signal family for the finding message, or "" when the call is none:
//
//   - fmt.Print/Printf/Println (stdout implicit) and fmt.Fprint* whose first
//     argument is a writer (os.Stderr and io.Discard targets are excluded);
//   - json.MarshalWrite / json.NewEncoder (encoding/json or encoding/json/v2);
//   - a yaml/xml/gob NewEncoder or text/tabwriter.NewWriter;
//   - a raw w.Write(...) relay (CG012's response-body shape) with the same
//     stderr/discard receiver exclusions;
//   - io.Copy(dst, ...) with a non-excluded destination.
//
// Detection is name-based on resolved imports (aliases honored): the same
// dataflow-lite precision as the rest of this linter.
func writeSignalOf(file *sourceFile, call *ast.CallExpr) string {
	if call == nil || call.Fun == nil {
		return ""
	}

	sel := selectorExprOf(call)
	if sel == nil || sel.Sel == nil {
		return ""
	}

	switch sel.Sel.Name {
	case "Print", "Printf", "Println", "Fprint", "Fprintf", "Fprintln":
		return fmtPrintSignal(file, sel, call)

	case "MarshalWrite", "NewEncoder":
		return encodeSignal(file, sel)

	case "NewWriter":
		if file.importPathOf(sel) == "text/tabwriter" {
			return "tabwriter.NewWriter"
		}

		return ""

	case "Copy":
		return ioCopySignal(file, sel, call)

	case "Write":
		return rawWriteSignal(file, sel)

	default:
		return ""
	}
}

// fmtPrintSignal resolves the fmt print family: Print* writes to stdout
// implicitly; Fprint* writes through its first argument, which must not be
// os.Stderr or io.Discard.
func fmtPrintSignal(file *sourceFile, sel *ast.SelectorExpr, call *ast.CallExpr) string {
	if file.importPathOf(sel) != "fmt" {
		return ""
	}

	if strings.HasPrefix(sel.Sel.Name, "F") && len(call.Args) > 0 && file.isStderrOrDiscardTarget(call.Args[0]) {
		return ""
	}

	return "fmt." + sel.Sel.Name
}

// encodeSignal resolves the MarshalWrite/NewEncoder family: the stdlib json
// packages (v1 and the jsonv2 experiment) plus the yaml/xml/gob encoders'
// NewEncoder forms.
func encodeSignal(file *sourceFile, sel *ast.SelectorExpr) string {
	path := file.importPathOf(sel)

	if jsonImportPaths[path] {
		return "json." + sel.Sel.Name
	}

	if sel.Sel.Name == "NewEncoder" && isEncoderImportPath(path) {
		return basePackageOf(path) + ".NewEncoder"
	}

	return ""
}

// ioCopySignal resolves io.Copy: a relay whose destination is a real output
// writer (os.Stderr and io.Discard destinations are not command output).
func ioCopySignal(file *sourceFile, sel *ast.SelectorExpr, call *ast.CallExpr) string {
	if file.importPathOf(sel) != "io" {
		return ""
	}

	if len(call.Args) > 0 && file.isStderrOrDiscardTarget(call.Args[0]) {
		return ""
	}

	return "io.Copy"
}

// rawWriteSignal resolves a raw w.Write(...) relay: any method call named
// Write on a non-package receiver, except the os.Stderr/io.Discard targets.
func rawWriteSignal(file *sourceFile, sel *ast.SelectorExpr) string {
	if file.importPathOf(sel) != "" || file.isStderrOrDiscardTarget(sel.X) {
		return ""
	}

	return "write"
}

// isEncoderImportPath reports whether an import path is a serialization
// encoder package whose NewEncoder writes to a writer: encoding/xml,
// encoding/gob, and the yaml packages (gopkg.in/yaml.vN, goccy/go-yaml).
func isEncoderImportPath(path string) bool {
	switch path {
	case "encoding/xml", "encoding/gob":
		return true
	}

	return basePackageOf(path) == "yaml"
}

// basePackageOf returns an import path's package name with a trailing
// major-version dot suffix stripped (gopkg.in/yaml.v2 -> yaml), falling back
// to the known-table/last-segment guess for everything else.
func basePackageOf(path string) string {
	last := path[strings.LastIndex(path, "/")+1:]

	if dot := strings.LastIndex(last, ".v"); dot > 0 && isMajorSegment(last[dot+1:]) {
		last = last[:dot]
	}

	return last
}

// batteryRenderNames are the render entry points that count as adopting the
// output battery: cmdguard's OutputResult/OutputTable and go-output's render
// functions. Name-based on purpose: a consumer wrapper that delegates to one
// of these renders through the battery too.
var batteryRenderNames = map[string]bool{ //nolint:gochecknoglobals // static name table
	"OutputResult":  true,
	"OutputTable":   true,
	"RenderUnknown": true,
	"RenderTable":   true,
	"WriteRendered": true,
}

// isBatteryRenderCall reports whether call renders through the output battery.
func isBatteryRenderCall(call *ast.CallExpr) bool {
	if call == nil {
		return false
	}

	sel := selectorExprOf(call)
	if sel == nil || sel.Sel == nil {
		return false
	}

	return batteryRenderNames[sel.Sel.Name]
}

// bodyHasBatteryRender reports whether body contains at least one output
// battery render call. A function that renders through the battery is exempt
// from CG012: its raw writes there are the battery's own plumbing or a
// deliberate mix, not a bypass.
func bodyHasBatteryRender(body ast.Node) bool {
	found := false

	ast.Inspect(body, func(n ast.Node) bool {
		if found {
			return false
		}

		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}

		found = isBatteryRenderCall(call)

		return !found
	})

	return found
}

// bareIdentCalls returns the names of same-package functions called in body:
// call expressions whose function expression is a bare identifier. Method
// calls (x.f()) and package calls (pkg.f()) are not same-package calls by
// name and stay untraced — the documented CG012 limitation class shared with
// methods and struct-field writers.
func bareIdentCalls(body ast.Node) []string {
	var names []string

	ast.Inspect(body, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}

		if ident, ok := call.Fun.(*ast.Ident); ok {
			names = append(names, ident.Name)
		}

		return true
	})

	return names
}
