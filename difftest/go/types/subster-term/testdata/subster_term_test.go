package types

import (
	"bufio"
	"fmt"
	"os"
	"runtime"
	"testing"
)

func TestGoLeanTypesSubsterTerm(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_TYPES_SUBSTER_TERM"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows := bufio.NewWriter(f)
	bound := NewInterfaceType(nil, nil).Complete()
	p := NewTypeParam(NewTypeName(1, nil, "P", nil), bound)
	q := NewTypeParam(NewTypeName(2, nil, "Q", nil), bound)
	integer, text := Typ[Int], Typ[String]
	// Distinct descriptors with equal Go type identity according to Identical.
	// The wrapper compares actual descriptor interfaces, so their references
	// are distinguishable when replacing a type parameter.
	firstSlice, secondSlice := NewSlice(integer), NewSlice(integer)
	if firstSlice == secondSlice || !Identical(firstSlice, secondSlice) {
		t.Fatal("bad independent slice fixtures")
	}
	paired := substMap{p: q, q: text}
	fixtures := []struct {
		source    Type
		mapping   substMap
		expected  Type
		changed   bool
		freshType bool
	}{
		{integer, nil, integer, false, false},
		{integer, paired, integer, false, false},
		{p, nil, p, false, false},
		{p, substMap{q: text}, p, false, false},
		{p, substMap{p: nil}, p, false, false},
		{p, substMap{p: p}, p, false, false},
		{p, paired, q, true, false},
		{q, paired, text, true, false},
		{p, substMap{p: firstSlice}, firstSlice, true, false},
		{p, substMap{p: secondSlice}, secondSlice, true, false},
		{firstSlice, paired, firstSlice, false, false},
		{secondSlice, paired, secondSlice, false, false},
		{NewSlice(p), paired, NewSlice(q), true, true},
		{NewPointer(p), paired, NewPointer(q), true, true},
		{NewArray(p, 4), paired, NewArray(q, 4), true, true},
		{NewMap(p, q), paired, NewMap(q, text), true, true},
		{NewChan(RecvOnly, p), paired, NewChan(RecvOnly, q), true, true},
		{NewPointer(NewSlice(p)), paired, NewPointer(NewSlice(q)), true, true},
	}
	typeIDs := map[Type]int{}
	identity := func(typ Type) int {
		if id, ok := typeIDs[typ]; ok {
			return id
		}
		id := len(typeIDs) + 1
		typeIDs[typ] = id
		return id
	}
	for i, c := range fixtures {
		for bit, tilde := range []bool{false, true} {
			source := NewTerm(tilde, c.source)
			watcher := *source
			subst := subster{smap: c.mapping, ctxt: NewContext()}
			got := subst.term(source)
			if got == nil || *source != watcher || got.Tilde() != tilde || (got == source) == c.changed {
				t.Fatalf("fixture %d, tilde %t: nil, input mutation, or wrong storage/tilde", i, tilde)
			}
			typ := got.Type()
			if c.freshType {
				if !Identical(typ, c.expected) || typ == c.source || typ == c.expected {
					t.Fatalf("fixture %d: wanted a newly substituted type identical to %v, got %v", i, c.expected, typ)
				}
			} else if typ != c.expected {
				t.Fatalf("fixture %d: wanted exact type descriptor %v, got %v", i, c.expected, typ)
			}
			sourceID, wantID := identity(c.source), identity(c.expected)
			storage := "kept"
			if got != source {
				storage = "new"
			}
			// Fresh aggregate descriptor identity is projected after checking its
			// independent structure and reference inequalities above.
			observedID := wantID
			if !c.freshType {
				observedID = identity(typ)
			}
			fmt.Fprintf(rows, "%d %d %d %d|%s:%t:%d\n", i+1, bit, sourceID, wantID, storage, got.Tilde(), observedID)
		}
	}
	for bit, tilde := range []bool{false, true} {
		for _, input := range []*Term{nil, NewTerm(tilde, nil)} {
			func() {
				defer func() {
					caught := recover()
					if input == nil {
						if _, ok := caught.(runtime.Error); !ok {
							t.Fatalf("nil Term panicked %T %v", caught, caught)
						}
						fmt.Fprintf(rows, "-1 %d -1 0|nil pointer panic\n", bit)
					} else {
						if caught != "nil typ" {
							t.Fatalf("nil type panicked %T %v", caught, caught)
						}
						fmt.Fprintf(rows, "1 %d -1 0|nil typ\n", bit)
					}
				}()
				subst := subster{smap: paired, ctxt: NewContext()}
				subst.term(input)
			}()
		}
	}
	if err := rows.Flush(); err != nil {
		t.Fatal(err)
	}
}
