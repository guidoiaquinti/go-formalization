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

func runMovement(l *List, mode int, element, anchor *Element) (value int, panicked bool) {
	defer func() { panicked = recover() != nil }()
	switch mode {
	case 0:
		l.move(element, anchor)
	case 1:
		l.MoveToFront(element)
	case 2:
		l.MoveToBack(element)
	case 3:
		l.MoveBefore(element, anchor)
	case 4:
		l.MoveAfter(element, anchor)
	case 5:
		l.remove(element)
	default:
		value = l.Remove(element).(int)
	}
	return value, false
}

func checkMovement(t *testing.T, rows *strings.Builder, mode, e, at int, values []int) {
	t.Helper()
	var list, foreign List
	list.len = len(values)
	nodes := []*Element{nil, &list.root}
	for _, v := range values {
		nodes = append(nodes, &Element{list: &list, Value: v})
	}
	order := make([]int, len(nodes)-1)
	for i, node := range nodes[1:] {
		node.prev = nodes[(i+len(order)-1)%len(order)+1]
		node.next = nodes[(i+1)%len(order)+1]
		order[i] = i + 1
	}
	detached := len(nodes)
	nodes = append(nodes, &Element{Value: -17}, &Element{list: &foreign, Value: -19})
	owned := func(id int) bool { return 1 < id && id < detached }
	ownedElement := owned(e)
	panicExpected := e == 0 || (mode == 3 || mode == 4) && ownedElement && at == 0
	wantValue := 0
	removed := false
	if !panicExpected {
		if mode == 6 {
			wantValue = nodes[e].Value.(int)
		}
		if ownedElement {
			index := slices.Index(order, e)
			without := slices.Delete(slices.Clone(order), index, index+1)
			switch mode {
			case 0:
				if at != e {
					order = slices.Insert(without, slices.Index(without, at)+1, e)
				}
			case 1:
				order = slices.Insert(without, 1, e)
			case 2:
				order = append(without, e)
			case 3, 4:
				if owned(at) && e != at {
					offset := slices.Index(without, at)
					if mode == 4 {
						offset++
					}
					order = slices.Insert(without, offset, e)
				}
			default:
				order = without
				removed = true
			}
		}
	}

	value, panicked := runMovement(&list, mode, nodes[e], nodes[at])
	fmt.Fprintf(rows, "%d %d %d", mode, e, at)
	for _, v := range values {
		fmt.Fprintf(rows, " %d", v)
	}
	if panicked != panicExpected || !panicked && value != wantValue {
		t.Fatalf("mode=%d e=%d at=%d payloads=%v: value=%d panic=%t, want %d %t", mode, e, at, values,
			value, panicked, wantValue, panicExpected)
	}
	if list.len != len(order)-1 {
		t.Fatalf("mode=%d: length=%d want %d", mode, list.len, len(order)-1)
	}
	ids := make(map[*Element]int, len(nodes))
	for i, n := range nodes {
		ids[n] = i
	}
	var observation strings.Builder
	fmt.Fprintf(&observation, "%d %d", value, list.len)
	for id, node := range nodes[1:] {
		id++
		wantPrev, wantNext := 0, 0
		if i := slices.Index(order, id); i >= 0 {
			wantPrev = order[(i+len(order)-1)%len(order)]
			wantNext = order[(i+1)%len(order)]
		}
		var wantOwner *List
		var wantPayload any
		switch {
		case owned(id):
			wantPayload = values[id-2]
			if !removed || id != e {
				wantOwner = &list
			}
		case id == detached:
			wantPayload = -17
		case id == detached+1:
			wantPayload, wantOwner = -19, &foreign
		}
		if node.prev != nodes[wantPrev] || node.next != nodes[wantNext] ||
			node.list != wantOwner || node.Value != wantPayload {
			t.Fatalf("mode=%d e=%d at=%d payloads=%v: wrong links, owner, or payload at %d", mode, e, at, values, id)
		}
		owner := 0
		if node.list == &list {
			owner = 1
		} else if node.list == &foreign {
			owner = 2
		}
		payload, _ := node.Value.(int)
		fmt.Fprintf(&observation, " %d,%d,%d,%d", ids[node.prev], ids[node.next], owner, payload)
	}
	if panicked {
		fmt.Fprintln(rows, "|panic")
	} else {
		fmt.Fprintf(rows, "|%s\n", observation.String())
	}
}

func TestGoLeanListMovement(t *testing.T) {
	var rows strings.Builder
	for mode := range 7 {
		for _, b := range []struct {
			e, at  int
			values []int
		}{
			{2, 1, []int{math.MinInt}},
			{2, 2, []int{math.MaxInt}},
			{2, 3, []int{1, 1, 2}},
			{3, 2, []int{1, 1, 2}},
			{4, 1, []int{1, 1, 2}},
			{3, 4, []int{1, 1, 2}},
			{0, 0, []int{1}},
			{2, 0, []int{1}},
			{3, 0, []int{1}},
			{2, 4, []int{1}},
		} {
			e, at := b.e, b.at
			if mode == 0 || mode == 5 {
				if e < 2 || e > len(b.values)+1 {
					e = 2
				}
				if at < 1 || at > len(b.values)+1 {
					at = 1
				}
			}
			checkMovement(t, &rows, mode, e, at, b.values)
		}
		for _, seed := range []uint64{17, 103, 2027} {
			random := rand.New(rand.NewPCG(seed, uint64(mode)))
			for range 17_000 {
				n := random.IntN(9)
				if n == 0 && (mode == 0 || mode == 5) {
					n = 1
				}
				values := make([]int, n)
				for i := range values {
					values[i] = int(random.Uint64())
				}
				e, at := random.IntN(n+3)+1, random.IntN(n+3)+1
				if e == 1 {
					e = 0
				}
				if at == 1 {
					at = 0
				}
				if mode == 0 || mode == 5 {
					e, at = random.IntN(n)+2, random.IntN(n+1)+1
				}
				checkMovement(t, &rows, mode, e, at, values)
			}
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_LIST_MOVE_ROWS"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
