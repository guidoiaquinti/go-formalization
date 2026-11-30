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

func TestGoLeanTypeSetMethods(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_TYPE_SET_METHODS"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(f)
	names := []string{"A", "a", "K", "k", "_", "missing", "K", "B"}
	pkgs := []*Package{nil, NewPackage("alpha", "a"), NewPackage("alpha", "other"), NewPackage("beta", "b"), NewPackage("", "empty")}
	pool := []*Func{}
	ids := map[*Func]int{nil: 0}
	for i, item := range [][2]int{{1, 0}, {0, 1}, {1, 1}, {3, 1}, {3, 2}, {3, 3}, {4, 4}} {
		m := NewFunc(1, pkgs[item[0]], names[item[1]], NewSignatureType(nil, nil, nil, nil, nil, false))
		pool = append(pool, m)
		ids[m] = i + 1
	}
	for i := 0; ; i++ {
		var c struct {
			Mask, Index, Package, Name, Fold int
			Want                             string
		}
		if err := dec.Decode(&c); errors.Is(err, io.EOF) {
			if i == 0 {
				t.Fatal("no type-set method fixtures")
			}
			t.Logf("pinned type-set method queries matched %d rows", i)
			return
		} else if err != nil {
			t.Fatal(err)
		}
		s := &_TypeSet{}
		for j, m := range pool {
			if c.Mask&(1<<j) != 0 {
				s.methods = append(s.methods, m)
			}
		}
		at := func() (result string) {
			defer func() {
				if recover() != nil {
					result = "panic"
				}
			}()
			return strconv.Itoa(ids[s.Method(c.Index)])
		}()
		q, n := pkgs[c.Package], names[c.Name]
		a, b := methodIndex(s.methods, q, n, c.Fold != 0)
		x, y := s.LookupMethod(q, n, c.Fold != 0)
		if got := fmt.Sprintf("%d|%s|%d:%d|%d:%d", s.NumMethods(), at, a, ids[b], x, ids[y]); got != c.Want {
			t.Fatalf("row %d (%+v): Go %q, want %q", i, c, got, c.Want)
		}
	}
}
