package doc

import (
	"go/ast"
	"slices"
	"testing"
)

func TestGoLeanFilterExprListReview(t *testing.T) {
	entry := func(name string, value ast.Expr) *ast.KeyValueExpr {
		return &ast.KeyValueExpr{Key: ast.NewIdent(name), Value: value}
	}
	droppedChild := &ast.CompositeLit{Elts: []ast.Expr{entry("unvisited", nil)}}
	keptChild := &ast.CompositeLit{Elts: []ast.Expr{entry("drop", nil), ast.NewIdent("plain")}}
	drop := entry("drop", droppedChild)
	keep := entry("keep", keptChild)
	backing := []ast.Expr{drop, keep, nil}
	var calls []string
	got := filterExprList(backing, func(name string) bool {
		calls = append(calls, name)
		return name == "keep"
	}, false)
	if !slices.Equal(calls, []string{"drop", "keep", "drop"}) ||
		!slices.Equal(got, []ast.Expr{keep, nil}) || &got[0] != &backing[0] || cap(got) != cap(backing) {
		t.Fatalf("unexpected traversal or alias result: %q, %v", calls, got)
	}
	if len(droppedChild.Elts) != 1 || droppedChild.Incomplete || !keptChild.Incomplete ||
		len(keptChild.Elts) != 1 || keptChild.Elts[0].(*ast.Ident).Name != "plain" {
		t.Fatal("filtering changed the dropped subtree or failed to compact the accepted subtree")
	}
}
