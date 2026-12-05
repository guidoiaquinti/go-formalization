package list

import (
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"slices"
	"strings"
	"testing"
)

type copyFixture struct {
	destKind, sourceKind int
	dest, source         []int
}

func makeCopyList(kind int, values []int) *List {
	switch kind {
	case 0:
		return nil
	case 1:
		return new(List)
	default:
		l := New()
		for _, v := range values {
			l.PushBack(v)
		}
		return l
	}
}

func copyNodes(t *testing.T, l *List) ([]*Element, []int) {
	t.Helper()
	if l == nil || l.root.next == nil {
		return nil, nil
	}
	var nodes []*Element
	var values []int
	prev := &l.root
	for e := l.root.next; e != &l.root; e = e.next {
		if e == nil || len(nodes) >= l.len || e.prev != prev || e.list != l {
			t.Fatal("broken reciprocal link, owner, or unexpected cycle")
		}
		nodes = append(nodes, e)
		values = append(values, e.Value.(int))
		prev = e
	}
	if len(nodes) != l.len || l.root.prev != prev {
		t.Fatal("length or tail mismatch")
	}
	return nodes, values
}

func TestGoLeanListCopy(t *testing.T) {
	var rows strings.Builder
	boundaries := []copyFixture{
		{0, 0, nil, nil}, {0, 1, nil, nil}, {0, 2, nil, []int{1}},
		{0, 3, nil, nil}, {1, 0, nil, nil}, {1, 1, nil, nil},
		{1, 2, nil, []int{8, -8}}, {1, 3, nil, nil},
		{2, 0, []int{3, 4}, nil}, {2, 1, []int{3, 4}, nil},
		{2, 2, []int{math.MinInt, math.MaxInt}, []int{8, -8, 8}},
		{2, 3, []int{8}, nil}, {2, 3, []int{-3, 2, -3}, nil},
	}
	for front, call := range []func(*List, *List){(*List).PushBackList, (*List).PushFrontList} {
		run := func(f copyFixture) {
			l := makeCopyList(f.destKind, f.dest)
			other := l
			if f.sourceKind != 3 {
				other = makeCopyList(f.sourceKind, f.source)
			}
			old, _ := copyNodes(t, l)
			sourceNodes, sourceValues := copyNodes(t, other)
			sourceWasZero := other != nil && other.root.next == nil
			wantPanic := l == nil || other == nil
			var panicked bool
			func() {
				defer func() { panicked = recover() != nil }()
				call(l, other)
			}()
			if panicked != wantPanic {
				t.Fatalf("front=%d fixture=%+v: panic=%v want %v", front, f, panicked, wantPanic)
			}
			fmt.Fprintf(&rows, "%d %d %d %d", front, f.destKind, f.sourceKind, len(f.dest))
			for _, value := range f.dest {
				fmt.Fprintf(&rows, " %d", value)
			}
			for _, value := range f.source {
				fmt.Fprintf(&rows, " %d", value)
			}
			identities := make(map[*Element]string, len(old)+len(sourceNodes))
			for i, e := range old {
				identities[e] = fmt.Sprintf("old%d", i)
			}
			sourceOut := "nil"
			switch {
			case f.sourceKind == 3:
				sourceOut = "alias"
			case other != nil:
				for i, e := range sourceNodes {
					identities[e] = fmt.Sprintf("old%d", len(old)+i)
				}
				nodes, values := copyNodes(t, other)
				if !slices.Equal(nodes, sourceNodes) || !slices.Equal(values, sourceValues) ||
					sourceWasZero != (other.root.next == nil) {
					t.Fatalf("front=%d fixture=%+v: source changed", front, f)
				}
				var observed strings.Builder
				if other.root.next == nil {
					observed.WriteString("zero")
				} else {
					observed.WriteString("initialized")
				}
				for i, node := range nodes {
					fmt.Fprintf(&observed, " %s:%d", identities[node], values[i])
				}
				sourceOut = observed.String()
			}
			if l == nil {
				fmt.Fprintf(&rows, "|panic nil / %s\n", sourceOut)
				return
			}
			if l.root.next == nil || l.root.prev == nil {
				t.Fatalf("front=%d fixture=%+v: receiver failed to initialize", front, f)
			}
			want := slices.Concat(f.dest, sourceValues)
			if front != 0 {
				want = slices.Concat(sourceValues, f.dest)
			}
			nodes, got := copyNodes(t, l)
			if !slices.Equal(got, want) {
				t.Fatalf("front=%d fixture=%+v: got %v want %v", front, f, got, want)
			}
			copies, retained := nodes[len(old):], nodes[:len(old)]
			if front != 0 {
				copies, retained = nodes[:len(sourceValues)], nodes[len(sourceValues):]
			}
			if !slices.Equal(retained, old) {
				t.Fatalf("front=%d fixture=%+v: original identity order changed", front, f)
			}
			for i, e := range copies {
				if _, exists := identities[e]; exists {
					t.Fatalf("front=%d fixture=%+v: copied node reused an identity", front, f)
				}
				identities[e] = fmt.Sprintf("new%d", i)
			}
			status := "ok"
			if panicked {
				status = "panic"
			}
			fmt.Fprintf(&rows, "|%s initialized", status)
			for i, e := range nodes {
				fmt.Fprintf(&rows, " %s:%d", identities[e], got[i])
			}
			fmt.Fprintf(&rows, " / %s\n", sourceOut)
		}
		for _, f := range boundaries {
			run(f)
		}
		for _, seed := range []uint64{17, 103, 2027} {
			rng := rand.New(rand.NewPCG(seed, uint64(front)))
			values := func() []int {
				list := make([]int, rng.IntN(10))
				for i := range list {
					list[i] = int(rng.Uint64())
				}
				return list
			}
			for range 17_000 {
				f := copyFixture{destKind: rng.IntN(3), sourceKind: rng.IntN(4)}
				if f.destKind == 2 {
					f.dest = values()
				}
				if f.sourceKind == 2 {
					f.source = values()
				}
				run(f)
			}
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_LIST_COPY_ROWS"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
