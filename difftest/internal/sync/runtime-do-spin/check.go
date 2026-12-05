package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"log"
	"path/filepath"
	"runtime"
	"slices"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

// Inspect the pinned source to check a delegated argument that the void
// runtime entry point does not expose to its caller.
func spinArgument() error {
	dir := filepath.Join(runtime.GOROOT(), "src", "runtime")
	proc, err := parser.ParseFile(token.NewFileSet(), filepath.Join(dir, "proc.go"), nil, parser.SkipObjectResolution)
	if err != nil {
		return err
	}
	wrapper := false
	for _, decl := range proc.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Name.Name != "internal_sync_runtime_doSpin" {
			continue
		}
		if len(fn.Body.List) == 1 {
			if expr, ok := fn.Body.List[0].(*ast.ExprStmt); ok {
				if call, ok := expr.X.(*ast.CallExpr); ok && len(call.Args) == 1 {
					callee, isIdent := call.Fun.(*ast.Ident)
					arg, argIdent := call.Args[0].(*ast.Ident)
					wrapper = isIdent && argIdent && callee.Name == "procyield" && arg.Name == "active_spin_cnt"
				}
			}
		}
	}
	if !wrapper {
		return fmt.Errorf("pinned runtime spin adapter did not call procyield(active_spin_cnt)")
	}
	paths, err := filepath.Glob(filepath.Join(dir, "lock_*.go"))
	if err != nil {
		return err
	}
	found := false
	for _, path := range paths {
		file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.SkipObjectResolution)
		if err != nil {
			return err
		}
		for _, decl := range file.Decls {
			consts, ok := decl.(*ast.GenDecl)
			if !ok || consts.Tok != token.CONST {
				continue
			}
			for _, spec := range consts.Specs {
				value := spec.(*ast.ValueSpec)
				i := slices.IndexFunc(value.Names, func(name *ast.Ident) bool {
					return name.Name == "active_spin_cnt"
				})
				if i < 0 {
					continue
				}
				if i >= len(value.Values) {
					return fmt.Errorf("%s: missing explicit spin count", path)
				}
				literal, ok := value.Values[i].(*ast.BasicLit)
				if !ok || literal.Kind != token.INT || literal.Value != "30" {
					return fmt.Errorf("%s: spin count is no longer 30", path)
				}
				found = true
			}
		}
	}
	if !found {
		return fmt.Errorf("missing active_spin_cnt in pinned runtime lock sources")
	}
	return nil
}

func main() {
	const dir = "difftest/internal/sync/runtime-do-spin/testdata/"
	if err := spinArgument(); err != nil {
		log.Fatal(err)
	}
	if err := check.TestInPackage("internal/sync", "TestGoLeanInternalRuntimeDoSpin", dir+"export_test.go", dir+"probe_test.go"); err != nil {
		log.Fatal(err)
	}
	if got := check.LeanRows("godiff-internal-sync-runtime-do-spin", 1, nil)[0]; got != "30" {
		log.Fatalf("Lean reported %q spin cycles, want 30", got)
	}
	fmt.Println("64 Go spin calls returned; pinned source and Lean agree on 30 spin cycles")
}
