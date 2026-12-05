package types

import (
	"bufio"
	"fmt"
	"os"
	"runtime"
	"strconv"
	"testing"
)

func TestGoLeanTypesIfacePairIdentical(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_TYPES_IFACE_PAIR_IDENTICAL"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows := bufio.NewWriter(f)
	iface := func(name string) *Interface {
		signature := NewSignatureType(nil, nil, nil, nil, NewTuple(NewParam(1, nil, "", Typ[Int])), false)
		method := NewFunc(2, nil, name, signature)
		return NewInterfaceType([]*Func{method}, nil).Complete()
	}
	a, b, c := iface("Match"), iface("Match"), iface("Other")
	if a == b || !Identical(a, b) || Identical(a, c) {
		t.Fatal("wanted distinct structural equivalents plus a different interface")
	}
	references := []*Interface{nil, a, b, c, NewInterfaceType(nil, nil).Complete()}
	prevA := &ifacePair{x: a, y: b}
	prevB := &ifacePair{x: c, y: a, prev: prevA}
	previous := []*ifacePair{nil, prevA, prevB}
	type profile struct {
		pair       *ifacePair
		x, y, prev int
	}
	fixtures := []profile{{nil, -1, 0, -1}}
	for x, left := range references {
		for y, right := range references {
			for id, prev := range previous {
				fixtures = append(fixtures, profile{&ifacePair{x: left, y: right, prev: prev}, x, y, id - 1})
			}
		}
	}
	for _, left := range fixtures {
		for _, right := range fixtures {
			var result bool
			var raised any
			func() {
				defer func() { raised = recover() }()
				result = left.pair.identical(right.pair)
			}()
			var outcome string
			if left.pair == nil || right.pair == nil {
				if _, ok := raised.(runtime.Error); !ok {
					t.Fatalf("nil pair: wanted RuntimeError, got %T %v", raised, raised)
				}
				outcome = "panic"
			} else {
				// Canonicalize independent fixture references to an unordered pair,
				// preserving repetitions. No structural type comparison participates.
				want := min(left.x, left.y) == min(right.x, right.y) && max(left.x, left.y) == max(right.x, right.y)
				if raised != nil || result != want {
					t.Fatalf("pair (%d,%d) vs (%d,%d): got %t panic %v, want %t", left.x, left.y, right.x, right.y, result, raised, want)
				}
				outcome = strconv.FormatBool(result)
			}
			fmt.Fprintf(rows, "%d %d %d %d %d %d|%s\n", left.x, left.y, left.prev, right.x, right.y, right.prev, outcome)
		}
	}
	if err := rows.Flush(); err != nil {
		t.Fatal(err)
	}
}
