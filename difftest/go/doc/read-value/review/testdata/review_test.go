package doc

import (
	"go/ast"
	"go/token"
	"slices"
	"testing"
)

func TestGoLeanReadValueReview(t *testing.T) {
	value := func(name string, typ ast.Expr) *ast.ValueSpec {
		return &ast.ValueSpec{Names: []*ast.Ident{ast.NewIdent(name)}, Type: typ}
	}
	r := &reader{types: map[string]*namedType{}, order: 4}
	comment := &ast.CommentGroup{List: []*ast.Comment{{Text: "// retained"}}}
	decl := &ast.GenDecl{Tok: token.CONST, Doc: comment, Specs: []ast.Spec{
		value("A", ast.NewIdent("T")), value("B", nil), value("C", ast.NewIdent("T")), value("D", &ast.SelectorExpr{
			X: ast.NewIdent("pkg"), Sel: ast.NewIdent("U"),
		}),
	}}
	r.readValue(decl)
	named := r.types["T"]
	if named == nil || len(named.values) != 1 || len(r.values) != 0 || r.order != 5 || decl.Doc != nil {
		t.Fatalf("unexpected association or state: types=%v global=%v order=%d doc=%v", r.types, r.values, r.order, decl.Doc)
	}
	got := named.values[0]
	if got.order != 4 || got.Decl != decl || got.Doc != "retained\n" ||
		!slices.Equal(got.Names, []string{"A", "B", "C", "D"}) {
		t.Fatalf("unexpected associated value: %+v", got)
	}
	r.mode = PreserveAST
	mixed := &ast.GenDecl{Tok: token.VAR, Doc: comment, Specs: []ast.Spec{
		value("E", ast.NewIdent("T")), value("F", ast.NewIdent("Other")),
	}}
	r.readValue(mixed)
	if len(r.values) != 1 || r.values[0].order != 5 || r.values[0].Decl != mixed ||
		mixed.Doc != comment || r.order != 6 || r.types["Other"] != nil {
		t.Fatalf("unexpected mixed-type declaration: values=%v types=%v order=%d", r.values, r.types, r.order)
	}
}
