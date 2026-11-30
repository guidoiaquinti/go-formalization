package types

import (
	"encoding/gob"
	"fmt"
	"go/token"
	"io"
	"os"
	"runtime"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanInterfaceMethods(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_INTERFACE_METHODS"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	count := 952
	if override := os.Getenv("GOLEAN_INTERFACE_METHODS_COUNT"); override != "" {
		count, err = strconv.Atoi(override)
		if err != nil || count <= 0 {
			t.Fatalf("invalid replay count %q", override)
		}
	}
	dec := gob.NewDecoder(f)
	newMethod := func(name string) *Func {
		return NewFunc(0, nil, name, NewSignatureType(nil, nil, nil, nil, nil, false))
	}
	for row := 0; ; row++ {
		var c struct {
			Op, Kind, Full, Cached, Checker, Index, Stop int
			Want                                         string
		}
		if err := dec.Decode(&c); err != nil {
			if err == io.EOF && row == count {
				t.Logf("%d pinned interface method and state cases", row)
				return
			}
			t.Fatalf("row %d: %v", row, err)
		}
		a, m, z := newMethod("A"), newMethod("M"), newMethod("Z")
		embeddedMethods := NewInterfaceType([]*Func{a}, nil)
		var target *Interface
		owners := map[*Func]string{a: "1", m: "2", z: "3"}
		switch c.Kind {
		case 0:
			target = &Interface{}
		case 1:
			target = NewInterfaceType([]*Func{z, m}, []Type{embeddedMethods})
		case 2:
			target = NewInterfaceType(nil, []Type{Universe.Lookup("comparable").Type()})
		case 3:
			target = NewInterfaceType(nil, []Type{Typ[Int]})
		case 4:
			target = NewInterfaceType(nil, []Type{NewSlice(Typ[Int])})
		case 5:
			target = NewInterfaceType(nil, []Type{Typ[Int], Typ[String]})
		case 6:
			target = NewInterfaceType([]*Func{z, m}, []Type{embeddedMethods, Typ[Int]})
		}
		if c.Cached != 0 {
			target.Complete()
		}
		cacheBefore := target.tset
		target.complete = c.Full != 0
		if c.Checker != 0 {
			target.check = &Checker{conf: &Config{}}
			target.embedPos = &[]token.Pos{1, 2}
		}
		if (cacheBefore != nil) != (c.Cached != 0) {
			t.Fatal("invalid cache fixture")
		}
		active := c.Full != 0 || c.Cached != 0 || c.Op == 1
		methods := []string(nil)
		if active && (c.Kind == 1 || c.Kind == 6) {
			methods = []string{"1", "2", "3"}
		}
		collectionAll := !active || c.Kind == 0
		methodSet := collectionAll || c.Kind == 1
		comparable := active && (c.Kind == 2 || c.Kind == 3 || c.Kind == 6)
		probeMethod := func(index int) (out string) {
			defer func() {
				if v := recover(); v != nil {
					if _, ok := v.(runtime.Error); !ok {
						panic(v)
					}
					out = "panic"
				}
			}()
			out, ok := owners[target.Method(index)]
			if !ok {
				t.Fatal("Method changed exact *Func identity")
			}
			return out
		}
		var actual, expected string
		switch c.Op {
		case 0:
			value := target.typeSet()
			if value == &topTypeSet && target.tset == nil {
				actual = "0"
			} else if value == target.tset && value != nil {
				actual = strconv.Itoa(c.Kind + 1)
			}
			expected = "0"
			if active {
				expected = strconv.Itoa(c.Kind + 1)
			}
		case 1:
			if target.Complete() == target {
				actual = "self"
			}
			expected = "self"
		case 2:
			target.cleanup()
			actual, expected = "ok", "ok"
		case 3:
			actual, expected = strconv.Itoa(target.NumMethods()), strconv.Itoa(len(methods))
		case 4:
			actual = probeMethod(c.Index)
			expected = "panic"
			if c.Index >= 0 && c.Index < len(methods) {
				expected = methods[c.Index]
			}
		case 5:
			var observed []string
			sequence := target.Methods()
			if target.tset != cacheBefore {
				t.Fatal("constructing Methods iterator populated or changed the cache")
			}
			for fn := range sequence {
				id, ok := owners[fn]
				if !ok {
					t.Fatal("Methods changed exact *Func identity")
				}
				observed = append(observed, id)
				if len(observed) > c.Stop {
					break
				}
			}
			actual, expected = strings.Join(observed, ","), strings.Join(methods[:min(len(methods), c.Stop+1)], ",")
		case 6:
			actual, expected = strconv.FormatBool(target.Empty()), strconv.FormatBool(collectionAll)
		case 7:
			actual, expected = strconv.FormatBool(target.IsMethodSet()), strconv.FormatBool(methodSet)
		case 8:
			actual, expected = strconv.FormatBool(target.IsComparable()), strconv.FormatBool(comparable)
		}
		actualCache, expectedCache := 0, 0
		if target.tset != nil {
			actualCache = c.Kind + 1
		}
		if active {
			expectedCache = c.Kind + 1
		}
		if cacheBefore != nil && cacheBefore != target.tset {
			t.Fatal("typeSet replaced a precomputed cache")
		}
		present := c.Checker != 0 && c.Op != 2
		got := fmt.Sprintf("%s|%t|%d|%t|%t", actual, target.complete, actualCache, target.check != nil, target.embedPos != nil)
		want := fmt.Sprintf("%s|%t|%d|%t|%t", expected, c.Full != 0 || c.Op == 1, expectedCache, present, present)
		if got != want || c.Want != want {
			t.Fatalf("row %d %+v: Go %q, Lean %q, want %q", row, c, got, c.Want, want)
		}
	}
}
