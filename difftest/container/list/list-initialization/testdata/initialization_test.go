package list

import (
	"fmt"
	"math"
	"os"
	"strings"
	"testing"
)

func TestGoLeanListInitialization(t *testing.T) {
	requirePanic := func(name string, run func()) {
		t.Helper()
		defer func() {
			if recover() == nil {
				t.Errorf("%s on nil receiver did not panic", name)
			}
		}()
		run()
	}
	requirePanic("Init", func() { (*List)(nil).Init() })
	requirePanic("lazyInit", func() { (*List)(nil).lazyInit() })
	requirePanic("Prev", func() { (*Element)(nil).Prev() })

	var rows strings.Builder
	fmt.Fprintln(&rows, "0 0 0 0 0 0 0|panic|panic")
	for _, length := range []int{math.MinInt, -1, 0, 1, math.MaxInt} {
		for next := range 4 {
			for prev := range 4 {
				for owner := range 2 {
					for payload := range 2 {
						l := new(List)
						first, second := new(Element), new(Element)
						first.next, first.prev, first.list, first.Value = second, &l.root, l, "first"
						second.next, second.prev, second.list, second.Value = &l.root, first, l, "second"
						originalFirst, originalSecond := *first, *second
						pointers := []*Element{nil, &l.root, first, second}
						owners := []*List{nil, l}
						values := []any{nil, "sentinel payload"}
						makeHeader := func() {
							l.root = Element{next: pointers[next], prev: pointers[prev], list: owners[owner], Value: values[payload]}
							l.len = length
						}
						checkHeader := func(name string, wantNext, wantPrev, wantLen int) {
							t.Helper()
							if l.root.next != pointers[wantNext] || l.root.prev != pointers[wantPrev] ||
								l.len != wantLen || l.root.list != owners[owner] || l.root.Value != values[payload] ||
								*first != originalFirst || *second != originalSecond {
								t.Fatalf("%s wrote unexpected state with next=%d prev=%d length=%d owner=%d payload=%d",
									name, next, prev, length, owner, payload)
							}
						}

						makeHeader()
						if l.Init() != l {
							t.Fatal("Init returned a different receiver")
						}
						checkHeader("Init", 1, 1, 0)

						makeHeader()
						l.lazyInit()
						lazyNext, lazyPrev, lazyLen := next, prev, length
						if next == 0 {
							lazyNext, lazyPrev, lazyLen = 1, 1, 0
						}
						checkHeader("lazyInit", lazyNext, lazyPrev, lazyLen)

						fmt.Fprintf(&rows, "0 1 %d %d %d %d %d|1 1 0 %d %d|%d %d %d %d %d\n",
							next, prev, length, owner, payload, owner, payload, lazyNext, lazyPrev, lazyLen, owner, payload)
					}
				}
			}
		}
	}

	fmt.Fprintln(&rows, "1 0 0 0|panic")
	owner, other := New(), New()
	e := new(Element)
	pointers := []*Element{nil, &owner.root, &other.root, e}
	owners := []struct {
		list  *List
		token int
	}{{nil, 0}, {owner, 1}, {other, 2}}
	for _, owner := range owners {
		for prev, pointer := range pointers {
			*e = Element{prev: pointer, next: e, list: owner.list, Value: 7}
			before := *e
			want := prev
			if owner.list == nil || prev == owner.token {
				want = 0
			}
			if got := e.Prev(); got != pointers[want] || *e != before {
				t.Fatalf("Prev returned wrong pointer or changed receiver with owner=%d prev=%d", owner.token, prev)
			}
			fmt.Fprintf(&rows, "1 1 %d %d|%d\n", prev, owner.token, want)
		}
	}

	first, second := New(), New()
	if first == nil || second == nil || first == second {
		t.Fatal("New did not allocate distinct nonnil lists")
	}
	for _, l := range []*List{first, second} {
		if l.root.next != &l.root || l.root.prev != &l.root || l.len != 0 || l.root.list != nil || l.root.Value != nil {
			t.Fatal("New did not initialize a zero-valued list")
		}
	}
	fmt.Fprintln(&rows, "2|1 1 0 0 0")
	if err := os.WriteFile(os.Getenv("GOLEAN_LIST_INIT_ROWS"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
