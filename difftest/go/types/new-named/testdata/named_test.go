package types

import (
	"encoding/gob"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanNewNamed(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_NEW_NAMED"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(f)
	named := NewNamed(NewTypeName(1, nil, "N", nil), Typ[Int], nil)
	types := []Type{nil, Typ[Int], NewStruct(nil, nil), named,
		NewAlias(NewTypeName(1, nil, "A", nil), named), NewAlias(NewTypeName(1, nil, "B", nil), Typ[Int]),
		(*Named)(nil), NewAlias(NewTypeName(1, nil, "U", nil), nil)}
	m1 := NewFunc(1, nil, "M", NewSignatureType(nil, nil, nil, nil, nil, false))
	m2 := NewFunc(1, nil, "N", NewSignatureType(nil, nil, nil, nil, nil, false))
	observe := func(f func() *Named) (value *Named, panicked bool) {
		defer func() { panicked = recover() != nil }()
		return f(), false
	}
	for i := 0; ; i++ {
		var r struct {
			Mode, Checker, Obj, Linked, RHS, Methods int
			Want                                     string
		}
		if err := dec.Decode(&r); errors.Is(err, io.EOF) {
			if i == 0 {
				t.Fatal("no named constructor fixtures")
			}
			t.Logf("pinned named constructors matched %d rows", i)
			return
		} else if err != nil {
			t.Fatal(err)
		}
		var obj *TypeName
		if r.Obj != 0 {
			obj = NewTypeName(1, nil, []string{"", "First", "Second"}[r.Obj], nil)
			if r.Linked != 0 {
				obj.typ = Typ[String]
			}
		}
		var check *Checker
		cleanupMarker := &Named{}
		if r.Checker != 0 {
			check = &Checker{cleaners: []cleaner{cleanupMarker}}
		}
		methods := [][]*Func{nil, {}, {m1, m2, m1}}[r.Methods]
		before := Type(nil)
		if obj != nil {
			before = obj.Type()
		}
		value, panicked := observe(func() *Named {
			if r.Mode == 0 {
				return NewNamed(obj, types[r.RHS], methods)
			}
			return check.newNamed(obj, types[r.RHS], methods)
		})
		got := "panic"
		if panicked {
			if obj != nil && obj.Type() != before {
				t.Fatalf("row %d linked before rejection", i)
			}
		} else {
			if value.obj != obj || value.check != check || value.inst != nil {
				t.Fatalf("row %d incorrect constructor identity", i)
			}
			cleanup := false
			if check != nil {
				if len(check.cleaners) != 2 || check.cleaners[0] != cleanupMarker || check.cleaners[1] != value {
					t.Fatalf("row %d incorrect cleanup schedule", i)
				}
				cleanup = true
			}
			ids := map[Type]int{value: 10, Typ[String]: 9}
			for j, tr := range types {
				ids[tr] = j
			}
			mids := map[*Func]int{m1: 1, m2: 2}
			list := "nil"
			if value.methods != nil {
				vals := make([]string, len(value.methods))
				for j, m := range value.methods {
					vals[j] = strconv.Itoa(mids[m])
				}
				list = "[" + strings.Join(vals, ",") + "]"
			}
			if len(methods) > 0 && &value.methods[0] != &methods[0] {
				t.Fatalf("row %d copied the supplied method list", i)
			}
			got = fmt.Sprintf("%d|%d|%d|%s|%t|%t|%d|%t|%t", r.Obj, ids[obj.Type()], ids[value.fromRHS], list, cleanup,
				value.allowNilRHS, ids[value.underlying], value.stateHas(hasUnder), value.stateHas(hasMethods))
		}
		if got != r.Want {
			t.Fatalf("row %d (%+v): Go %q, want %q", i, r, got, r.Want)
		}
	}
}
