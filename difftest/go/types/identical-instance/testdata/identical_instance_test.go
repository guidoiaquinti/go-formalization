package types

import (
	"bufio"
	"fmt"
	"os"
	"slices"
	"testing"
)

func TestGoLeanTypesIdenticalInstance(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_TYPES_IDENTICAL_INSTANCE"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows := bufio.NewWriter(f)
	pkg := NewPackage("probe/identical-instance", "probe")
	i, s := Typ[Int], Typ[String]
	bound := NewInterfaceType(nil, nil).Complete()
	generic := func(name string, differentResult bool) *Signature {
		param := NewTypeParam(NewTypeName(1, pkg, name, nil), bound)
		var result Type = param
		if differentResult {
			result = s
		}
		return NewSignatureType(nil, nil, []*TypeParam{param}, NewTuple(NewParam(2, pkg, "in", param)),
			NewTuple(NewParam(3, pkg, "out", result)), false)
	}
	n1 := NewNamed(NewTypeName(4, pkg, "First", nil), i, nil)
	n2 := NewNamed(NewTypeName(5, pkg, "Second", nil), i, nil)
	type descriptor struct {
		value Type
		class int
	}
	origins := []descriptor{
		{generic("P", false), 0}, {generic("Q", false), 0}, {generic("R", true), 1},
		{n1, 2}, {n2, 3}, {NewAlias(NewTypeName(6, pkg, "AliasFirst", nil), n1), 2},
	}
	args := []descriptor{
		{NewSlice(i), 0}, {NewSlice(i), 0}, {i, 1},
		{NewAlias(NewTypeName(7, pkg, "AliasInt", nil), i), 1}, {n2, 2}, {s, 3},
	}
	for _, pool := range [][]descriptor{origins, args} {
		for a, x := range pool {
			for b, y := range pool {
				if Identical(x.value, y.value) != (x.class == y.class) {
					t.Fatalf("fixture identities %d and %d disagree with their declared classes", a, b)
				}
			}
		}
	}
	if origins[0].value == origins[1].value || args[0].value == args[1].value {
		t.Fatal("wanted structurally identical but distinct genuine descriptors")
	}
	type argumentList struct {
		types   []Type
		classes []int
	}
	lists := []argumentList{{nil, nil}, {[]Type{}, nil}}
	for _, a := range args {
		lists = append(lists, argumentList{[]Type{a.value}, []int{a.class}})
		for _, b := range args {
			lists = append(lists, argumentList{[]Type{a.value, b.value}, []int{a.class, b.class}})
		}
	}
	for a, x := range origins {
		for b, y := range origins {
			for l, left := range lists {
				for r, right := range lists {
					want := x.class == y.class && slices.Equal(left.classes, right.classes)
					got := identicalInstance(x.value, left.types, y.value, right.types)
					if got != want {
						t.Fatalf("origins %d/%d args %d/%d: result %t, want %t", a, b, l, r, got, want)
					}
					fmt.Fprintf(rows, "%d %d %d %d", x.class, y.class, len(left.classes), len(right.classes))
					for _, class := range left.classes {
						fmt.Fprintf(rows, " %d", class)
					}
					for _, class := range right.classes {
						fmt.Fprintf(rows, " %d", class)
					}
					fmt.Fprintf(rows, "|%t\n", got)
				}
			}
		}
	}
	if err := rows.Flush(); err != nil {
		t.Fatal(err)
	}
}
