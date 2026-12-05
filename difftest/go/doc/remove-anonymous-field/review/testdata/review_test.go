package doc

import (
	"go/ast"
	"slices"
	"testing"
)

func TestGoLeanRemoveAnonymousFieldReview(t *testing.T) {
	imported := &ast.Field{Type: &ast.SelectorExpr{X: ast.NewIdent("pkg"), Sel: ast.NewIdent("I")}}
	named := &ast.Field{Names: []*ast.Ident{ast.NewIdent("M")}, Type: ast.NewIdent("I")}
	anon := &ast.Field{Type: ast.NewIdent("I")}
	keep := &ast.Field{Type: ast.NewIdent("Other")}
	backing := []*ast.Field{imported, named, anon, keep}
	typ := &ast.InterfaceType{Methods: &ast.FieldList{List: backing}}
	removeAnonymousField("I", typ)
	got := typ.Methods.List
	if !typ.Incomplete || !slices.Equal(got, []*ast.Field{named, keep}) || &got[0] != &backing[0] ||
		cap(got) != cap(backing) || !slices.Equal(backing, []*ast.Field{named, keep, anon, keep}) {
		t.Fatalf("unexpected compaction: result=%v backing=%v incomplete=%t", got, backing, typ.Incomplete)
	}

	cells := []*ast.Field{anon, keep, nil}
	typ = &ast.InterfaceType{Methods: &ast.FieldList{List: cells}}
	defer func() {
		if recover() == nil || len(typ.Methods.List) != 3 || cells[0] != keep || typ.Incomplete {
			t.Fatalf("unexpected state after reached nil: %+v, backing %v", typ, cells)
		}
	}()
	removeAnonymousField("I", typ)
}
