package types

import (
	"bufio"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanTypesSubsterTuple(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_TYPES_SUBSTER_TUPLE"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows := bufio.NewWriter(f)
	bound := NewInterfaceType(nil, nil).Complete()
	p := NewTypeParam(NewTypeName(1, nil, "P", nil), bound)
	q := NewTypeParam(NewTypeName(2, nil, "Q", nil), bound)
	pkg := NewPackage("probe/subster-tuple", "probe")
	pVar := NewParam(3, pkg, "p", p)
	iVar := NewParam(4, pkg, "int", Typ[Int])
	root := NewParam(5, pkg, "root", p)
	instance := *root
	instance.typ = q
	instance.origin = root
	invalid := NewParam(6, pkg, "invalid", nil)
	targets := substMap{p: q, q: Typ[String]}
	identities := map[*Var]int{nil: 0}
	identity := func(v *Var) int {
		if num, ok := identities[v]; ok {
			return num
		}
		num := len(identities)
		identities[v] = num
		return num
	}
	add := func(tuple *Tuple, mapping substMap, expected []Type, panicAt int) {
		t.Helper()
		subst := subster{smap: mapping, ctxt: NewContext()}
		var input []*Var
		if tuple != nil {
			input = tuple.vars
		}
		snapshot := slices.Clone(input)
		before := make([]Var, len(input))
		for i, v := range input {
			if v != nil {
				before[i] = *v
			}
		}
		var got *Tuple
		var raised any
		func() {
			defer func() { raised = recover() }()
			got = subst.tuple(tuple)
		}()
		if !slices.Equal(input, snapshot) {
			t.Fatal("input tuple elements changed")
		}
		for i, v := range input {
			if v != nil && *v != before[i] {
				t.Fatalf("input var %d changed", i)
			}
		}
		if tuple == nil {
			if got != nil || raised != nil {
				t.Fatalf("nil tuple returned %v, panic %v", got, raised)
			}
			fmt.Fprintln(rows, "-1 0 -1|nil")
			return
		}
		fmt.Fprintf(rows, "1 %d", len(input))
		for _, v := range input {
			fmt.Fprintf(rows, " %d", identity(v))
		}
		if panicAt >= 0 {
			if raised != "nil typ" || got != nil {
				t.Fatalf("nil type returned %v, panic %v", got, raised)
			}
			for i := range panicAt {
				code := 0
				if input[i] != nil && input[i].typ != expected[i] {
					code = len(identities) + i + 1
				}
				fmt.Fprintf(rows, " %d", code)
			}
			fmt.Fprintln(rows, " -1|nil typ")
			return
		}
		if raised != nil || got == nil || len(got.vars) != len(input) {
			t.Fatalf("unexpected result tuple or panic %v", raised)
		}
		allocated := false
		outputs := make([]string, len(input))
		used := map[*Var]bool{}
		for i, source := range input {
			actual := got.vars[i]
			if source == nil || source.typ == expected[i] {
				if actual != source {
					t.Fatalf("entry %d: unchanged variable not reused", i)
				}
				fmt.Fprint(rows, " 0")
			} else {
				allocated = true
				want := before[i]
				want.typ = expected[i]
				if want.origin == nil {
					want.origin = source
				}
				if actual == nil || slices.Contains(snapshot, actual) || used[actual] || *actual != want {
					t.Fatalf("entry %d: wrong replacement var identity or metadata", i)
				}
				fmt.Fprintf(rows, " %d", identity(actual))
				used[actual] = true
			}
			outputs[i] = strconv.Itoa(identity(actual))
		}
		if allocated {
			if got == tuple || &got.vars[0] == &tuple.vars[0] {
				t.Fatal("changed tuple aliases input")
			}
			got.vars[0] = nil
			if !slices.Equal(input, snapshot) {
				t.Fatal("output write mutated input")
			}
			fmt.Fprintf(rows, "|new:%s\n", strings.Join(outputs, ","))
		} else {
			if got != tuple {
				t.Fatal("unchanged tuple not reused")
			}
			fmt.Fprintf(rows, "|kept:%s\n", strings.Join(outputs, ","))
		}
	}
	add(nil, targets, nil, -1)
	add(&Tuple{}, nil, nil, -1)
	add(&Tuple{vars: make([]*Var, 0, 4)}, targets, nil, -1)
	for length := 1; length <= 5; length++ {
		for mask := range 1 << length {
			input := make([]*Var, length)
			expected := make([]Type, length)
			for k := range input {
				if mask&(1<<k) == 0 {
					input[k], expected[k] = iVar, Typ[Int]
				} else if k%2 == 0 {
					input[k], expected[k] = pVar, q
				} else {
					input[k], expected[k] = &instance, Typ[String]
				}
			}
			add(NewTuple(input...), targets, expected, -1)
		}
		for panicAt := range length {
			input := make([]*Var, length)
			expected := make([]Type, length)
			for k := range input {
				input[k], expected[k] = pVar, q
			}
			input[panicAt] = invalid
			add(NewTuple(input...), targets, expected, panicAt)
		}
	}
	add(NewTuple(nil, pVar, nil, pVar), targets, []Type{nil, q, nil, q}, -1)
	add(NewTuple(pVar, &instance), substMap{p: p, q: nil}, []Type{p, q}, -1)
	if err := rows.Flush(); err != nil {
		t.Fatal(err)
	}
}
