package doc

import (
	"go/ast"
	"go/token"
	"testing"
)

func TestGoLeanASTShapesReview(t *testing.T) {
	t.Run("fields preserve the backing slice", func(t *testing.T) {
		list := []*ast.Field{{Type: ast.NewIdent("T")}, nil}
		input := &ast.FieldList{List: list}
		for _, test := range []struct {
			expr       ast.Expr
			wantStruct bool
		}{
			{&ast.StructType{Fields: input}, true},
			{&ast.InterfaceType{Methods: input}, false},
		} {
			got, isStruct := fields(test.expr)
			if isStruct != test.wantStruct || len(got) != 2 || &got[0] != &list[0] || got[1] != nil {
				t.Fatalf("fields(%T) = %v, %t", test.expr, got, isStruct)
			}
		}
		empty := make([]*ast.Field, 0)
		if got, isStruct := fields(&ast.StructType{Fields: &ast.FieldList{List: empty}}); got == nil || !isStruct {
			t.Fatalf("fields(empty struct) = %v, %t", got, isStruct)
		}
		if got, isStruct := fields(&ast.StructType{}); got != nil || !isStruct {
			t.Fatalf("fields(struct with nil field list) = %v, %t", got, isStruct)
		}
	})
	t.Run("constant type copying resets metadata", func(t *testing.T) {
		x := &ast.Ident{Name: "pkg", NamePos: 3, Obj: &ast.Object{}}
		sel := &ast.Ident{Name: "T", NamePos: 7, Obj: &ast.Object{}}
		node := &ast.SelectorExpr{X: x, Sel: sel}
		const pos token.Pos = 11
		got, ok := copyConstType(node, pos).(*ast.SelectorExpr)
		if !ok || got == node || got.Sel == sel || got.Sel.Name != "T" ||
			got.Sel.NamePos != token.NoPos || got.Sel.Obj != nil {
			t.Fatalf("copyConstType(selector) = %#v", got)
		}
		checkIdent := func(input, original ast.Expr) {
			t.Helper()
			ident, ok := input.(*ast.Ident)
			if !ok || ident == original || ident.Name != "pkg" || ident.NamePos != pos || ident.Obj != nil {
				t.Fatalf("copied identifier = %#v", input)
			}
		}
		checkIdent(got.X, x)
		checkIdent(copyConstType(x, pos), x)
		if got := copyConstType(&ast.SelectorExpr{X: &ast.ParenExpr{X: x}, Sel: sel}, pos); got != nil {
			t.Fatalf("copyConstType(non-identifier qualifier) = %#v", got)
		}
	})
}
