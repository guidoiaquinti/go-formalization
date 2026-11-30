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

func TestGoLeanNamedMethods(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_NAMED_METHODS"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(f)
	names := []string{"M", "m", "K", "k", "_", "other"}
	pkgs := []*Package{nil, NewPackage("alpha", "a"), NewPackage("alpha", "alternate"), NewPackage("beta", "b"), NewPackage("", "empty")}
	for i := 0; ; i++ {
		var c struct {
			Mask, Query, Fold, Owner, Modifier, Name, Inst, Stop int
			Want                                                 string
		}
		if err := dec.Decode(&c); errors.Is(err, io.EOF) {
			if i == 0 {
				t.Fatal("no named method fixtures")
			}
			t.Logf("pinned named method declarations matched %d rows", i)
			return
		} else if err != nil {
			t.Fatal(err)
		}
		tp := NewNamed(NewTypeName(1, pkgs[c.Owner], "N", nil), NewStruct(nil, nil), nil)
		build := func(pkgIndex, name int) *Func {
			pkg := pkgs[pkgIndex]
			recv := NewVar(1, pkg, "recv", tp)
			return NewFunc(1, pkg, names[name], NewSignatureType(recv, nil, nil, nil, nil, false))
		}
		ids := map[*Func]int{}
		for n := range 5 {
			if c.Mask&(1<<n) == 0 {
				continue
			}
			m := build(c.Owner, n)
			tp.methods = append(tp.methods, m)
			ids[m] = n + 1
		}
		idx := tp.methodIndex(names[c.Query], c.Fold != 0)
		incoming := build(c.Modifier, c.Name)
		ids[incoming] = 6
		if c.Inst != 0 {
			tp.inst = &instance{}
		}
		panics := func() (out bool) {
			defer func() { out = recover() != nil }()
			tp.AddMethod(incoming)
			return
		}()
		// The synthetic instantiated guard fixture checks the pre-mutation
		// assertion. Restore ordinary access to inspect the unchanged list.
		if c.Inst != 0 {
			tp.inst = nil
		}
		id := func(m *Func) string {
			n, ok := ids[m]
			if !ok {
				t.Fatalf("row %d returned an unknown method pointer", i)
			}
			return strconv.Itoa(n)
		}
		var stored, seen []string
		for _, m := range tp.methods {
			stored = append(stored, id(m))
		}
		for m := range tp.Methods() {
			seen = append(seen, id(m))
			if len(seen) > c.Stop {
				break
			}
		}
		got := fmt.Sprintf("%d|%t|%s|%s", idx, panics, strings.Join(stored, ","), strings.Join(seen, ","))
		if got != c.Want {
			t.Fatalf("row %d (%+v): Go %q, want %q", i, c, got, c.Want)
		}
	}
}
