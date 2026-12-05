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

func insertionPanics(f func() *Element) (out *Element, panicked bool) {
	defer func() { panicked = recover() != nil }()
	return f(), false
}

func checkInsertion(t *testing.T, rows *strings.Builder, mode, initialized, index, value int, values []int) {
	t.Helper()
	var l, foreign List
	if initialized < 0 {
		var absent *List
		_, panicked := insertionPanics(func() *Element { return absent.PushFront(value) })
		if !panicked {
			t.Fatal("PushFront on a nil receiver did not panic")
		}
		fmt.Fprintf(rows, "%d %d %d %d|panic\n", mode, initialized, index, value)
		return
	}
	ids := map[*Element]int{nil: 0, &l.root: 1}
	order := make([]*Element, 1, len(values)+2)
	order[0] = &l.root
	for i, v := range values {
		e := &Element{list: &l, Value: v}
		order = append(order, e)
		ids[e] = i + 2
	}
	if initialized == 1 {
		l.len = len(values)
		for i, e := range order {
			e.prev = order[(i+len(order)-1)%len(order)]
			e.next = order[(i+1)%len(order)]
		}
	}

	fresh := &Element{prev: &l.root, next: &l.root, list: &foreign, Value: value}
	var got *Element
	var panicked bool
	position := index + 1
	switch mode {
	case 0:
		got = l.insert(fresh, order[index])
		if got != fresh {
			t.Fatal("insert did not return the supplied element")
		}
	case 1:
		got = l.insertValue(value, order[index])
	case 2:
		got = l.PushFront(value)
		position = 1
	case 3, 4:
		var mark *Element
		switch index {
		case -1:
		case -2:
			mark = &Element{list: &foreign}
		case -3:
			mark = new(Element)
		default:
			mark = order[index]
		}
		method := (*List).InsertAfter
		if mode == 3 {
			method = (*List).InsertBefore
			position = index
		}
		got, panicked = insertionPanics(func() *Element { return method(&l, value, mark) })
		if index < -1 && (mark.next != nil || mark.prev != nil || mark.Value != nil ||
			(index == -2 && mark.list != &foreign) || (index == -3 && mark.list != nil)) {
			t.Fatal("unowned mark changed")
		}
	}

	fmt.Fprintf(rows, "%d %d %d %d", mode, initialized, index, value)
	for _, v := range values {
		fmt.Fprintf(rows, " %d", v)
	}
	if mode >= 3 && index == -1 {
		if !panicked {
			t.Fatal("nil mark did not panic")
		}
		fmt.Fprintln(rows, "|panic")
	} else if panicked {
		t.Fatal("unexpected insertion panic")
	}
	wantInsert := mode <= 2 || index >= 0
	if wantInsert {
		if _, found := ids[got]; found || got.Value != value {
			t.Fatalf("mode %d: result must be a new list member with value %d", mode, value)
		}
		ids[got] = len(values) + 2
		order = slices.Insert(order, position, got)
	} else if got != nil {
		t.Fatal("insertion at a nonmember returned an element")
	}
	if l.len != len(order)-1 {
		t.Fatalf("wrong length %d, want %d", l.len, len(order)-1)
	}
	if !panicked {
		fmt.Fprintf(rows, "|%d %d", ids[got], l.len)
	}
	byID := make([]*Element, len(order)+1)
	for i, e := range order {
		wantPrev, wantNext := order[(i+len(order)-1)%len(order)], order[(i+1)%len(order)]
		if initialized == 0 && !wantInsert {
			wantPrev, wantNext = nil, nil
		}
		if e.prev != wantPrev || e.next != wantNext {
			t.Fatalf("mode %d mark %d: wrong link for identity %d", mode, index, ids[e])
		}
		id := ids[e]
		byID[id] = e
		switch {
		case id == 1:
			if e.list != nil || e.Value != nil {
				t.Fatal("sentinel owner or value changed")
			}
		case id <= len(values)+1:
			if e.list != &l || e.Value != values[id-2] {
				t.Fatalf("existing element %d owner or value changed", id)
			}
		case e.list != &l:
			t.Fatal("inserted element has the wrong owner")
		}
	}
	if !panicked {
		for _, e := range byID[1:] {
			value, _ := e.Value.(int)
			owner := 0
			if e.list == &l {
				owner = 1
			}
			fmt.Fprintf(rows, " %d,%d,%d,%d", ids[e.prev], ids[e.next], owner, value)
		}
		fmt.Fprintln(rows)
	}
}

func TestGoLeanListInsertion(t *testing.T) {
	var rows strings.Builder
	boundary := []struct {
		index  int
		value  int
		values []int
	}{
		{0, math.MaxInt, nil},
		{0, math.MinInt, []int{3}},
		{1, 3, []int{3}},
		{0, 0, []int{1, 2, 1}},
		{1, -1, []int{1, 2, 1}},
		{2, 1, []int{1, 2, 1}},
		{3, 0, []int{1, 2, 1}},
		{0, 1, []int{0, 0}},
		{1, 0, []int{0, 0}},
		{2, 0, []int{0, 0}},
	}
	for mode := range 5 {
		for i, b := range boundary {
			index, initialized := b.index, 1
			switch mode {
			case 2:
				if i == 0 {
					checkInsertion(t, &rows, mode, -1, 0, b.value, nil)
					continue
				}
				if i == 1 {
					checkInsertion(t, &rows, mode, 0, 0, b.value, nil)
					continue
				}
			case 3, 4:
				if i < 3 {
					index = -i - 1
					if i == 0 {
						initialized = 0
					}
				} else if index == 0 {
					index = 1
				}
			}
			checkInsertion(t, &rows, mode, initialized, index, b.value, b.values)
		}
		for _, seed := range []uint64{17, 103, 2027} {
			rng := rand.New(rand.NewPCG(seed, 0))
			for range 17000 {
				values := make([]int, rng.IntN(9))
				for i := range values {
					values[i] = int(rng.Uint64())
				}
				index, initialized := rng.IntN(len(values)+1), 1
				if mode == 2 && len(values) == 0 {
					initialized = rng.IntN(2)
				}
				if mode >= 3 {
					choices := len(values) + 3
					pick := rng.IntN(choices)
					if pick < 3 {
						index = -pick - 1
					} else {
						index = pick - 2
					}
					if len(values) == 0 {
						initialized = rng.IntN(2)
					}
				}
				checkInsertion(t, &rows, mode, initialized, index, int(rng.Uint64()), values)
			}
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_LIST_INSERT_ROWS"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
