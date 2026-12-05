package doc

import (
	"go/ast"
	"slices"
	"testing"
)

func TestGoLeanFilterCompositeLitReview(t *testing.T) {
	drop := &ast.KeyValueExpr{Key: ast.NewIdent("drop")}
	keep := ast.NewIdent("keep")
	nested := &ast.CompositeLit{Elts: []ast.Expr{drop}}
	outer := &ast.CompositeLit{Elts: []ast.Expr{nested}}
	filterCompositeLit(outer, func(string) bool { return false }, false)
	if outer.Incomplete || !slices.Equal(outer.Elts, []ast.Expr{nested}) ||
		!nested.Incomplete || len(nested.Elts) != 0 {
		t.Fatalf("unexpected nested filtering: outer=%+v nested=%+v", outer, nested)
	}
	backing := []ast.Expr{drop, keep}
	lit := &ast.CompositeLit{Elts: backing}
	filterCompositeLit(lit, func(string) bool { return false }, true)
	if !lit.Incomplete || !slices.Equal(lit.Elts, []ast.Expr{keep}) ||
		&lit.Elts[0] != &backing[0] || cap(lit.Elts) != cap(backing) {
		t.Fatalf("outer reduction did not preserve the resulting slice: %+v", lit)
	}
	lit = &ast.CompositeLit{Incomplete: true, Elts: []ast.Expr{keep}}
	filterCompositeLit(lit, nil, false)
	if !lit.Incomplete {
		t.Fatal("filtering without removing a field cleared an existing incomplete flag")
	}
}
