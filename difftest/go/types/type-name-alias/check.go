package main

import (
	"fmt"
	"go/types"
	"log"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func observe(obj *types.TypeName) (result string) {
	defer func() {
		if recover() != nil {
			result = "panic"
		}
	}()
	return strconv.FormatBool(obj.IsAlias())
}

func main() {
	packages := []*types.Package{nil, types.Unsafe, types.NewPackage("example.com/p", "p"), types.NewPackage("unsafe", "unsafe")}
	basics := []struct {
		typ     *types.Basic
		special bool
	}{
		{types.Typ[types.Int], false},
		{types.Typ[types.UnsafePointer], false},
		{types.Universe.Lookup("byte").Type().(*types.Basic), true},
		{types.Universe.Lookup("rune").Type().(*types.Basic), true},
	}
	var wire strings.Builder
	var wants []string
	add := func(o *types.TypeName, p, t int, same, special bool, want string) {
		if got := observe(o); got != want {
			log.Fatalf("package %d type arm %d: Go %s, want %s", p, t, got, want)
		}
		flag := func(b bool) int {
			if b {
				return 1
			}
			return 0
		}
		fmt.Fprintln(&wire, p, t, flag(same), flag(special))
		wants = append(wants, want)
	}
	for p, pkg := range packages {
		name := func(s string, t types.Type) *types.TypeName { return types.NewTypeName(1, pkg, s, t) }
		nobj := name("N", nil)
		n := types.NewNamed(nobj, types.Typ[types.Int], nil)
		tobj := name("T", nil)
		t := types.NewTypeParam(tobj, types.Universe.Lookup("any").Type())
		add(nobj, p, 3, true, false, "false")
		add(tobj, p, 4, true, false, "false")
		for _, s := range []string{"", "int", "Pointer", "byte", "rune", "N", "T", "Other", "名"} {
			add(name(s, nil), p, 0, false, false, "false")
			for _, b := range basics {
				same := s == b.typ.Name()
				want := pkg != types.Unsafe && (pkg != nil || !same || b.special)
				add(name(s, b.typ), p, 1, same, b.special, strconv.FormatBool(want))
			}
			typedNil := "true"
			if p == 0 {
				typedNil = "panic"
			} else if p == 1 {
				typedNil = "false"
			}
			add(name(s, (*types.Basic)(nil)), p, 2, false, false, typedNil)
			add(name(s, (*types.Named)(nil)), p, 6, false, false, "panic")
			add(name(s, (*types.TypeParam)(nil)), p, 7, false, false, "panic")
			add(name(s, (*types.Alias)(nil)), p, 5, false, false, "true")
			add(name(s, n), p, 3, false, false, "true")
			add(name(s, t), p, 4, false, false, "true")
			add(name(s, types.NewSlice(types.Typ[types.Int])), p, 5, false, false, "true")
			obj := name(s, nil)
			types.NewAlias(obj, types.Typ[types.Int])
			add(obj, p, 5, false, false, "true")
		}
	}
	add(nil, 0, 8, false, false, "panic")
	for i, got := range check.LeanRows("godiff-go-types-type-name-alias", len(wants), strings.NewReader(wire.String())) {
		if got != wants[i] {
			log.Fatalf("row %d: Lean %q, want %q", i, got, wants[i])
		}
	}
	fmt.Printf("%d exhaustive pinned TypeName.IsAlias fixtures\n", len(wants))
}
