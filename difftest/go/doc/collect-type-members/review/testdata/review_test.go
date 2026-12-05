package doc

import (
	"go/ast"
	"maps"
	"testing"
)

func TestGoLeanTypeMembersReview(t *testing.T) {
	typ := &Type{Name: "T\xff", Decl: &ast.GenDecl{Specs: []ast.Spec{
		&ast.TypeSpec{Type: &ast.StructType{Fields: &ast.FieldList{List: []*ast.Field{
			{Names: []*ast.Ident{ast.NewIdent("Field")}},
			{Type: ast.NewIdent("Embedded")},
		}}}},
		&ast.TypeSpec{Type: &ast.InterfaceType{Methods: &ast.FieldList{List: []*ast.Field{
			{Names: []*ast.Ident{ast.NewIdent("Method")}},
			{Type: ast.NewIdent("Embedded")},
		}}}},
	}}}
	type collect func(*Package, *Type)
	check := func(call collect, name string) bool {
		bindings := map[string]bool{"unchanged": false}
		call(&Package{syms: bindings}, typ)
		return maps.Equal(bindings, map[string]bool{"unchanged": false, "T\xff." + name: true})
	}
	if !check((*Package).collectInterfaceMethods, "Method") ||
		check((*Package).collectStructFields, "Method") {
		t.Fatal("interface collector did not distinguish named methods from struct fields")
	}
	if !check((*Package).collectStructFields, "Field") ||
		check((*Package).collectInterfaceMethods, "Field") {
		t.Fatal("struct collector did not distinguish named fields from interface methods")
	}
}
