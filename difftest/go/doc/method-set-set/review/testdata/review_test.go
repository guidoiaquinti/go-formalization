package doc

import (
	"go/ast"
	"testing"
)

func TestGoLeanMethodSetSetReview(t *testing.T) {
	comment := &ast.CommentGroup{List: []*ast.Comment{{Text: "// incoming"}}}
	first := &Func{Name: "F", Doc: "already documented"}
	methods := methodSet{"F": first}
	f := &ast.FuncDecl{Name: ast.NewIdent("F"), Doc: comment, Recv: &ast.FieldList{
		List: []*ast.Field{{Type: &ast.StarExpr{X: ast.NewIdent("T")}}},
	}}
	methods.set(f, false)
	if methods["F"] != first || f.Doc != comment {
		t.Fatal("documented entry should prevent replacement and consumption")
	}
	first.Doc = ""
	methods.set(f, true)
	got := methods["F"]
	if got == nil || got == first || got.Decl != f || got.Doc != "incoming\n" ||
		got.Name != "F" || got.Recv != "*T" || got.Orig != "*T" || f.Doc != comment {
		t.Fatalf("undocumented entry replacement or preservation failed: %+v", got)
	}
	f.Name = ast.NewIdent("G")
	methods.set(f, false)
	if f.Doc != nil || methods["G"] == nil || methods["G"].Doc != "incoming\n" {
		t.Fatal("new method should retain the original documentation and consume its AST comment")
	}
}
