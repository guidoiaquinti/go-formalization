package types

import (
	"encoding/gob"
	"errors"
	"fmt"
	"io"
	"os"
	"testing"
)

func TestGoLeanAliasResolution(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_ALIAS_RESOLUTION"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(f)
	named := NewNamed(NewTypeName(1, nil, "T", nil), Typ[Int], nil)
	terminal := []Type{nil, Typ[Int], named, (*Alias)(nil), (*Named)(nil)}
	for i := 0; ; i++ {
		var c struct {
			Terminal, Depth, NestedCache, RootCache, Prelinked, Nonalias int
			Want                                                         string
		}
		if err := dec.Decode(&c); errors.Is(err, io.EOF) {
			if i == 0 {
				t.Fatal("no alias resolution rows")
			}
			t.Logf("pinned alias resolution matched %d rows", i)
			return
		} else if err != nil {
			t.Fatal(err)
		}
		ids := map[Type]int{Typ[String]: 9}
		for i, t := range terminal {
			ids[t] = i
		}
		id := func(t Type) int {
			if n, ok := ids[t]; ok {
				return n
			}
			return -1
		}
		rhs := terminal[c.Terminal]
		for j := range c.Depth {
			node := &Alias{fromRHS: rhs}
			if c.NestedCache != 0 {
				node.actual = Typ[String]
			}
			ids[node] = 20 + j
			rhs = node
		}
		obj := NewTypeName(1, nil, "A", nil)
		if c.Prelinked != 0 {
			obj.typ = Typ[String]
		}
		created := NewAlias(obj, rhs)
		ids[created] = 10
		objID := 0
		if created.Obj() == obj {
			objID = 1
		}
		originID := id(created.Origin())
		root := &Alias{fromRHS: rhs, actual: terminal[c.RootCache]}
		private := &Alias{fromRHS: rhs, actual: terminal[c.RootCache]}
		cleaned := &Alias{fromRHS: rhs, actual: terminal[c.RootCache]}
		var target Type = root
		var namedTarget Type = &Alias{fromRHS: rhs, actual: terminal[c.RootCache]}
		if c.Nonalias != 0 {
			target = terminal[c.Terminal]
			namedTarget = target
		}
		publicValue := Unalias(target)
		privateValue := unalias(private)
		cleaned.cleanup()
		namedID := 0
		if got := asNamed(namedTarget); got != nil {
			namedID = id(got)
		}
		got := fmt.Sprintf("%d|%d|%d|%d|%d|%d|%d|%d|%d|%d|%d", objID, originID, id(created.Rhs()), id(created.actual),
			id(obj.Type()), id(publicValue), id(rootCache(target)), id(privateValue), id(private.actual), id(cleaned.actual), namedID)
		if got != c.Want {
			t.Fatalf("row %d (%+v): Go = %q, want %q", i, c, got, c.Want)
		}
	}
}

func rootCache(value Type) Type {
	if a, ok := value.(*Alias); ok && a != nil {
		return a.actual
	}
	return nil
}
