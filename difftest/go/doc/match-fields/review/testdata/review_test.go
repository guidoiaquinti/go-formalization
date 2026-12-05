package doc

import (
	"go/ast"
	"slices"
	"testing"
)

func TestGoLeanMatchFieldsReview(t *testing.T) {
	if matchFields(nil, nil) || matchFields(&ast.FieldList{List: []*ast.Field{{}}}, nil) {
		t.Fatal("empty or anonymous-only field list matched")
	}
	t.Run("ordered short circuit", func(t *testing.T) {
		fields := &ast.FieldList{List: []*ast.Field{
			{Type: ast.NewIdent("Ignored")},
			{Names: []*ast.Ident{ast.NewIdent("A\x00\xff"), ast.NewIdent("B")}},
			{Names: []*ast.Ident{ast.NewIdent("C"), nil}},
			nil,
		}}
		var calls []string
		ok := matchFields(fields, func(name string) bool {
			calls = append(calls, name)
			return name == "C"
		})
		if !ok || !slices.Equal(calls, []string{"A\x00\xff", "B", "C"}) {
			t.Fatalf("matchFields = %t with calls %q", ok, calls)
		}
	})
	t.Run("reached nil field", func(t *testing.T) {
		var calls []string
		defer func() {
			if recover() == nil || !slices.Equal(calls, []string{"A"}) {
				t.Fatalf("expected a nil field panic after A, got calls %q", calls)
			}
		}()
		matchFields(&ast.FieldList{List: []*ast.Field{{Names: []*ast.Ident{ast.NewIdent("A")}}, nil}},
			func(name string) bool {
				calls = append(calls, name)
				return false
			})
	})
}
