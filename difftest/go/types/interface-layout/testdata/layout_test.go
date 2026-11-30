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

func TestGoLeanInterfaceLayout(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_INTERFACE_LAYOUT"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	count := 48
	if override := os.Getenv("GOLEAN_INTERFACE_LAYOUT_COUNT"); override != "" {
		count, err = strconv.Atoi(override)
		if err != nil || count <= 0 {
			t.Fatalf("invalid replay count %q", override)
		}
	}
	dec := gob.NewDecoder(f)
	encode := func(s string) string {
		parts := make([]string, len(s))
		for i, b := range []byte(s) {
			parts[i] = strconv.Itoa(int(b))
		}
		return strings.Join(parts, ",")
	}
	texts := []string{"panic", "interface{comparable}", "interface{}", "interface{M()}", "interface{Z() bool; M()}",
		"interface{int; []string}", "interface{M(); example/p.X; A}", "~int | string",
		"/* implicit */ interface{M()}", "/* implicit */ interface{int; string}", "/* implicit */ interface{}",
		"interface{~int | string}"}
	for row := 0; ; row++ {
		var c struct {
			Mode, A, B, C int
			Want          string
		}
		if err := dec.Decode(&c); err != nil {
			if err == io.EOF && row == count {
				t.Logf("%d pinned interface creation and string cases", row)
				return
			}
			t.Fatalf("row %d: %v", row, err)
		}
		var got, want string
		if c.Mode == 0 {
			var check *Checker
			var prior []cleaner
			if c.A != 0 {
				check = new(Checker)
				for range c.B {
					prior = append(prior, &Interface{})
				}
				check.cleaners = append(check.cleaners, prior...)
			}
			value := check.newInterface()
			other := (*Checker)(nil).newInterface()
			if value == nil || value == other || value.check != check || value.embedPos != nil || value.methods != nil || value.embeddeds != nil {
				t.Fatal("newInterface did not create the expected distinct empty instance")
			}
			var schedule, expected []string
			if check != nil {
				for i, entry := range check.cleaners {
					switch {
					case i < len(prior) && entry == prior[i]:
						schedule = append(schedule, strconv.Itoa(i))
					case i == len(prior) && entry == value:
						schedule = append(schedule, "99")
					default:
						t.Fatalf("checker cleanup entry at %d has incorrect pointer identity", i)
					}
				}
				for i := range c.B {
					expected = append(expected, strconv.Itoa(i))
				}
				expected = append(expected, "99")
			}
			got = fmt.Sprintf("%t:%t:%t:%t:%d:%d:%s", value.check != nil, value.complete, value.tset != nil, value.implicit, len(value.methods), len(value.embeddeds), strings.Join(schedule, ","))
			want = fmt.Sprintf("%t:false:false:false:0:0:%s", c.A != 0, strings.Join(expected, ","))
			if check != nil {
				second := check.newInterface()
				if second == nil || second == value || second.check != check || len(check.cleaners) != len(prior)+2 ||
					check.cleaners[len(prior)] != value || check.cleaners[len(prior)+1] != second {
					t.Fatal("second construction did not append another distinct interface")
				}
			}
		} else {
			m := NewFunc(0, nil, "M", NewSignatureType(nil, nil, nil, nil, nil, false))
			z := NewFunc(0, nil, "Z", NewSignatureType(nil, nil, nil, nil, NewTuple(NewVar(0, nil, "", Typ[Bool])), false))
			pkg := NewPackage("example/p", "p")
			x := NewNamed(NewTypeName(1, pkg, "X", nil), Typ[Int], nil)
			a := NewAlias(NewTypeName(1, nil, "A", nil), Typ[String])
			union := NewUnion([]*Term{NewTerm(true, Typ[Int]), NewTerm(false, Typ[String])})
			pool := []*Interface{
				nil, asNamed(universeComparable.Type()).underlying.(*Interface), {},
				{methods: []*Func{m}}, {methods: []*Func{z, m}},
				{embeddeds: []Type{Typ[Int], NewSlice(Typ[String])}},
				{methods: []*Func{m}, embeddeds: []Type{x, a}},
				{implicit: true, embeddeds: []Type{union}}, {implicit: true, methods: []*Func{m}},
				{implicit: true, embeddeds: []Type{Typ[Int], Typ[String]}}, {implicit: true}, {embeddeds: []Type{union}},
			}
			value := pool[c.A]
			if c.A >= 2 {
				value.complete = c.B != 0
				if c.C != 0 {
					value.tset = &topTypeSet
				}
			}
			var cachedBefore *_TypeSet
			if value != nil {
				cachedBefore = value.tset
			}
			text := func() (out string) {
				defer func() {
					if v := recover(); v != nil {
						if _, ok := v.(runtime.Error); !ok {
							panic(v)
						}
						out = "panic"
					}
				}()
				return value.String()
			}()
			if c.A >= 2 && (value.complete != (c.B != 0) || value.tset != cachedBefore) {
				t.Fatal("String changed interface readiness or cache")
			}
			got, want = encode(text), encode(texts[c.A])
		}
		if got != want || c.Want != want {
			t.Fatalf("row %d %+v: Go %q, Lean %q, want %q", row, c, got, c.Want, want)
		}
	}
}
