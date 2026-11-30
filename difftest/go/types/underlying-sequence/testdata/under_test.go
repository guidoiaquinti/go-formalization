package types

import (
	"encoding/gob"
	"fmt"
	"go/token"
	"io"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanUnderlyingSequence(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_UNDERLYING_SEQUENCE"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(f)
	wantCount := 600
	if value := os.Getenv("GOLEAN_UNDERLYING_SEQUENCE_COUNT"); value != "" {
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
	named := func(name string, typ Type) *Named {
		return NewNamed(NewTypeName(token.NoPos, pkg, name, nil), typ, nil)
	}
	alias := func(name string, typ Type) *Alias { return NewAlias(NewTypeName(token.NoPos, pkg, name, nil), typ) }
	parameter := func(name string, terms termlist) *TypeParam {
		empty := *NewInterfaceType(nil, nil)
		empty.tset = &_TypeSet{terms: terms}
		return NewTypeParam(NewTypeName(token.NoPos, pkg, name, nil), &empty)
	}
	slice := NewSlice(Typ[Int])
	pointer := NewPointer(Typ[Int])
	iFace := NewInterfaceType(nil, nil)
	nSlice := named("NSlice", slice)
	aSlice := alias("ASlice", nSlice)
	nInt := named("NInt", Typ[Int])
	aInt := alias("AInt", nInt)
	ref := parameter("Refs", termlist{{tilde: true, typ: slice}, {typ: nSlice}, {typ: pointer}})
	catalog := []Type{
		nil, Typ[Int], Typ[UnsafePointer], Typ[UntypedNil], slice, pointer,
		NewSignatureType(nil, nil, nil, nil, nil, false), NewMap(Typ[Int], Typ[String]),
		NewChan(SendRecv, Typ[Int]), iFace, nSlice, aSlice, nInt, aInt, NewStruct(nil, nil), NewArray(slice, 2),
		parameter("Universal", allTermlist), parameter("Empty", nil), ref,
		parameter("Mixed", termlist{{typ: aInt}, {tilde: true, typ: slice}}), alias("ARefs", ref),
		parameter("AliasTerm", termlist{{tilde: true, typ: aSlice}}),
		parameter("Unsafe", termlist{{typ: Typ[UnsafePointer]}}), named("NIface", iFace),
	}
	ids := make(map[Type]int, len(catalog))
	for id, ty := range catalog {
		if _, duplicate := ids[ty]; duplicate {
			t.Fatalf("duplicate fixture type at %d", id)
		}
		ids[ty] = id
	}
	typeID := func(ty Type) int {
		if id, ok := ids[ty]; ok {
			return id
		}
		t.Fatalf("unexpected type %T", ty)
		return -1
	}
	pair := func(a, b Type) string { return fmt.Sprintf("%d:%d", typeID(a), typeID(b)) }
	gather := func(items *[]string, stop int, next string) bool {
		*items = append(*items, next)
		return stop == 0 || len(*items) < stop
	}
	for i := range count {
		var row struct {
			ID, StopFirst, StopSecond, Refresh int
			Want                               string
		}
		if err := dec.Decode(&row); err != nil {
			t.Fatalf("row %d: %v", i, err)
		}
		ty := catalog[row.ID]
		var pairs, under, first, second []string
		a := all(ty, func(t, u Type) bool { return gather(&pairs, row.StopFirst, pair(t, u)) })
		b := underIs(ty, func(u Type) bool { return gather(&under, row.StopFirst, strconv.Itoa(typeID(u))) })
		nilable := hasNil(ty)
		seq := typeset(ty)
		seq(func(t, u Type) bool { return gather(&first, row.StopFirst, pair(t, u)) })
		tset := ref.iface().tset
		original := tset.terms
		if row.Refresh != 0 {
			tset.terms = termlist{{typ: Typ[Int]}}
		}
		seq(func(t, u Type) bool { return gather(&second, row.StopSecond, pair(t, u)) })
		tset.terms = original
		got := fmt.Sprintf("%t|%s|%t|%s|%s|%s|%t", a, strings.Join(pairs, ","), b,
			strings.Join(under, ","), strings.Join(first, ","), strings.Join(second, ","), nilable)
		if got != row.Want {
			t.Fatalf("row %d %+v: Go %q, Lean %q", i, row, got, row.Want)
		}
	}
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		t.Fatalf("expected end of rows: %v", err)
	}
}
