package ring

import (
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"slices"
	"strings"
	"testing"
)

type operationFixture struct {
	nodes []*Ring
	ids   map[*Ring]int
}

func makeOperationFixture(size int, lazy bool) *operationFixture {
	f := &operationFixture{nodes: []*Ring{nil}, ids: map[*Ring]int{nil: 0}}
	if size == 0 {
		return f
	}
	if lazy {
		f.nodes = append(f.nodes, new(Ring))
	} else {
		root := New(size)
		for p := root; ; p = p.next {
			f.nodes = append(f.nodes, p)
			if p.next == root {
				break
			}
		}
	}
	f.index()
	return f
}

func (f *operationFixture) index() {
	for id, node := range f.nodes {
		f.ids[node] = id
		if node != nil {
			node.Value = id
		}
	}
}

func (f *operationFixture) links() [][2]int {
	links := make([][2]int, len(f.nodes))
	for i, node := range f.nodes[1:] {
		links[i+1] = [2]int{f.ids[node.next], f.ids[node.prev]}
	}
	return links
}

func cycle(links [][2]int, start int) []int {
	order := []int{start}
	for n := links[start][0]; n != start && n != 0; n = links[n][0] {
		order = append(order, n)
	}
	return order
}

func connect(links [][2]int, order []int) {
	for i, node := range order {
		links[node] = [2]int{order[(i+1)%len(order)], order[(i+len(order)-1)%len(order)]}
	}
}

func (f *operationFixture) checkGraph(t *testing.T, rows *strings.Builder, kind, r, arg int) {
	t.Helper()
	before := f.links()
	wanted := slices.Clone(before)
	returned, panicked := 0, false
	if kind == 0 || arg > 0 {
		if r == 0 {
			panicked = true
		} else {
			receiver := cycle(before, r)
			connect(wanted, receiver)
			returned = wanted[r][0]
			if kind == 1 {
				remove := arg % len(receiver)
				if remove != 0 {
					connect(wanted, receiver[1:remove+1])
					retained := append([]int{r}, receiver[remove+1:]...)
					connect(wanted, retained)
				}
			} else if arg != 0 {
				position := slices.Index(receiver, arg)
				second := cycle(before, arg)
				switch {
				case position == 0:
					connect(wanted, receiver[:1])
					connect(wanted, receiver[1:])
				case position > 0:
					connect(wanted, receiver[1:position])
					retained := append([]int{r}, receiver[position:]...)
					connect(wanted, retained)
				default:
					connect(wanted, append(append([]int{r}, second...), receiver[1:]...))
				}
			}
		}
	}
	var actual *Ring
	var actualPanic bool
	func() {
		defer func() { actualPanic = recover() != nil }()
		if kind == 0 {
			actual = f.nodes[r].Link(f.nodes[arg])
		} else {
			actual = f.nodes[r].Unlink(arg)
		}
	}()
	after := f.links()
	if actualPanic != panicked || f.ids[actual] != returned || !slices.Equal(after, wanted) {
		t.Fatalf("kind %d receiver %d argument %d before %v: got node %d panic %t links %v, want node %d panic %t links %v",
			kind, r, arg, before, f.ids[actual], actualPanic, after, returned, panicked, wanted)
	}
	for i, node := range f.nodes[1:] {
		if node.Value != i+1 {
			t.Fatalf("node %d payload changed to %v", i+1, node.Value)
		}
	}
	fmt.Fprintf(rows, "%d %d %d", kind, r, arg)
	for _, pair := range before[1:] {
		fmt.Fprintf(rows, " %d %d", pair[0], pair[1])
	}
	if panicked {
		fmt.Fprintln(rows, "|panic")
		return
	}
	fmt.Fprintf(rows, "|%d", returned)
	for _, pair := range after[1:] {
		fmt.Fprintf(rows, " %d %d", pair[0], pair[1])
	}
	fmt.Fprintln(rows)
}

