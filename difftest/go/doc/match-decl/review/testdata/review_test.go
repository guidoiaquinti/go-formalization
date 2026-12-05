package doc

import (
	"go/ast"
	"slices"
	"testing"
)

func TestGoLeanMatchDeclReview(t *testing.T) {
	fields := func(name string) *ast.FieldList {
		return &ast.FieldList{List: []*ast.Field{{Type: ast.NewIdent("Embedded")}, {Names: []*ast.Ident{ast.NewIdent(name)}}}}
	}
	var nilValue *ast.ValueSpec
	decl := &ast.GenDecl{Specs: []ast.Spec{
		&ast.ImportSpec{Name: ast.NewIdent("ImportAlias")},
		&ast.ValueSpec{Names: []*ast.Ident{ast.NewIdent("Value\xff")}},
		&ast.TypeSpec{Name: ast.NewIdent("Record"), TypeParams: fields("IgnoredParam"), Type: &ast.StructType{Fields: fields("Field")}},
		&ast.TypeSpec{Name: ast.NewIdent("Contract"), Type: &ast.InterfaceType{Methods: fields("Method")}},
		nilValue,
	}}
	t.Run("spec and field order", func(t *testing.T) {
		var names []string
		ok := matchDecl(decl, func(name string) bool {
			names = append(names, name)
			return name == "Method"
		})
		if !ok || !slices.Equal(names, []string{"Value\xff", "Record", "Field", "Contract", "Method"}) {
			t.Fatalf("matchDecl = %t with calls %q", ok, names)
		}
	})
	t.Run("type name short circuit", func(t *testing.T) {
		var nilStruct *ast.StructType
		d := &ast.GenDecl{Specs: []ast.Spec{&ast.TypeSpec{Name: ast.NewIdent("T"), Type: nilStruct}}}
		if !matchDecl(d, func(name string) bool { return name == "T" }) {
			t.Fatal("type name did not match before reaching its nil underlying struct")
		}
	})
	t.Run("reached nil value spec", func(t *testing.T) {
		defer func() {
			if recover() == nil {
				t.Fatal("typed nil value spec did not panic")
			}
		}()
		matchDecl(decl, func(string) bool { return false })
	})
}
