package doc

import (
	"go/ast"
	"testing"
)

func TestGoLeanFilterParamListReview(t *testing.T) {
	makeParameter := func() (*ast.Field, *ast.StructType) {
		typ := &ast.StructType{Fields: &ast.FieldList{List: []*ast.Field{
			{Names: []*ast.Ident{ast.NewIdent("hidden")}, Type: ast.NewIdent("int")},
		}}}
		return &ast.Field{Names: []*ast.Ident{ast.NewIdent("parameter")}, Type: typ}, typ
	}
	check := func(call func(*reader, *ast.FieldList)) bool {
		first, firstType := makeParameter()
		last, lastType := makeParameter()
		fields := &ast.FieldList{List: []*ast.Field{first, nil, last}}
		panicked := func() (panicked bool) {
			defer func() { panicked = recover() != nil }()
			call(new(reader), fields)
			return false
		}()
		return panicked && firstType.Incomplete && len(firstType.Fields.List) == 0 &&
			!lastType.Incomplete && len(lastType.Fields.List) == 1 &&
			len(fields.List) == 3 && fields.List[0] == first && fields.List[1] == nil &&
			fields.List[2] == last && first.Names[0].Name == "parameter"
	}
	if !check((*reader).filterParamList) {
		t.Fatal("filterParamList lost prefix mutations, panic order, or outer fields")
	}
	if check(func(r *reader, fields *ast.FieldList) {
		for _, field := range fields.List {
			if field != nil {
				r.filterType(nil, field.Type)
			}
		}
	}) {
		t.Fatal("control accepted skipping the nil field")
	}
}