func checkDo(t *testing.T, rows *strings.Builder, size, offset, stop int, lazy bool, random *rand.Rand) {
	t.Helper()
	f := makeOperationFixture(size, lazy)
	var r *Ring
	if size != 0 {
		r = f.nodes[offset+1]
	}
	before := f.links()
	order := make([]int, 0, size)
	for i := range size {
		value := i
		if random != nil {
			value = int(random.Uint64())
		}
		f.nodes[(i+offset)%size+1].Value = value
		order = append(order, value)
	}
	var calls []int
	marker := new(int)
	var panicked bool
	func() {
		defer func() {
			if failure := recover(); failure != nil {
				if failure != marker {
					t.Fatalf("unexpected panic in Do: %v", failure)
				}
				panicked = true
			}
		}()
		r.Do(func(value any) {
			calls = append(calls, value.(int))
			if len(calls)-1 == stop {
				panic(marker)
			}
		})
	}()
	initialized := lazy && r.next == r && r.prev == r
	wantedInit := lazy && stop != 0
	wantCalls := order[:min(len(order), stop+1)]
	if panicked != (stop < size) || initialized != wantedInit || !slices.Equal(calls, wantCalls) ||
		(!wantedInit && !slices.Equal(f.links(), before)) {
		t.Fatalf("Do(size %d, offset %d, stop %d, lazy %t): calls %v panic %t initialized %t",
			size, offset, stop, lazy, calls, panicked, initialized)
	}
	fmt.Fprintf(rows, "2 %d %d", map[bool]int{false: 0, true: 1}[lazy], stop)
	for _, value := range order {
		fmt.Fprintf(rows, " %d", value)
	}
	fmt.Fprintf(rows, "|%t %t", panicked, initialized)
	for _, value := range calls {
		fmt.Fprintf(rows, " %d", value)
	}
	fmt.Fprintln(rows)
}

func TestGoLeanRingOperations(t *testing.T) {
	var rows strings.Builder
	link := func(size, other, r, s int, lazy, otherLazy bool) {
		f := makeOperationFixture(size, lazy)
		if other != 0 {
			right := makeOperationFixture(other, otherLazy)
			f.nodes = append(f.nodes, right.nodes[1:]...)
			f.index()
		}
		f.checkGraph(t, &rows, 0, r, s)
	}
	unlink := func(size, r, count int, lazy bool) {
		makeOperationFixture(size, lazy).checkGraph(t, &rows, 1, r, count)
	}
	link(0, 1, 0, 1, false, false)
	link(1, 0, 1, 0, true, false)
	link(1, 0, 1, 1, true, false)
	link(1, 1, 1, 2, true, true)
	link(3, 0, 2, 2, false, false)
	link(3, 0, 2, 3, false, false)
	link(3, 0, 2, 1, false, false)
	link(3, 2, 2, 5, false, false)

	unlink(0, 0, 0, false)
	unlink(0, 0, 1, false)
	unlink(1, 1, math.MaxInt, true)
	unlink(1, 1, math.MinInt, true)
	unlink(1, 1, 1, false)
	unlink(3, 1, 1, false)
	unlink(3, 2, 2, false)
	unlink(3, 3, 3, false)

	checkDo(t, &rows, 0, 0, 0, false, nil)
	checkDo(t, &rows, 1, 0, 0, true, nil)
	checkDo(t, &rows, 1, 0, 1, true, nil)
	checkDo(t, &rows, 1, 0, 1, false, nil)
	checkDo(t, &rows, 4, 2, 0, false, nil)
	checkDo(t, &rows, 4, 2, 1, false, nil)
	checkDo(t, &rows, 4, 2, 3, false, nil)
	checkDo(t, &rows, 4, 2, 4, false, nil)

	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 17_000 {
			n := 1 + random.IntN(10)
			r := 1 + random.IntN(n)
			switch random.IntN(3) {
			case 0:
				link(n, 0, r, 0, n == 1 && random.IntN(2) == 0, false)
			case 1:
				link(n, 0, r, 1+random.IntN(n), n == 1 && random.IntN(2) == 0, false)
			case 2:
				m := 1 + random.IntN(10)
				link(n, m, r, n+1+random.IntN(m), n == 1 && random.IntN(2) == 0,
					m == 1 && random.IntN(2) == 0)
			}
			unlink(n, r, random.IntN(8*n+1)-2*n, n == 1 && random.IntN(2) == 0)
			checkDo(t, &rows, n, r-1, random.IntN(n+2), n == 1 && random.IntN(2) == 0, random)
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_RING_OPERATIONS_ROWS"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
