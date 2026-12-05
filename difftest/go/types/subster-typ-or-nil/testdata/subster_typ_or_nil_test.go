package types

import (
	"bufio"
	"fmt"
	"os"
	"runtime"
	"testing"
)

func TestGoLeanTypesSubsterTypOrNil(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_TYPES_SUBSTER_TYP_OR_NIL"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows := bufio.NewWriter(f)
	bound := NewInterfaceType(nil, nil).Complete()
	p := NewTypeParam(NewTypeName(1, nil, "P", nil), bound)
	q := NewTypeParam(NewTypeName(2, nil, "Q", nil), bound)
	i, s, invalid := Typ[Int], Typ[String], Typ[Invalid]
	var typedBasic *Basic
	var typedPointer *Pointer
	paired := substMap{p: q, q: s}
	sliceOfInt := NewSlice(i)
	pointerOfString := NewPointer(s)
	fixtures := []struct {
		input         Type
		mapping       substMap
		want          Type
		fresh, panics bool
	}{
		{nil, nil, invalid, false, false},
		{nil, paired, invalid, false, false},
		{i, nil, i, false, false},
		{invalid, paired, invalid, false, false},
		{p, nil, p, false, false},
		{p, substMap{q: s}, p, false, false},
		{p, substMap{p: nil}, p, false, false},
		{p, paired, q, false, false},
		{q, paired, s, false, false},
		{p, substMap{p: invalid}, invalid, false, false},
		{p, substMap{p: typedBasic}, typedBasic, false, false},
		{typedBasic, paired, typedBasic, false, false},
		{typedPointer, paired, nil, false, true},
		{sliceOfInt, paired, sliceOfInt, false, false},
		{pointerOfString, paired, pointerOfString, false, false},
		{NewSlice(p), paired, NewSlice(q), true, false},
		{NewPointer(p), paired, NewPointer(q), true, false},
		{NewArray(p, 0), paired, NewArray(q, 0), true, false},
		{NewMap(p, q), paired, NewMap(q, s), true, false},
		{NewChan(SendOnly, q), paired, NewChan(SendOnly, s), true, false},
		{NewSlice(nil), paired, NewSlice(invalid), true, false},
		{NewArray(nil, 3), paired, NewArray(invalid, 3), true, false},
	}
	ids := map[Type]int{}
	identity := func(typ Type) int {
		if typ == nil {
			return -1
		}
		if id, ok := ids[typ]; ok {
			return id
		}
		id := len(ids) + 1
		ids[typ] = id
		return id
	}
	invalidID := identity(invalid)
	for index, c := range fixtures {
		subst := subster{smap: c.mapping, ctxt: NewContext()}
		var raised any
		var got Type
		func() {
			defer func() { raised = recover() }()
			got = subst.typOrNil(c.input)
		}()
		inputID, expected := identity(c.input), identity(c.want)
		switch {
		case c.panics:
			if _, ok := raised.(runtime.Error); !ok {
				t.Fatalf("fixture %d: wanted runtime panic, got %T %v", index, raised, raised)
			}
			fmt.Fprintf(rows, "%d %d -1|runtime panic\n", invalidID, inputID)
		case raised != nil:
			t.Fatalf("fixture %d: unexpected panic %v", index, raised)
		default:
			observed := expected
			if c.fresh {
				if !Identical(got, c.want) || got == c.want || got == c.input {
					t.Fatalf("fixture %d: wanted reconstructed type structurally identical to %v, got %v", index, c.want, got)
				}
			} else {
				if got != c.want {
					t.Fatalf("fixture %d: wanted exact type identity %T, got %T", index, c.want, got)
				}
				observed = identity(got)
			}
			delegated := expected
			if c.input == nil {
				delegated = -1
			}
			fmt.Fprintf(rows, "%d %d %d|%d\n", invalidID, inputID, delegated, observed)
		}
	}
	if err := rows.Flush(); err != nil {
		t.Fatal(err)
	}
}
