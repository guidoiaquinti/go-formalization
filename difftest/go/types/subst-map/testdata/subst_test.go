package types

import (
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"testing"
)

func TestGoLeanSubstMap(t *testing.T) {
	testGoLeanSubstMap(t, 729)
}

func testGoLeanSubstMap(t *testing.T, expectedRows int) {
	t.Helper()
	f, err := os.Open(os.Getenv("GOLEAN_SUBST_MAP"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(f)
	a := NewTypeParam(NewTypeName(0, nil, "T", nil), nil)
	b := NewTypeParam(NewTypeName(0, nil, "T", nil), nil)
	pool := []Type{nil, a, b, Typ[Int], (*TypeParam)(nil), (*Pointer)(nil)}
	identity := map[Type]int{}
	for i, typ := range pool {
		identity[typ] = i
	}
	id := func(typ Type) int {
		n, ok := identity[typ]
		if !ok || typ == nil {
			t.Fatalf("unexpected lookup result identity %T", typ)
		}
		return n
	}
	for i := 0; ; i++ {
		var c struct {
			Mode       int
			Keys, Args []int
			Want       string
		}
		if err := dec.Decode(&c); err == io.EOF && i == expectedRows {
			t.Logf("direct substitution maps matched %d fixtures", i)
			return
		} else if err != nil {
			t.Fatalf("row %d: %v", i, err)
		}
		keys := make([]*TypeParam, len(c.Keys))
		for j, k := range c.Keys {
			keys[j] = pool[k].(*TypeParam)
		}
		got := func() (out string) {
			defer func() {
				if recover() != nil {
					out = "panic"
				}
			}()
			var m substMap
			switch c.Mode {
			case 0:
				args := make([]Type, len(c.Args))
				for j, a := range c.Args {
					args[j] = pool[a]
				}
				m = makeSubstMap(keys, args)
			case 1:
				args := make([]*TypeParam, len(c.Args))
				for j, a := range c.Args {
					args[j] = pool[a].(*TypeParam)
				}
				m = makeRenameMap(keys, args)
			}
			if c.Mode != 2 && m == nil {
				t.Fatalf("row %d: constructor returned a nil map", i)
			}
			return fmt.Sprintf("%t:%d:%d:%d:%d", m.empty(), len(m), id(m.lookup(nil)), id(m.lookup(a)), id(m.lookup(b)))
		}()
		if got != c.Want {
			t.Fatalf("row %d (%+v): Go %q, Lean %q", i, c, got, c.Want)
		}
	}
}
