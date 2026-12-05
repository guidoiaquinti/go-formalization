package doc

import (
	"go/ast"
	"slices"
	"testing"
)

func TestGoLeanPackageFilterReview(t *testing.T) {
	decl := func(name string) *ast.GenDecl {
		return &ast.GenDecl{Specs: []ast.Spec{&ast.ValueSpec{Names: []*ast.Ident{ast.NewIdent(name)}}}}
	}
	t.Run("success", func(t *testing.T) {
		p := &Package{
			Doc: "top comment", Name: "pkg", ImportPath: "example.org/pkg",
			Consts: []*Value{{Decl: decl("C")}},
			Vars:   []*Value{{Decl: decl("V")}},
			Types:  []*Type{{Decl: decl("T")}},
			Funcs:  []*Func{{Name: "F"}},
		}
		var names []string
		p.Filter(func(name string) bool {
			names = append(names, name)
			return name != "V"
		})
		if !slices.Equal(names, []string{"C", "V", "T", "F"}) || p.Doc != "" ||
			len(p.Consts) != 1 || len(p.Vars) != 0 || p.Vars == nil || len(p.Types) != 1 || len(p.Funcs) != 1 ||
			p.Name != "pkg" || p.ImportPath != "example.org/pkg" {
			t.Fatalf("unexpected package result %+v with calls %q", p, names)
		}
	})
	t.Run("panic retains earlier slice assignments", func(t *testing.T) {
		keep := &Value{Decl: decl("C")}
		p := &Package{
			Doc:    "retained comment",
			Consts: []*Value{{Decl: decl("drop")}, keep},
			Vars:   []*Value{nil},
			Funcs:  []*Func{{Name: "unvisited"}},
		}
		var names []string
		defer func() {
			if recover() == nil || p.Doc != "retained comment" ||
				!slices.Equal(p.Consts, []*Value{keep}) || !slices.Equal(names, []string{"drop", "C"}) {
				t.Fatalf("unexpected package state after a nil variable: %+v, calls %q", p, names)
			}
		}()
		p.Filter(func(name string) bool {
			names = append(names, name)
			return name == "C"
		})
	})
}
