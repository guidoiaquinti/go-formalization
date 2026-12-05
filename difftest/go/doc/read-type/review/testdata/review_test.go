package doc

import (
	"go/ast"
	"testing"
)

func TestGoLeanReadTypeReview(t *testing.T) {
	doc := func(text string) *ast.CommentGroup {
		return &ast.CommentGroup{List: []*ast.Comment{{Text: "// " + text}}}
	}
	for _, mode := range []Mode{0, PreserveAST} {
		r := &reader{mode: mode, types: map[string]*namedType{}}
		specDoc, groupDoc := doc("specific"), doc("group")
		decl := &ast.GenDecl{Doc: groupDoc}
		spec := &ast.TypeSpec{
			Name: ast.NewIdent("T"),
			Doc:  specDoc,
			Type: &ast.StructType{Fields: &ast.FieldList{List: []*ast.Field{
				{Names: []*ast.Ident{ast.NewIdent("F")}, Type: ast.NewIdent("Ignored")},
				{Type: &ast.StarExpr{X: ast.NewIdent("Child")}},
			}}},
		}
		r.readType(decl, spec)
		parent, child := r.types["T"], r.types["Child"]
		if parent == nil || parent.decl != decl || parent.doc != "specific\n" || !parent.isStruct ||
			child == nil || !child.isEmbedded || !parent.embedded[child] || r.types["Ignored"] != nil {
			t.Fatalf("mode %d: unexpected type data: parent=%+v child=%+v", mode, parent, child)
		}
		if mode == PreserveAST && (decl.Doc != groupDoc || spec.Doc != specDoc) ||
			mode == 0 && (decl.Doc != nil || spec.Doc != nil) {
			t.Fatalf("mode %d: wrong documentation consumption", mode)
		}
	}

	r := &reader{types: map[string]*namedType{}}
	decl := &ast.GenDecl{Doc: doc("retained")}
	r.readType(decl, &ast.TypeSpec{Name: ast.NewIdent("_")})
	if len(r.types) != 0 || decl.Doc == nil {
		t.Fatal("blank type name consumed documentation")
	}
	r.readType(decl, &ast.TypeSpec{Name: ast.NewIdent("Fallback"), Type: ast.NewIdent("int")})
	if got := r.types["Fallback"]; got == nil || got.doc != "retained\n" {
		t.Fatalf("declaration doc fallback failed: %+v", got)
	}
}
