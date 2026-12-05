package doc

import (
	"go/ast"
	"slices"
	"testing"
)

func TestGoLeanFilterValuesReview(t *testing.T) {
	makeValue := func(names ...string) *Value {
		ids := make([]*ast.Ident, len(names))
		for i, name := range names {
			ids[i] = ast.NewIdent(name)
		}
		return &Value{Decl: &ast.GenDecl{Specs: []ast.Spec{&ast.ValueSpec{Names: ids}}}}
	}
	t.Run("alias order and callback short circuit", func(t *testing.T) {
		skip, first, second, spare := makeValue("skip"), makeValue("accept", "unvisited"), makeValue("accept"), makeValue("spare")
		cells := []*Value{skip, first, second, spare}
		var names []string
		got := filterValues(cells[:3], func(name string) bool {
			names = append(names, name)
			return name == "accept"
		})
		if len(got) != 2 || cap(got) != cap(cells) || &got[0] != &cells[0] ||
			!slices.Equal(got, []*Value{first, second}) ||
			!slices.Equal(cells, []*Value{first, second, second, spare}) ||
			!slices.Equal(names, []string{"skip", "accept", "accept"}) {
			t.Fatalf("unexpected result, backing, or visits: %v, %v, %v", got, cells, names)
		}
	})
	t.Run("panic retains writes", func(t *testing.T) {
		skip, keep := makeValue("skip"), makeValue("keep")
		cells := []*Value{skip, keep, nil}
		defer func() {
			if recover() == nil || cells[0] != keep {
				t.Fatalf("expected a reached nil entry after prior compaction: %v", cells)
			}
		}()
		filterValues(cells, func(name string) bool { return name == "keep" })
	})
	t.Run("empty nilness", func(t *testing.T) {
		if filterValues(nil, nil) != nil || filterValues([]*Value{}, nil) == nil {
			t.Fatal("filterValues changed empty slice nilness")
		}
	})
}
