package doc

import (
	"go/ast"
	"testing"
)

func TestGoLeanFilterTypeReview(t *testing.T) {
	check := func(call func(*reader, *ast.MapType)) bool {
		key := &ast.StructType{Fields: &ast.FieldList{List: []*ast.Field{
			{Names: []*ast.Ident{ast.NewIdent("private")}, Type: ast.NewIdent("int")},
		}}}
		var invalid *ast.StructType
		typ := &ast.MapType{Key: key, Value: invalid}
		panicked := func() (panicked bool) {
			defer func() { panicked = recover() != nil }()
			call(new(reader), typ)
			return false
		}()
		return panicked && key.Incomplete && len(key.Fields.List) == 0
	}
	if !check(func(r *reader, typ *ast.MapType) { r.filterType(nil, typ) }) {
		t.Fatal("filterType did not retain the key mutation before the value panic")
	}
	if check(func(r *reader, typ *ast.MapType) {
		r.filterType(nil, typ.Value)
		r.filterType(nil, typ.Key)
	}) {
		t.Fatal("control accepted filtering the map value before its key")
	}
}
