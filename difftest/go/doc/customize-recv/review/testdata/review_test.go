package doc

import (
	"go/ast"
	"testing"
)

func TestGoLeanCustomizeRecvReview(t *testing.T) {
	oldType := &ast.StarExpr{Star: 12, X: &ast.Ident{Name: "Old", NamePos: 13}}
	field := &ast.Field{Type: oldType, Names: []*ast.Ident{ast.NewIdent("r")}}
	fn := &Func{Name: "M", Doc: "doc", Orig: "*Old", Recv: "*Old", Decl: &ast.FuncDecl{
		Recv: &ast.FieldList{Opening: 10, List: []*ast.Field{field}},
	}}
	for _, embeddedPtr := range []bool{false, true} {
		got := customizeRecv(fn, "New", embeddedPtr, 7)
		if got == fn || got.Decl == fn.Decl || got.Decl.Recv == fn.Decl.Recv ||
			got.Decl.Recv.List[0] == field || got.Decl.Recv.List[0].Names[0] != field.Names[0] ||
			got.Doc != "doc" || got.Orig != "*Old" || got.Level != 7 || field.Type != oldType {
			t.Fatalf("receiver copy or metadata mismatch: %+v", got)
		}
		typ := got.Decl.Recv.List[0].Type
		if embeddedPtr {
			if id, ok := typ.(*ast.Ident); !ok || id.NamePos != 12 || got.Recv != "New" {
				t.Fatalf("pointer-embedded receiver = %+v, %q", typ, got.Recv)
			}
		} else if star, ok := typ.(*ast.StarExpr); !ok || star.Star != 12 ||
			star.X.Pos() != 13 || got.Recv != "*New" {
			t.Fatalf("ordinary embedding receiver = %+v, %q", typ, got.Recv)
		}
	}
	invalid := &Func{Decl: &ast.FuncDecl{Recv: &ast.FieldList{}}}
	if customizeRecv(invalid, "Ignored", false, 1) != invalid || customizeRecv(nil, "Ignored", false, 1) != nil {
		t.Fatal("invalid receiver shapes did not preserve the original result")
	}
}
