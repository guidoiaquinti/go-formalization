package types

import (
	"go/ast"
	"go/parser"
	"go/token"
	"internal/types/errors"
	"testing"
)

func TestGoLeanDddErrPosReview(t *testing.T) {
	checkSpan := func(call *ast.CallExpr, want token.Pos) {
		t.Helper()
		got := dddErrPos(call)
		if _, ok := got.(atPos); !ok || got.Pos() != want || spanOf(got) != (posSpan{want, want, want}) {
			t.Errorf("call at %d: positioner %T at %d, span %+v, want point %d",
				call.Pos(), got, got.Pos(), spanOf(got), want)
		}
	}
	for _, witness := range []struct {
		source string
		want   token.Pos
	}{
		{"f(s /* gap */...)", 14},
		{"f(s)", token.NoPos},
	} {
		expr, err := parser.ParseExprFrom(token.NewFileSet(), "expression.go", witness.source, 0)
		if err != nil {
			t.Fatal(err)
		}
		checkSpan(expr.(*ast.CallExpr), witness.want)
	}
	fs := token.NewFileSet()
	const source = "package probe\nvar s []int\nvar _ = len(s /* gap */...)\n"
	file, err := parser.ParseFile(fs, "builtin.go", source, 0)
	if err != nil {
		t.Fatal(err)
	}
	call := file.Decls[1].(*ast.GenDecl).Specs[0].(*ast.ValueSpec).Values[0].(*ast.CallExpr)
	const want token.Pos = 50
	checkSpan(call, want)
	var diagnostics []Error
	conf := Config{Error: func(err error) { diagnostics = append(diagnostics, err.(Error)) }}
	_, _ = conf.Check("probe/review", fs, []*ast.File{file}, nil)
	if len(diagnostics) != 1 {
		t.Fatalf("diagnostics = %v, want one invalid builtin ellipsis", diagnostics)
	}
	diag := diagnostics[0]
	if diag.go116code != errors.InvalidDotDotDot || diag.go116start != want || diag.Pos != want || diag.go116end != want {
		t.Errorf("unexpected diagnostic code or span: %+v", diag)
	}
}
