package types

import (
	"encoding/gob"
	"fmt"
	"go/ast"
	"go/token"
	"io"
	"os"
	"strconv"
	"testing"
)

func TestGoLeanCheckerScopes(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_CHECKER_SCOPES"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	count := 490
	if override := os.Getenv("GOLEAN_CHECKER_SCOPES_COUNT"); override != "" {
		count, err = strconv.Atoi(override)
		if err != nil || count <= 0 {
			t.Fatalf("invalid replay count %q", override)
		}
	}
	decoder := gob.NewDecoder(f)
	panicked := func(fn func()) (failed bool) {
		defer func() { failed = recover() != nil }()
		fn()
		return false
	}
	for row := 0; ; row++ {
		var c struct {
			Mode, A, B, C, D int
			Want             string
		}
		if err := decoder.Decode(&c); err != nil {
			if err == io.EOF && row == count {
				t.Logf("%d pinned checker scope rows", row)
				return
			}
			t.Fatalf("row %d: %v", row, err)
		}
		var got, want string
		switch c.Mode {
		case 0:
			parents := []*Scope{nil, NewScope(nil, 0, 0, "parent"), Universe}
			parent := parents[c.A]
			for range c.B {
				NewScope(parent, 0, 0, "prior child")
			}
			nodes := []ast.Node{nil, &ast.Ident{NamePos: 3, Name: "x"}, &ast.Ident{NamePos: 5, Name: "yz"}}
			target := nodes[c.D]
			key := &ast.Ident{Name: "untouched"}
			previous := NewScope(nil, 0, 0, "preexisting")
			check := &Checker{Info: &Info{}}
			check.scope = parent
			if c.C != 0 {
				check.Scopes = map[ast.Node]*Scope{key: previous, target: previous}
			}
			count := func() int {
				if parent == nil {
					return 0
				}
				return parent.NumChildren()
			}
			failed := panicked(func() { check.openScope(target, "trace") })
			if c.C != 0 && check.Scopes[key] != previous {
				t.Fatal("openScope changed unrelated record")
			}
			if failed {
				if check.scope != parent || count() != c.B || c.C != 0 && check.Scopes[target] != previous {
					t.Fatal("openScope panic changed checker state")
				}
				got = "panic"
			} else {
				open := check.scope
				if open == nil || open == parent || open.parent != parent || open.elems != nil || len(open.children) != 0 {
					t.Fatal("openScope did not install an empty child with the requested parent")
				}
				if c.A == 1 && parent.children[len(parent.children)-1] != open {
					t.Fatal("openScope added a child with wrong identity")
				}
				if c.C == 0 && check.Scopes != nil {
					t.Fatal("openScope materialized nil record map")
				}
				isRecorded := check.Scopes[target] == open
				got = fmt.Sprintf("%d:%d:%d:%d:%d:%t:%s", c.A, open.number, open.pos, open.end, count(), isRecorded, open.comment)
			}
			want = "panic"
			if target != nil {
				attached, number := 0, 0
				if c.A == 1 {
					attached, number = 1, c.B+1
				}
				positions := [3][2]int{{}, {3, 4}, {5, 7}}
				span := positions[c.D]
				want = fmt.Sprintf("%d:%d:%d:%d:%d:%t:trace", c.A, number, span[0], span[1], c.B+attached, c.C != 0)
			}
		case 1:
			parents := []*Scope{nil, NewScope(nil, 0, 0, "parent"), Universe}
			check := new(Checker)
			if c.A >= 0 {
				check.scope = NewScope(parents[c.A], 0, 0, "current")
			}
			if panicked(check.closeScope) {
				got = "panic"
			} else {
				ids := map[*Scope]int{nil: 0, parents[1]: 1, parents[2]: 2}
				id, ok := ids[check.scope]
				if !ok {
					t.Fatal("closeScope retained current scope")
				}
				got = strconv.Itoa(id)
			}
			want = "panic"
			if c.A >= 0 {
				want = strconv.Itoa(c.A)
			}
		case 2:
			target, other := &ast.Ident{Name: "target"}, &ast.Ident{Name: "other"}
			old, next := NewScope(nil, 0, 0, "old"), NewScope(nil, 0, 0, "new")
			check := &Checker{Info: &Info{}}
			if c.C != 0 {
				check.Scopes = map[ast.Node]*Scope{target: old, other: old}
			}
			var node ast.Node
			var requested *Scope
			if c.A != 0 {
				node = target
			}
			if c.B != 0 {
				requested = next
			}
			failed := panicked(func() { check.recordScope(node, requested) })
			if c.C == 0 && check.Scopes != nil || c.C != 0 && check.Scopes[other] != old {
				t.Fatal("recordScope modified unrelated data")
			}
			if failed {
				if c.C != 0 && check.Scopes[target] != old {
					t.Fatal("recordScope modified map before assertion")
				}
				got = "panic"
			} else {
				got = "1"
				if check.Scopes[target] == next {
					got = "2"
				}
			}
			want = "1"
			if c.A == 0 || c.B == 0 {
				want = "panic"
			} else if c.C != 0 {
				want = "2"
			}
		case 3:
			grand := NewScope(nil, 0, 0, "grand")
			parent := NewScope(grand, 0, 0, "parent")
			child := NewScope(parent, 0, 0, "child")
			foreign := NewScope(nil, 0, 0, "foreign")
			scopes := []*Scope{child, parent, grand}
			scopeIDs := map[*Scope]int{nil: 0, child: 1, parent: 2, grand: 3}
			objIDs := map[Object]int{nil: 0}
			expected := 0
			for i, position := range []int{c.A, c.B, c.C} {
				if position < 0 {
					continue
				}
				obj := NewVar(token.Pos(1), nil, "target", Typ[Int])
				obj.setParent(foreign)
				obj.setScopePos(token.Pos(position))
				scopes[i].Insert(obj)
				objIDs[obj] = i + 1
				if expected == 0 && (c.D == 0 || position <= c.D) {
					expected = i + 1
				}
			}
			env := environment{scope: child, exprPos: token.Pos(c.D)}
			scope, obj := env.lookupScope("target")
			objectOnly := env.lookup("target")
			if obj != nil && obj.Parent() != foreign {
				t.Fatal("environment changed object parent")
			}
			scopeID, knownScope := scopeIDs[scope]
			objectID, knownObject := objIDs[obj]
			objectOnlyID, knownObjectOnly := objIDs[objectOnly]
			if !knownScope || !knownObject || !knownObjectOnly {
				t.Fatal("environment returned an unexpected scope or object")
			}
			got = fmt.Sprintf("%d:%d:%d", scopeID, objectID, objectOnlyID)
			want = fmt.Sprintf("%d:%d:%d", expected, expected, expected)
		}
		if got != want || c.Want != want {
			t.Fatalf("row %d %+v: Go %q, Lean %q, want %q", row, c, got, c.Want, want)
		}
	}
}
