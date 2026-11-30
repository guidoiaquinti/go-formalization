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

func TestGoLeanReceiverHelpers(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_RECEIVER_HELPERS"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(f)
	tn := func(s string) *TypeName { return NewTypeName(1, nil, s, nil) }
	structure := NewStruct(nil, nil)
	ptr := NewPointer(structure)
	named := NewNamed(tn("S"), structure, nil)
	pool := []Type{nil, Typ[Int], structure, NewPointer(Typ[Int]), ptr, NewAlias(tn("P"), ptr), NewNamed(tn("N"), ptr, nil),
		(*Pointer)(nil), NewPointer(nil), NewAlias(tn("A"), Typ[Int]), NewAlias(tn("U"), nil), NewPointer(named), named,
		NewAlias(tn("NP"), (*Pointer)(nil))}
	ids := map[Type]int{Typ[Invalid]: 90}
	for i, ty := range pool {
		ids[ty] = i
	}
	observe := func(fn func() string) (out string) {
		defer func() {
			if recover() != nil {
				out = "panic"
			}
		}()
		return fn()
	}
	for i := 0; ; i++ {
		var c struct {
			Which, Signature, Fallback int
			Want                       string
		}
		if err := dec.Decode(&c); errors.Is(err, io.EOF) {
			if i == 0 {
				t.Fatal("no receiver fixtures")
			}
			t.Logf("direct pinned receiver helpers matched %d rows", i)
			return
		} else if err != nil {
			t.Fatal(err)
		}
		ty := pool[c.Which]
		base, ptr := deref(ty)
		identity := func(typ Type) string {
			id, ok := ids[typ]
			if !ok {
				t.Fatalf("row %d unexpected type identity", i)
			}
			return strconv.Itoa(id)
		}
		method := &Func{hasPtrRecv_: c.Fallback != 0}
		switch c.Signature {
		case 1:
			method.typ = (*Signature)(nil)
		case 2:
			method.typ = &Signature{}
		case 3:
			method.typ = &Signature{recv: NewVar(0, nil, "recv", ty)}
		}
		got := fmt.Sprintf("%s:%t|%s|%s|%t", identity(base), ptr,
			observe(func() string { return strconv.FormatBool(isPointer(ty)) }),
			observe(func() string { return identity(derefStructPtr(ty)) }), method.hasPtrRecv())
		if got != c.Want {
			t.Fatalf("row %d (%+v): Go %q, want %q", i, c, got, c.Want)
		}
	}
}
