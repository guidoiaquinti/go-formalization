package doc

import (
	"go/ast"
	"go/token"
	"testing"
)

func TestGoLeanFilterSpecReview(t *testing.T) {
	checkValue := func(call func(*reader, ast.Spec) bool) bool {
		exported := ast.NewIdent("Exported")
		names := []*ast.Ident{ast.NewIdent("hidden"), exported}
		typ := &ast.StructType{Fields: &ast.FieldList{List: []*ast.Field{
			{Names: []*ast.Ident{ast.NewIdent("private")}, Type: ast.NewIdent("int")},
		}}}
		spec := &ast.ValueSpec{Names: names, Type: typ, Values: []ast.Expr{
			&ast.KeyValueExpr{Key: ast.NewIdent("private"), Value: ast.NewIdent("v")},
		}}
		return call(new(reader), spec) && len(spec.Values) == 0 &&
			len(spec.Names) == 1 && spec.Names[0] == exported && names[0] == exported &&
			typ.Incomplete && len(typ.Fields.List) == 0
	}

	if !checkValue((*reader).filterSpec) {
		t.Fatal("filterSpec must select compaction after filtering the RHS and then filter the type")
	}
	if checkValue(func(r *reader, spec ast.Spec) bool {
		value := spec.(*ast.ValueSpec)
		keep := updateIdentList(value.Names)
		value.Values = filterExprList(value.Values, token.IsExported, true)
		if keep {
			r.filterType(nil, value.Type)
		}
		return keep
	}) {
		t.Fatal("control did not reject selecting name mode before RHS filtering")
	}

	r := &reader{types: make(map[string]*namedType)}
	constraint := &ast.StructType{Fields: &ast.FieldList{List: []*ast.Field{
		{Names: []*ast.Ident{ast.NewIdent("private")}, Type: ast.NewIdent("int")},
	}}}
	body := &ast.StructType{Fields: &ast.FieldList{List: []*ast.Field{nil}}}
	spec := &ast.TypeSpec{Name: ast.NewIdent("Exported"), Type: body,
		TypeParams: &ast.FieldList{List: []*ast.Field{
			{Names: []*ast.Ident{ast.NewIdent("T")}, Type: constraint},
		}}}
	panicked := func() (panicked bool) {
		defer func() { panicked = recover() != nil }()
		r.filterSpec(spec)
		return false
	}()
	if !panicked || r.types["Exported"] == nil {
		t.Fatal("filterSpec must create the owner before the body panics")
	}
	spec.Type = ast.NewIdent("int")
	if !r.filterSpec(spec) {
		t.Fatal("filterSpec dropped the exported type")
	}
	if constraint.Incomplete || len(constraint.Fields.List) != 1 {
		t.Fatal("filterSpec changed the type parameter constraint")
	}
}
