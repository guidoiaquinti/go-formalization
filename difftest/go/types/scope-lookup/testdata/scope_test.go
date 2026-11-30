package types

import (
	"encoding/gob"
	"fmt"
	"go/token"
	"io"
	"os"
	"runtime"
	"strconv"
	"testing"
)

func TestGoLeanScopeLookup(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_TYPES_SCOPE_LOOKUP"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	count := 520
	if override := os.Getenv("GOLEAN_TYPES_SCOPE_LOOKUP_COUNT"); override != "" {
		count, err = strconv.Atoi(override)
		if err != nil || count <= 0 {
			t.Fatalf("invalid replay count %q", override)
		}
	}
	dec := gob.NewDecoder(f)
	varFor := func(name string) *Var { return NewVar(1, nil, name, Typ[Int]) }
	for row := 0; ; row++ {
		var c struct {
			Mode, A, B, C, D int
			Want             string
		}
		if err := dec.Decode(&c); err != nil {
			if err == io.EOF && row == count {
				t.Logf("%d pinned scope lookup rows", row)
				return
			}
			t.Fatalf("row %d: %v", row, err)
		}
		var got, want string
		switch c.Mode {
		case 0, 1:
			calls := 0
			s := NewScope(nil, 0, 0, "test")
			alternate := NewScope(nil, 0, 0, "prior")
			obj := varFor("target")
			obj.setParent(alternate)
			other := varFor("other")
			makeLazy := func(name string) Object {
				return &lazyObject{parent: s, resolve: func() Object { calls++; return varFor(name) }}
			}
			content := []Object{nil, obj, makeLazy("target")}
			disjoint := []Object{nil, other, makeLazy("other")}
			if c.B != 0 {
				s.elems = map[string]Object{"target": content[c.A], "other": disjoint[c.C]}
			}
			incoming := []Object{nil, varFor("new name"), makeLazy("target")}
			inserted := true
			state := c.D
			expectedInserted := true
			if c.Mode == 0 {
				s.insert("target", incoming[c.D])
				if s.elems["target"] != incoming[c.D] {
					t.Fatal("insert did not retain supplied pointer")
				}
			} else {
				inserted = s._InsertLazy("target", func() Object { calls++; return obj })
				expectedInserted = c.A == 0
				state = c.A
				if expectedInserted {
					state = 2
					if l, ok := s.elems["target"].(*lazyObject); !ok || l.parent != s {
						t.Fatal("lazy insertion did not record the owning scope")
					}
				} else if s.elems["target"] != content[c.A] {
					t.Fatal("lazy insertion overwrote an existing slot")
				}
			}
			if s.elems["other"] != disjoint[c.C] || obj.Parent() != alternate {
				t.Fatal("insertion modified disjoint storage or the existing parent")
			}
			binding := func(obj Object) int {
				switch obj.(type) {
				case nil:
					return 0
				case *lazyObject:
					return 2
				default:
					return 1
				}
			}
			got = fmt.Sprintf("%t|%t|%d|%d|%d", inserted, s.elems != nil, binding(s.elems["target"]), binding(s.elems["other"]), calls)
			want = fmt.Sprintf("%t|true|%d|%d|0", expectedInserted, state, c.C)
		case 2:
			owner, alternate := NewScope(nil, 0, 0, "owner"), NewScope(nil, 0, 0, "prior")
			obj := varFor("wanted")
			if c.B == 2 {
				obj.setParent(alternate)
			}
			calls := 0
			l := &lazyObject{parent: owner}
			l.resolve = func() Object {
				calls++
				switch c.A {
				case 0:
					return obj
				case 1:
					return l
				case 2:
					return varFor("wrong")
				case 3:
					return nil
				default:
					panic("test callback")
				}
			}
			probe := func() (receipt string) {
				defer func() {
					switch v := recover(); v {
					case nil:
					case "recursive lazy object":
						receipt = "recursive"
					case "lazy object has unexpected name":
						receipt = "name"
					case "test callback":
						receipt = "callback"
					default:
						if _, ok := v.(runtime.Error); !ok {
							panic(v)
						}
						receipt = "nil-callback"
					}
				}()
				v := resolve("wanted", l)
				if v == nil {
					return "nil"
				}
				if v != obj {
					t.Fatal("resolve substituted a different object")
				}
				return "obj"
			}
			first, second := probe(), probe()
			parent := 0
			if l.obj != nil {
				switch l.obj.Parent() {
				case owner:
					parent = 1
				case alternate:
					parent = 2
				default:
					t.Fatal("resolve returned an object without correct parent")
				}
			}
			got = fmt.Sprintf("%s|%s|%d|%d", first, second, parent, calls)
			if c.A == 0 {
				want = fmt.Sprintf("obj|obj|%d|1", max(1, c.B))
			} else {
				want = []string{"", "recursive|nil|0|1", "name|nil|0|1", "nil-callback|nil|0|1", "callback|nil|0|1"}[c.A]
			}
		case 3:
			grand := NewScope(nil, 0, 0, "grand")
			parent := NewScope(grand, 0, 0, "parent")
			child := NewScope(parent, 0, 0, "child")
			foreign := NewScope(nil, 0, 0, "other package")
			scopes := [3]*Scope{child, parent, grand}
			positions := [3]int{c.A, c.B, c.C}
			objects := map[Object]int{nil: 0}
			scopeIDs := map[*Scope]int{nil: 0, child: 1, parent: 2, grand: 3}
			expect := 0
			for i, pos := range positions {
				if pos < 0 {
					continue
				}
				o := varFor("target")
				o.setScopePos(token.Pos(pos))
				o.setParent(foreign)
				scopes[i].Insert(o)
				objects[o] = i + 1
				if expect == 0 && (c.D == 0 || pos <= c.D) {
					expect = i + 1
				}
			}
			owner, obj := child.LookupParent("target", token.Pos(c.D))
			if obj != nil && obj.Parent() != foreign {
				t.Fatal("lookup must preserve the object's foreign parent")
			}
			scopeID, knownScope := scopeIDs[owner]
			objectID, knownObject := objects[obj]
			if !knownScope || !knownObject {
				t.Fatal("lookup returned an unexpected scope or object")
			}
			got = fmt.Sprintf("%d:%d", scopeID, objectID)
			want = fmt.Sprintf("%d:%d", expect, expect)
		case 4:
			var o Object
			if c.A != 0 {
				o = varFor("unrelated")
			}
			result := resolve("wanted", o)
			if result != o {
				t.Fatal("resolve changed a nonlazy object")
			}
			got, want = "nil|0", "nil|0"
			if result != nil {
				got = "obj|0"
			}
			if c.A != 0 {
				want = "obj|0"
			}

		}
		if got != want || c.Want != want {
			t.Fatalf("row %d %+v: native %q, Lean %q, want %q", row, c, got, c.Want, want)
		}
	}
}
