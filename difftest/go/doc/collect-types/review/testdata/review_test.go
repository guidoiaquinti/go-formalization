package doc

import (
	"go/ast"
	"maps"
	"testing"
)

func TestGoLeanCollectTypesReview(t *testing.T) {
	check := func(call func(*Package, []*Type)) bool {
		bindings := map[string]bool{"A": false, "unchanged": false}
		pkg := &Package{syms: bindings}
		types := []*Type{
			{Name: "A", Decl: &ast.GenDecl{}, Consts: []*Value{{Names: []string{"B"}}}},
			{Name: "B", Vars: []*Value{{Names: []string{"duplicate-member"}}}},
			{Name: "C", Consts: []*Value{{Names: []string{"before-panic"}}},
				Funcs: []*Func{nil}, Methods: []*Func{{Name: "after-panic"}}},
			{Name: "D"},
		}
		panicked := func() (panicked bool) {
			defer func() { panicked = recover() != nil }()
			call(pkg, types)
			return false
		}()
		want := map[string]bool{"A": true, "B": true, "C": true, "before-panic": true, "unchanged": false}
		return panicked && maps.Equal(bindings, want) && maps.Equal(pkg.syms, want)
	}
	if !check((*Package).collectTypes) {
		t.Fatal("collectTypes lost duplicate suppression or registration before a failing delegate")
	}
	if check(func(pkg *Package, types []*Type) {
		for _, typ := range types {
			if pkg.syms[typ.Name] {
				continue
			}
			pkg.collectValues(typ.Consts)
			pkg.collectValues(typ.Vars)
			pkg.collectFuncs(typ.Funcs)
			pkg.collectFuncs(typ.Methods)
			pkg.collectInterfaceMethods(typ)
			pkg.collectStructFields(typ)
			pkg.syms[typ.Name] = true
		}
	}) {
		t.Fatal("control accepted registering the type after its members")
	}
}
