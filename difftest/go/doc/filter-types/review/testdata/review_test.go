package doc

import (
	"go/ast"
	"slices"
	"testing"
)

func TestGoLeanFilterTypesReview(t *testing.T) {
	decl := func(name string) *ast.GenDecl {
		return &ast.GenDecl{Specs: []ast.Spec{&ast.ValueSpec{Names: []*ast.Ident{ast.NewIdent(name)}}}}
	}
	t.Run("direct match skips children", func(t *testing.T) {
		drop := &Type{Decl: decl("drop")}
		keep := &Type{Decl: decl("keep"), Consts: []*Value{nil}}
		spare := &Type{}
		backing := []*Type{drop, keep, spare}
		var names []string
		got := filterTypes(backing[:2], func(name string) bool {
			names = append(names, name)
			return name == "keep"
		})
		if len(got) != 1 || got[0] != keep || &got[0] != &backing[0] || cap(got) != 3 ||
			!slices.Equal(names, []string{"drop", "keep"}) || len(keep.Consts) != 1 || backing[2] != spare {
			t.Fatalf("unexpected result, backing, or calls: %v, %v, %q", got, backing, names)
		}
	})
	t.Run("panic keeps completed member writes", func(t *testing.T) {
		reject, accept := &Value{Decl: decl("reject")}, &Value{Decl: decl("keep")}
		x := &Type{Decl: decl("type"), Consts: []*Value{reject, accept}, Vars: []*Value{nil}, Funcs: []*Func{{Name: "unvisited"}}}
		var names []string
		defer func() {
			if recover() == nil || !slices.Equal(x.Consts, []*Value{accept}) || len(x.Vars) != 1 ||
				!slices.Equal(names, []string{"type", "reject", "keep"}) {
				t.Fatalf("expected a reached nil variable after committing constants, got %v and %q", x.Consts, names)
			}
		}()
		filterTypes([]*Type{x}, func(name string) bool {
			names = append(names, name)
			return name == "keep"
		})
	})
}
