package types

import (
	"encoding/gob"
	"fmt"
	"go/token"
	"io"
	"os"
	"strconv"
	"testing"
)

func TestGoLeanComparability(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_COMPARABILITY"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(f)
	wantCount := 28 * 2 * 258
	if value := os.Getenv("GOLEAN_COMPARABILITY_COUNT"); value != "" {
		wantCount, err = strconv.Atoi(value)
		if err != nil || wantCount < 1 {
			t.Fatalf("invalid requested row count %q", value)
		}
	}
	var count int
	if err := dec.Decode(&count); err != nil || count != wantCount {
		t.Fatalf("invalid row count %d: %v", count, err)
	}
	pkg := NewPackage("p", "pkg")
	arr := func(t Type) *Array { return NewArray(t, 2) }
	record := func(ts ...Type) *Struct {
		var fields []*Var
		for i, ty := range ts {
			fields = append(fields, NewField(token.NoPos, pkg, string(rune('a'+i)), ty, false))
		}
		return NewStruct(fields, nil)
	}
	constraint := func(comparable bool, terms termlist) *Interface {
		iface := NewInterfaceType(nil, nil)
		// Keep the constructed interface separate from the shared empty interface.
		clone := *iface
		clone.tset = &_TypeSet{terms: terms, comparable: comparable}
		return &clone
	}
	typeParam := func(name string, constraint *Interface) *TypeParam {
		return NewTypeParam(NewTypeName(token.NoPos, pkg, name, nil), constraint)
	}
	slice := NewSlice(Typ[Int])
	pointer := NewPointer(slice)
	arraySlice := arr(slice)
	recordSlice := record(Typ[Int], slice)
	unconstrained := constraint(false, allTermlist)
	strict := constraint(true, allTermlist)
	empty := constraint(false, nil)
	mixed := constraint(false, termlist{{typ: Typ[Int]}, {typ: slice}})
	allowed := constraint(false, termlist{{typ: pointer}, {typ: Typ[Int]}})
	named := NewNamed(NewTypeName(token.NoPos, pkg, "S", nil), recordSlice, nil)
	alias := NewAlias(NewTypeName(token.NoPos, pkg, "L", nil), slice)
	cyclicConstraint := constraint(false, nil)
	cyclic := typeParam("Cycle", cyclicConstraint)
	cyclicConstraint.tset.terms = termlist{{typ: cyclic}}
	catalog := []Type{
		Typ[Int], Typ[Invalid], Typ[UntypedNil], slice, NewMap(Typ[Int], slice),
		NewSignatureType(nil, nil, nil, nil, nil, false), pointer, NewChan(SendRecv, slice),
		arr(Typ[Int]), arraySlice, recordSlice, record(slice, Typ[Int]), unconstrained, strict, empty, mixed, allowed,
		named, alias, typeParam("Mixed", mixed), typeParam("Strict", strict), typeParam("Empty", empty), cyclic,
		arr(unconstrained), record(arraySlice), record(), record(unconstrained, Typ[Int]), arr(alias),
	}
	ids := make(map[Type]int, len(catalog))
	for id, ty := range catalog {
		if _, duplicate := ids[ty]; duplicate {
			t.Fatalf("duplicate fixture type at %d", id)
		}
		ids[ty] = id
	}
	describe := func(err *typeError) string {
		if err == nil {
			return "ok"
		}
		if err == &emptyTypeError {
			return "unadorned"
		}
		if err.format_ == "empty type set" && len(err.args) == 0 {
			return "empty"
		}
		if err.format_ == "incomparable types in type set" && len(err.args) == 0 {
			return "incomparable"
		}
		if len(err.args) == 1 {
			ty, ok := err.args[0].(Type)
			id, known := ids[ty]
			if ok && known {
				switch err.format_ {
				case "struct containing %s cannot be compared":
					return fmt.Sprintf("field:%d", id)
				case "%s cannot be compared":
					return fmt.Sprintf("array:%d", id)
				}
			}
		}
		t.Fatalf("unexpected diagnostic: %#v", err)
		return ""
	}
	for i := range count {
		var r struct {
			ID, Dynamic, MapMode, True, False int
			Want                              string
		}
		if err := dec.Decode(&r); err != nil {
			t.Fatalf("row %d: %v", i, err)
		}
		var seen map[Type]bool
		if r.MapMode != 0 {
			seen = make(map[Type]bool)
			for j, ty := range catalog {
				if r.True&(1<<j) != 0 {
					seen[ty] = true
				} else if r.False&(1<<j) != 0 {
					seen[ty] = false
				}
			}
		}
		ty := catalog[r.ID]
		result := describe(comparableType(ty, r.Dynamic != 0, seen))
		mapText := "-"
		if seen != nil {
			for ty := range seen {
				if _, ok := ids[ty]; !ok {
					t.Fatalf("row %d: unexpected visited type %T", i, ty)
				}
			}
			bits := make([]byte, len(catalog))
			for j, ty := range catalog {
				flag, present := seen[ty]
				switch {
				case !present:
					bits[j] = '-'
				case flag:
					bits[j] = '1'
				default:
					bits[j] = '0'
				}
			}
			mapText = string(bits)
		}
		got := fmt.Sprintf("%t|%s|%s", Comparable(ty), result, mapText)
		if got != r.Want {
			t.Fatalf("row %d %+v: Go %q, Lean %q", i, r, got, r.Want)
		}
	}
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		t.Fatalf("expected end of rows: %v", err)
	}
}
