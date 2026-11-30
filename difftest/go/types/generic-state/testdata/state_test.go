package types

import (
	"encoding/gob"
	"errors"
	"io"
	"os"
	"strconv"
	"testing"
)

func TestGoLeanGenericState(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_GENERIC_STATE"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(f)
	alias := func(resolved Type) *Alias { return &Alias{fromRHS: resolved} }
	typename := func(name string) *TypeName { return NewTypeName(1, nil, name, nil) }
	for i := 0; ; i++ {
		var row struct {
			Mode, X, Y, Z int
			Want          string
		}
		if err := dec.Decode(&row); errors.Is(err, io.EOF) {
			if i == 0 {
				t.Fatal("no generic state rows")
			}
			t.Logf("pinned generic metadata predicates matched %d rows", i)
			return
		} else if err != nil {
			t.Fatal(err)
		}
		var got bool
		if row.Mode == 0 {
			var typ Type
			switch row.Y {
			case 0:
				typ = Typ[Int]
			case 1:
				typ = (*Named)(nil)
			case 2:
				typ = &Named{}
			case 3, 4:
				n := NewNamed(typename("N"), NewStruct(nil, nil), nil)
				params := make([]*TypeParam, row.Z)
				for j := range params {
					params[j] = NewTypeParam(typename("P"), NewInterfaceType(nil, nil))
				}
				n.SetTypeParams(params)
				if row.Y == 4 {
					n.inst = &instance{}
				}
				typ = n
			}
			if row.X == 6 {
				typ = (*Alias)(nil)
			} else if row.X != 0 {
				a := alias(typ)
				if row.X == 2 || row.X == 4 {
					a.tparams = &TypeParamList{}
				}
				if row.X == 5 {
					a.tparams = &TypeParamList{tparams: []*TypeParam{NewTypeParam(typename("Q"), nil)}}
				}
				if row.X == 3 || row.X == 4 {
					a.targs = &TypeList{}
				}
				typ = a
			}
			got = isGeneric(typ)
		} else {
			var iface *Interface
			var bound Type
			switch row.Y {
			case 0:
				bound = nil
			case 1:
				bound = Typ[Int]
			case 2:
				bound = (*Interface)(nil)
			case 3:
				bound = NewNamed(typename("B"), nil, nil)
			case 4, 5, 6, 7:
				iface = NewInterfaceType(nil, []Type{Typ[Int]})
				if row.Y == 5 {
					iface.tset = &_TypeSet{}
				}
				if row.Y == 6 {
					iface.tset = &_TypeSet{terms: allTermlist}
				}
				if row.Y == 7 {
					iface.tset = &_TypeSet{terms: termlist{&term{typ: Typ[Int]}}}
				}
				bound = iface
				if row.Z != 0 {
					bound = NewNamed(typename("B"), bound, nil)
				}
			}
			var typ Type
			switch row.X {
			case 0:
				typ = Typ[Int]
			case 1:
				typ = (*TypeParam)(nil)
			case 2:
				typ = &TypeParam{bound: bound}
			case 3:
				typ = alias(&TypeParam{bound: bound})
			}
			got = hasEmptyTypeset(typ)
			if row.Y == 4 && iface.tset != nil {
				t.Fatalf("row %d forced an uncomputed type set", i)
			}
		}
		if strconv.FormatBool(got) != row.Want {
			t.Fatalf("row %d (%+v): Go %t, want %s", i, row, got, row.Want)
		}
	}
}
