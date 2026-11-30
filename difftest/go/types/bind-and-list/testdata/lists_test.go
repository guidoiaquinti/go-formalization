package types

import (
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"runtime"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanTypesBindAndList(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_TYPES_BIND_AND_LIST"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	count := 1354
	if override := os.Getenv("GOLEAN_TYPES_BIND_AND_LIST_COUNT"); override != "" {
		count, err = strconv.Atoi(override)
		if err != nil || count <= 0 {
			t.Fatalf("invalid replay count %q", override)
		}
	}
	dec := gob.NewDecoder(f)
	makeParam := func(name string) *TypeParam { return NewTypeParam(NewTypeName(1, nil, name, nil), nil) }
	params := []*TypeParam{nil, {}, makeParam("T"), makeParam("T"), makeParam("É"), makeParam("int"), makeParam("any")}
	pkg := NewPackage("named", "named")
	typ := NewNamed(NewTypeName(1, pkg, "X", nil), NewStruct(nil, nil), nil)
	types := []Type{nil, Typ[Int], NewSlice(Typ[Bool]), typ, NewPointer(Typ[String]), params[5], (*Pointer)(nil), NewStruct(nil, nil)}
	const crash = "panic"
	paramTexts := []string{crash, "<unnamed type parameter>", "T", "T", "É", "int/* type parameter */", "any/* type parameter */"}
	typeTexts := []string{"<nil>", "int", "[]bool", "named.X", "*string", paramTexts[5], crash, "struct{}"}
	format := func(present bool, ids []int, texts []string) string {
		if !present {
			return crash
		}
		parts := make([]string, len(ids))
		for i, id := range ids {
			parts[i] = texts[id]
			if parts[i] == crash {
				return crash
			}
		}
		return "[" + strings.Join(parts, ", ") + "]"
	}
	probe := func(fn func() string) (result string) {
		defer func() {
			if v := recover(); v != nil {
				if _, ok := v.(runtime.Error); !ok {
					panic(v)
				}
				result = crash
			}
		}()
		return fn()
	}
	for row := 0; ; row++ {
		var c struct {
			Mode, A, B int
			Keys       []int
			Want       string
		}
		if err := dec.Decode(&c); err != nil {
			if err == io.EOF && row == count {
				t.Logf("%d pinned bind and list rows", row)
				return
			}
			t.Fatalf("row %d: %v", row, err)
		}
		var got, want string
		switch c.Mode {
		case 0:
			a, b := makeParam("P"), makeParam("Q")
			a.index, b.index = c.A, c.B
			pool := []*TypeParam{a, b, nil}
			list := make([]*TypeParam, len(c.Keys))
			for i, key := range c.Keys {
				list[i] = pool[key]
			}
			outcome := func() (out string) {
				defer func() {
					switch v := recover(); v {
					case nil:
					case "type parameter bound more than once":
						out = "rebind"
					default:
						if _, ok := v.(runtime.Error); !ok {
							panic(v)
						}
						out = "nil-parameter"
					}
				}()
				result := bindTParams(list)
				if result == nil {
					return "nil-list"
				}
				if len(result.tparams) != len(list) || len(list) == 0 || &result.tparams[0] != &list[0] {
					t.Fatalf("row %d: binding changed list length or backing storage", row)
				}
				return "list"
			}()
			state := [2]int{c.A, c.B}
			expected := "nil-list"
			if len(c.Keys) > 0 {
				expected = "list"
				for i, k := range c.Keys {
					if k == 2 {
						expected = "nil-parameter"
						break
					}
					if state[k] >= 0 {
						expected = "rebind"
						break
					}
					state[k] = i
				}
			}
			got = fmt.Sprintf("%s:%d,%d", outcome, a.index, b.index)
			want = fmt.Sprintf("%s:%d,%d", expected, state[0], state[1])
		case 1:
			var list *TypeParamList
			if c.A != 0 {
				list = &TypeParamList{}
				for _, k := range c.Keys {
					list.tparams = append(list.tparams, params[k])
				}
			}
			got = probe(list.String)
			want = format(c.A != 0, c.Keys, paramTexts)
		case 2:
			var list *TypeList
			if c.A != 0 {
				list = &TypeList{}
				for _, k := range c.Keys {
					list.types = append(list.types, types[k])
				}
			}
			got = probe(list.String)
			want = format(c.A != 0, c.Keys, typeTexts)
		case 3:
			got = probe(params[c.A].String)
			want = paramTexts[c.A]
		}
		if got != want || c.Want != want {
			t.Fatalf("row %d %+v: Go %q, Lean %q, expect %q", row, c, got, c.Want, want)
		}
	}
}
