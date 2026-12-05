package list

import (
	"fmt"
	"math"
	"os"
	"strings"
	"testing"
)

func TestGoLeanListEnds(t *testing.T) {
	for name, end := range map[string]func(*List) *Element{"Front": (*List).Front, "Back": (*List).Back} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("%s on nil receiver did not panic", name)
				}
			}()
			end(nil)
		}()
	}

	var rows strings.Builder
	fmt.Fprintln(&rows, "0 0 0 0|panic panic")
	for _, length := range []int{math.MinInt, -1, 0, 1, math.MaxInt} {
		for next := range 4 {
			for prev := range 4 {
				list := List{len: length}
				tokens := []*Element{nil, &list.root, new(Element), new(Element)}
				list.root.next, list.root.prev = tokens[next], tokens[prev]
				wantFront, wantBack := 0, 0
				if length != 0 {
					wantFront, wantBack = next, prev
				}
				if got := list.Front(); got != tokens[wantFront] {
					t.Fatalf("len=%d next=%d prev=%d: unexpected Front pointer %p", length, next, prev, got)
				}
				if got := list.Back(); got != tokens[wantBack] {
					t.Fatalf("len=%d next=%d prev=%d: unexpected Back pointer %p", length, next, prev, got)
				}
				fmt.Fprintf(&rows, "1 %d %d %d|%d %d\n", length, next, prev, wantFront, wantBack)
			}
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_LIST_END_ROWS"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
