package ring

import (
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"strings"
	"testing"
)

func expectRingPanic(t *testing.T, call func()) {
	t.Helper()
	defer func() {
		if recover() == nil {
			t.Error("nil receiver did not panic")
		}
	}()
	call()
}

func TestGoLeanRingConstruction(t *testing.T) {
	var rows strings.Builder
	expectRingPanic(t, func() { (*Ring)(nil).init() })
	fmt.Fprintln(&rows, "0 0 0 0 0|panic")
	for next := range 4 {
		for prev := range 4 {
			for payload := range 2 {
				r := new(Ring)
				nodes := []*Ring{nil, r, new(Ring), new(Ring)}
				r.next, r.prev = nodes[next], nodes[prev]
				if payload == 1 {
					r.Value = nodes[3]
				}
				value := r.Value
				if got := r.init(); got != r || r.next != r || r.prev != r || r.Value != value {
					t.Fatalf("init failed with next=%d prev=%d payload=%d", next, prev, payload)
				}
				fmt.Fprintf(&rows, "0 1 %d %d %d|1 1 1 %d\n", next, prev, payload, payload)
			}
		}
	}

	checkNew := func(n int) []*Ring {
		t.Helper()
		root := New(n)
		if n <= 0 {
			if root != nil {
				t.Fatalf("New(%d) returned a nonnil ring", n)
			}
			return nil
		}
		nodes := make([]*Ring, n)
		seen := make(map[*Ring]bool, n)
		cursor := root
		for i := range nodes {
			if cursor == nil || seen[cursor] || cursor.Value != nil {
				t.Fatalf("New(%d) node %d has invalid identity or Value", n, i)
			}
			nodes[i], seen[cursor] = cursor, true
			cursor = cursor.next
		}
		for i, node := range nodes {
			if node.next != nodes[(i+1)%n] || node.prev != nodes[(i+n-1)%n] {
				t.Fatalf("New(%d) node %d has invalid links", n, i)
			}
		}
		return nodes
	}
	addNew := func(n int) {
		nodes := checkNew(n)
		if nodes == nil {
			fmt.Fprintf(&rows, "1 %d|nil\n", n)
			return
		}
		fmt.Fprintf(&rows, "1 %d|%d true\n", n, len(nodes))
	}
	for _, n := range []int{math.MinInt, -1024, -1, 0, 1, 2, 3, 31, 32, 63, 64, 65, 1024, 4096} {
		addNew(n)
	}
	for _, seed := range []uint64{17, 103, 2027} {
		rng := rand.New(rand.NewPCG(seed, 0))
		for range 17000 {
			addNew(rng.IntN(129) - 32)
		}
	}

	expectRingPanic(t, func() { (*Ring)(nil).Move(0) })
	fmt.Fprintln(&rows, "2 0 0 0 0|panic")
	for _, shift := range []int{math.MinInt, -1, 0, 1, math.MaxInt} {
		r := &Ring{prev: new(Ring), Value: "preserved"}
		if got := r.Move(shift); got != r || r.next != r || r.prev != r || r.Value != "preserved" {
			t.Fatalf("Move(%d) did not initialize unlinked receiver", shift)
		}
		fmt.Fprintf(&rows, "2 1 0 0 %d|0 true\n", shift)
	}
	checkMove := func(nodes []*Ring, pos, shift int) {
		t.Helper()
		r := nodes[pos]
		want := (pos + shift%len(nodes) + len(nodes)) % len(nodes)
		r.Value = r
		if got := r.Move(shift); got != nodes[want] || r.Value != r {
			t.Fatalf("size=%d position=%d shift=%d: incorrect return or Value", len(nodes), pos, shift)
		}
		for i, node := range nodes {
			if node.next != nodes[(i+1)%len(nodes)] || node.prev != nodes[(i+len(nodes)-1)%len(nodes)] {
				t.Fatalf("Move(%d) changed node %d", shift, i)
			}
		}
		fmt.Fprintf(&rows, "2 2 %d %d %d|%d false\n", len(nodes), pos, shift, want)
	}
	for size := 1; size <= 8; size++ {
		nodes := checkNew(size)
		for pos := range nodes {
			for shift := -2 * size; shift <= 2*size; shift++ {
				checkMove(nodes, pos, shift)
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		rng := rand.New(rand.NewPCG(seed, 0))
		for range 17000 {
			size := 1 + rng.IntN(128)
			checkMove(checkNew(size), rng.IntN(size), rng.IntN(1025)-512)
		}
	}

	if err := os.WriteFile(os.Getenv("GOLEAN_RING_CONSTRUCTION_ROWS"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
