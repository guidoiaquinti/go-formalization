package types

import (
	"bufio"
	"fmt"
	"os"
	"testing"
)

func TestGoLeanTypesIdenticalOrigin(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_TYPES_IDENTICAL_ORIGIN"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows := bufio.NewWriter(f)
	pkg := NewPackage("probe/identical-origin", "probe")
	otherPkg := NewPackage("probe/identical-origin", "probe")
	i, s, b := Typ[Int], Typ[String], Typ[Bool]
	bound := NewInterfaceType(nil, nil).Complete()
	shared := NewTypeName(1, pkg, "N", nil)
	separate := NewTypeName(1, pkg, "N", nil)
	other := NewTypeName(1, otherPkg, "N", nil)
	terminal := NewTypeName(2, pkg, "Plain", nil)
	first := func(obj *TypeName, shape func(Type) Type) *Named {
		p := NewTypeParam(NewTypeName(3, pkg, "P", nil), bound)
		result := NewNamed(obj, shape(p), nil)
		result.SetTypeParams([]*TypeParam{p})
		return result
	}
	a := first(shared, func(p Type) Type { return NewSlice(p) })
	aOtherShape := first(shared, func(p Type) Type { return NewPointer(p) })
	sameSpelling := first(separate, func(p Type) Type { return NewSlice(p) })
	otherScope := first(other, func(p Type) Type { return NewSlice(p) })
	plain := NewNamed(terminal, i, nil)
	plainCopyObject := NewNamed(terminal, s, nil)
	if a == aOtherShape || plain == plainCopyObject || shared == separate ||
		shared.Name() != separate.Name() || shared.Pos() != separate.Pos() || shared.Pkg() != separate.Pkg() {
		t.Fatal("bad shared and same-spelling declaration fixtures")
	}
	type fixture struct {
		named        *Named
		origin       *TypeName
		instantiated bool
	}
	fixtures := []fixture{
		{a, shared, false}, {aOtherShape, shared, false}, {sameSpelling, separate, false},
		{otherScope, other, false}, {plain, terminal, false}, {plainCopyObject, terminal, false},
	}
	product := func(orig *Named, expected *TypeName, types ...Type) {
		t.Helper()
		for _, arg := range types {
			result, err := Instantiate(nil, orig, []Type{arg}, false)
			if err != nil {
				t.Fatal(err)
			}
			value := result.(*Named)
			if value == orig || value.obj == expected {
				t.Fatal("instantiation did not create an independent object descriptor")
			}
			fixtures = append(fixtures, fixture{value, expected, true})
		}
	}
	product(a, shared, i, s, b, i)
	product(aOtherShape, shared, i, s)
	product(sameSpelling, separate, i, s)
	product(otherScope, other, i, b)
	ids := map[*TypeName]int{}
	id := func(obj *TypeName) int {
		if num, ok := ids[obj]; ok {
			return num
		}
		num := len(ids) + 1
		ids[obj] = num
		return num
	}
	originID := func(w fixture) int {
		if w.named.Origin().Obj() != w.origin {
			t.Fatal("unexpected fixture origin object")
		}
		if w.instantiated {
			return id(w.origin)
		}
		return -1
	}
	for _, left := range fixtures {
		for _, right := range fixtures {
			want := left.origin == right.origin
			got := identicalOrigin(left.named, right.named)
			if got != want {
				t.Fatalf("origins of %v and %v: got %t, want %t", left.named, right.named, got, want)
			}
			fmt.Fprintf(rows, "%d %d %d %d|%t\n", id(left.named.obj), originID(left), id(right.named.obj), originID(right), got)
		}
	}
	if err := rows.Flush(); err != nil {
		t.Fatal(err)
	}
}
