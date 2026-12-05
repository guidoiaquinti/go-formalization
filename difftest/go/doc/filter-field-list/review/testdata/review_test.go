package doc

import (
	"go/ast"
	"slices"
	"testing"
)

func TestGoLeanFilterFieldListReview(t *testing.T) {
	check := func(call func(*reader, *ast.FieldList)) bool {
		dropped := &ast.Field{Names: []*ast.Ident{ast.NewIdent("hidden")}}
		exported := ast.NewIdent("Visible")
		retained := &ast.Field{Names: []*ast.Ident{ast.NewIdent("hidden"), exported}, Type: ast.NewIdent("int")}
		backing := []*ast.Field{dropped, retained, nil}
		fields := &ast.FieldList{List: backing}
		panicked := func() (panicked bool) {
			defer func() { panicked = recover() != nil }()
			call(new(reader), fields)
			return false
		}()
		return panicked && len(fields.List) == 3 && &fields.List[0] == &backing[0] &&
			backing[0] == retained && backing[1] == retained && backing[2] == nil &&
			len(retained.Names) == 1 && retained.Names[0] == exported
	}
	if !check(func(r *reader, fields *ast.FieldList) { r.filterFieldList(nil, fields, nil) }) {
		t.Fatal("filterFieldList failed to retain prefix compaction without committing the slice header")
	}
	if check(func(r *reader, fields *ast.FieldList) {
		staged := *fields
		staged.List = slices.Clone(fields.List)
		r.filterFieldList(nil, &staged, nil)
		fields.List = staged.List
	}) {
		t.Fatal("control accepted staging compaction in a copied slice")
	}
}
