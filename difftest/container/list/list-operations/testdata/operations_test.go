package list

import (
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"strings"
	"testing"
)

func listCatchPanic(action func()) (panicked bool) {
	defer func() { panicked = recover() != nil }()
	action()
	return false
}

func goLeanListAppend(t *testing.T, rows *strings.Builder, initialized bool, entries []int, value int) {
	t.Helper()
	var l List
	if initialized {
		l.Init()
	}
	old := make([]*Element, len(entries))
	for i := len(entries) - 1; i >= 0; i-- {
		old[i] = l.PushFront(entries[i])
	}

	fmt.Fprintf(rows, "back %d %d", boolToken(initialized), value)
	for _, entry := range entries {
		fmt.Fprintf(rows, " %d", entry)
	}

	e := l.PushBack(value)
	if e == nil || e == &l.root || e.Value != value || l.len != len(old)+1 {
		t.Fatalf("appended element or length incorrect for %v then %d", entries, value)
	}
	fmt.Fprintf(rows, "|%d", e.Value)
	want := append(old, e)
	prev, node := &l.root, l.root.next
	for i, expected := range want {
		if node != expected || node == nil || node.prev != prev || node.list != &l {
			t.Fatalf("wrong element identity, backlink or owner at index %d", i)
		}
		if i < len(entries) && node.Value != entries[i] {
			t.Fatalf("old value changed at index %d", i)
		}
		fmt.Fprintf(rows, ",%d", node.Value)
		prev, node = node, node.next
	}
	if node != &l.root || l.root.prev != e {
		t.Fatal("sentinel backlinks or chosen tail are incorrect")
	}
	rows.WriteByte('\n')
}

func boolToken(value bool) int {
	if value {
		return 1
	}
	return 0
}

func TestGoLeanListOperations(t *testing.T) {
	var rows strings.Builder
	var absent *List
	var absentElement *Element
	for _, test := range []struct {
		row    string
		action func()
	}{
		{"len-nil", func() { absent.Len() }},
		{"next-nil", func() { absentElement.Next() }},
		{"back-nil", func() { absent.PushBack(0) }},
	} {
		if !listCatchPanic(test.action) {
			t.Fatalf("%s: expected panic", test.row)
		}
		fmt.Fprintf(&rows, "%s|panic\n", test.row)
	}

	length := func(value int) {
		l := &List{len: value}
		if got := l.Len(); got != value {
			t.Fatalf("Len() = %d, want stored length %d", got, value)
		}
		fmt.Fprintf(&rows, "len %d|%d\n", value, l.Len())
	}
	for _, n := range []int{math.MinInt, math.MaxInt, -1, 0, 1, 16} {
		length(n)
	}

	l1, l2 := new(List), new(List)
	receiver := new(Element)
	pointers := []*Element{nil, &l1.root, &l2.root, receiver}
	for own, owner := range []*List{nil, l1, l2} {
		for pointer, next := range pointers {
			receiver.list, receiver.next = owner, next
			expect := next
			if own == 0 || own == pointer {
				expect = nil
			}
			got := receiver.Next()
			if got != expect {
				t.Fatalf("Next owner %d pointer %d returned the wrong identity", own, pointer)
			}
			token := 0
			for i, p := range pointers {
				if got == p {
					token = i
					break
				}
			}
			fmt.Fprintf(&rows, "next %d %d|%d\n", pointer, own, token)
		}
	}

	goLeanListAppend(t, &rows, false, nil, 1)
	goLeanListAppend(t, &rows, true, nil, -1)
	goLeanListAppend(t, &rows, true, []int{1}, 1)
	goLeanListAppend(t, &rows, true, []int{4, 3, 2, 1}, -2)
	for _, seed := range []uint64{17, 103, 2027} {
		rng := rand.New(rand.NewPCG(seed, 0))
		for range 17000 {
			length(int(rng.Uint64()))
			entries := make([]int, rng.IntN(17))
			for i := range entries {
				entries[i] = int(rng.Uint64())
			}
			goLeanListAppend(t, &rows, true, entries, int(rng.Uint64()))
		}
	}

	if err := os.WriteFile(os.Getenv("GOLEAN_LIST_OPERATION_ROWS"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
