package types

import (
	"bufio"
	"encoding/gob"
	"fmt"
	"go/token"
	"io"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanScopeMetadata(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_SCOPE_METADATA"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(bufio.NewReader(f))
	list := func(xs []int) string {
		s := make([]string, len(xs))
		for i, v := range xs {
			s[i] = strconv.Itoa(v)
		}
		return strings.Join(s, ",")
	}
	pool := [4]string{"a", "A", "alpha", "_"}
	for i := 0; ; i++ {
		var c struct {
			V    [11]int
			Want string
		}
		if err := dec.Decode(&c); err != nil {
			if err == io.EOF && i > 0 {
				t.Logf("%d pinned scope metadata cases", i)
				return
			}
			t.Fatal(err)
		}
		v := c.V
		var parent *Scope
		start, end := token.Pos(10), token.Pos(57)
		if v[0] == 1 {
			parent, start, end = Universe, 0, 0
		}
		universeChildren := Universe.NumChildren()
		root := NewScope(parent, start, end, "root")
		if Universe.NumChildren() != universeChildren || root.elems != nil || root.children != nil || root.comment != "root" {
			t.Fatal("unexpected initialized scope state")
		}
		if names := root.Names(); root.Len() != 0 || names == nil || len(names) != 0 || root.Lookup(pool[v[9]]) != nil {
			t.Fatal("unexpected empty scope projections")
		}
		id := map[*Scope]int{nil: 0, Universe: 1, root: 2}
		scopes := []*Scope{root}
		for j := range v[1] {
			child := NewScope(root, token.Pos(11+15*j), token.Pos(24+15*j), "child")
			id[child] = j + 3
			scopes = append(scopes, child)
		}
		if v[2] == 1 {
			grand := NewScope(root.Child(0), 14, 17, "grandchild")
			id[grand] = 6
			scopes = append(scopes, grand)
		}
		other := NewScope(nil, 10, 57, "other")
		id[other] = 7
		objects := map[Object]int{nil: 0}
		var receipts []int
		for j, key := range v[6:9] {
			obj := NewVar(11, nil, pool[key], Typ[Int])
			objects[obj] = j + 1
			if j == 1 && v[10] == 1 {
				other.Insert(obj)
			}
			previous := root.Insert(obj)
			receipts = append(receipts, objects[previous], id[obj.Parent()])
		}
		var metadata []int
		for _, s := range scopes {
			metadata = append(metadata, id[s.Parent()], s.number, int(s.Pos()), int(s.End()))
		}
		child := 0
		if root.NumChildren() > 0 {
			child = id[root.Child(v[5])]
		}
		var yielded []int
		seq := root.Children()
		if v[3] > 0 {
			seq(func(s *Scope) bool {
				yielded = append(yielded, id[s])
				return len(yielded) < v[3]
			})
		}
		pos := token.Pos(v[4])
		names := root.Names()
		if names == nil {
			t.Fatal("unexpected nil names result")
		}
		got := fmt.Sprintf("%s|%d:%d:%s|%t:%d|%d:%s:%d:%s", list(metadata), root.NumChildren(), child, list(yielded),
			root.Contains(pos), id[root.Innermost(pos)], root.Len(), strings.Join(names, ","), objects[root.Lookup(pool[v[9]])], list(receipts))
		if got != c.Want {
			t.Fatalf("row %d %+v yielded %q", i, c, got)
		}
	}
}
