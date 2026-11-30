package types

import (
	"encoding/gob"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"testing"
)

func TestGoLeanTypeParamState(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_TYPEPARAM_STATE"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(f)
	iv := NewInterfaceType(nil, []Type{Typ[Int]})
	named := NewNamed(NewTypeName(1, nil, "I", nil), iv, nil)
	param := NewTypeParam(NewTypeName(1, nil, "U", nil), iv)
	slice := NewSlice(Typ[Bool])
	bounds := []Type{nil, Typ[Invalid], iv, named, param, Typ[String], slice}
	ids := map[Type]int{nil: 0, &emptyInterface: 0}
	for i, b := range bounds {
		ids[b] = i
	}
	observe := func(call func() Type) (out string) {
		defer func() {
			if recover() != nil {
				out = "panic"
			}
		}()
		got := call()
		if id, ok := ids[got]; ok {
			return strconv.Itoa(id)
		}
		if wrapped, ok := got.(*Interface); ok && wrapped.implicit && wrapped.NumEmbeddeds() == 1 && wrapped.tset != nil {
			return "7"
		}
		return "unexpected constraint type"
	}
	for i := 0; ; i++ {
		var c struct {
			Obj, Initial, Replacement, Index, Linked int
			Want                                     string
		}
		if err := dec.Decode(&c); errors.Is(err, io.EOF) {
			if i == 0 {
				t.Fatal("no type parameter cases")
			}
			t.Logf("pinned type parameter methods passed %d receipts", i)
			return
		} else if err != nil {
			t.Fatal(err)
		}
		objects := []*TypeName{nil, NewTypeName(1, nil, "A", nil), NewTypeName(2, nil, "B", nil), NewTypeName(3, nil, "C", nil)}
		o := objects[c.Obj]
		if c.Linked != 0 {
			o.typ = Typ[Int]
		}
		before := lastID.Load()
		p := NewTypeParam(o, bounds[c.Initial])
		if p.id != uint64(before+1) || p.check != nil {
			t.Fatalf("row %d: invalid constructor state", i)
		}
		objID := 0
		for i, item := range objects {
			if p.Obj() == item {
				objID = i
			}
		}
		initialIndex := p.Index()
		initialConstraint := observe(p.Constraint)
		linked := 0
		if o.Type() == p {
			linked = c.Obj
		} else if o.Type() == Typ[Int] {
			linked = 99
		}
		if c.Index >= 0 {
			others := make([]*TypeParam, c.Index+1)
			for j := range c.Index {
				others[j] = NewTypeParam(NewTypeName(1, nil, "V", nil), nil)
			}
			others[c.Index] = p
			holder := NewNamed(NewTypeName(1, nil, "Holder", nil), NewStruct(nil, nil), nil)
			holder.SetTypeParams(others)
		}
		index := p.Index()
		initialUnderlying := observe(p.Underlying)
		panics := observe(func() Type { p.SetConstraint(bounds[c.Replacement]); return nil }) == "panic"
		finalConstraint := observe(p.Constraint)
		finalUnderlying := observe(p.Underlying)
		if finalUnderlying != observe(func() Type { return p.iface() }) {
			t.Fatalf("row %d: method did not return iface identity", i)
		}
		embedded := 0
		if wrapper, ok := p.bound.(*Interface); ok && wrapper.implicit && wrapper.NumEmbeddeds() == 1 {
			if p.Underlying() != wrapper || p.iface() != wrapper || p.Constraint() != wrapper {
				t.Fatalf("row %d: constraint wrapper did not retain identity", i)
			}
			embedded = ids[wrapper.EmbeddedType(0)]
		}
		got := fmt.Sprintf("%d|%d|%s|%d|%d|%s|%t|%s|%s|%d", objID, initialIndex, initialConstraint, linked, index, initialUnderlying, panics, finalConstraint, finalUnderlying, embedded)
		if got != c.Want {
			t.Fatalf("row %d (%+v): Go = %q, want %q", i, c, got, c.Want)
		}
	}
}
