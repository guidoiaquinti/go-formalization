package types

import (
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanScopeDisplay(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_TYPES_SCOPE_DISPLAY"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	count := 2560
	if override := os.Getenv("GOLEAN_TYPES_SCOPE_DISPLAY_COUNT"); override != "" {
		count, err = strconv.Atoi(override)
		if err != nil || count <= 0 {
			t.Fatalf("invalid replay count %q", override)
		}
	}
	decoder := gob.NewDecoder(f)
	names := []string{"k", "Ω", "A", "K", "a", "K", "ω"}
	queries := append(slices.Clone(names), "B", "")
	foldClass := []int{1, 2, 3, 1, 3, 1, 2, 4, 5}
	exported := [7]bool{false, true, true, true, false, true, false}
	order := []int{2, 5, 4, 0, 1, 6, 3}
	newVar := func(name string) *Var { return NewVar(1, nil, name, Typ[Int]) }
	octets := func(s string) string {
		out := make([]string, len(s))
		for i, b := range []byte(s) {
			out[i] = strconv.Itoa(int(b))
		}
		return strings.Join(out, ",")
	}
	for row := 0; ; row++ {
		var c struct {
			Mode, A, B, C, D int
			Want             string
		}
		if err := decoder.Decode(&c); err != nil {
			if err == io.EOF && row == count {
				t.Logf("%d pinned scope display rows", row)
				return
			}
			t.Fatalf("row %d: %v", row, err)
		}
		var got, want string
		if c.Mode == 0 {
			root := NewScope(nil, 0, 0, "root")
			ids := map[Object]int{}
			calls := [7]int{}
			actual := make([]string, 0, len(names))
			expected := make([]string, 0, len(names))
			for i, name := range names {
				if c.A&(1<<i) == 0 {
					continue
				}
				o := newVar(name)
				ids[o] = i + 1
				if i%2 == 0 {
					root.Insert(o)
				} else {
					if !root._InsertLazy(name, func() Object { calls[i]++; return o }) {
						t.Fatal("could not populate lazy scope fixture")
					}
				}
			}
			for _, o := range root.lookupIgnoringCase(queries[c.B], c.C != 0) {
				id, ok := ids[o]
				if !ok || o.Parent() != root {
					t.Fatal("wrong object identity or parent")
				}
				actual = append(actual, strconv.Itoa(id))
			}
			for _, i := range order {
				match := c.A&(1<<i) != 0 && foldClass[i] == foldClass[c.B] && (c.C == 0 || exported[i])
				if match {
					expected = append(expected, strconv.Itoa(i+1))
				}
				expectedCalls := 0
				if match && i%2 == 1 {
					expectedCalls = 1
				}
				if calls[i] != expectedCalls {
					t.Fatalf("row %d: resolver %d invoked %d times, want %d", row, i, calls[i], expectedCalls)
				}
			}
			got, want = strings.Join(actual, ","), strings.Join(expected, ",")
		} else {
			root := NewScope(nil, 0, 0, "root")
			scopeIDs := map[*Scope]string{root: "@root"}
			type spec struct {
				token, comment string
				mask           int
				children       []spec
			}
			desc := spec{"@root", "root", c.A, nil}
			if c.B&1 != 0 {
				desc.children = append(desc.children, spec{"@first", "first", 42, []spec{{"@grand", "grand", 4, nil}}})
			}
			if c.B&2 != 0 {
				desc.children = append(desc.children, spec{"@second", "seconde é", 16, nil})
			}
			var populate func(*Scope, spec)
			populate = func(s *Scope, d spec) {
				for i, name := range names {
					if d.mask&(1<<i) != 0 {
						s.Insert(newVar(name))
					}
				}
				for _, child := range d.children {
					nested := NewScope(s, 0, 0, child.comment)
					scopeIDs[nested] = child.token
					populate(nested, child)
				}
			}
			populate(root, desc)
			var render func(spec, int, bool) string
			render = func(d spec, depth int, recurse bool) string {
				indent := strings.Repeat(".  ", depth)
				lines := []string{indent + d.comment + " scope " + d.token + " {"}
				for _, i := range order {
					if d.mask&(1<<i) != 0 {
						lines = append(lines, indent+".  var "+names[i]+" int")
					}
				}
				body := strings.Join(lines, "\n") + "\n"
				if recurse {
					for _, ch := range d.children {
						body += render(ch, depth+1, true)
					}
				}
				return body + indent + "}\n"
			}
			normalize := func(s string) string {
				for scope, id := range scopeIDs {
					s = strings.ReplaceAll(s, fmt.Sprintf("%p", scope), id)
				}
				return octets(s)
			}
			var out strings.Builder
			failed := func() (failed bool) {
				defer func() {
					if v := recover(); v != nil {
						if v != "strings: negative Repeat count" {
							panic(v)
						}
						failed = true
					}
				}()
				root.WriteTo(&out, c.C, c.D != 0)
				return false
			}()
			part := normalize(out.String())
			if failed {
				if out.Len() != 0 {
					t.Fatal("negative indent wrote a prefix before panic")
				}
				part = "panic"
			}
			expected := "panic"
			if c.C >= 0 {
				expected = octets(render(desc, c.C, c.D != 0))
			}
			got = part + "|" + normalize(root.String())
			want = expected + "|" + octets(render(desc, 0, false))
		}
		if got != want || c.Want != want {
			t.Fatalf("row %d %+v: Go %q, Lean %q, want %q", row, c, got, c.Want, want)
		}
	}
}
