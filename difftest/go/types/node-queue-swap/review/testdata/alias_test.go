package types

import (
	"slices"
	"testing"
)

func TestGoLeanReviewNodeQueueSwap(t *testing.T) {
	for _, c := range []struct {
		i, j    int
		ids     [3]int
		want    [3]int
		indices [3]int
	}{
		{0, 2, [3]int{0, 1, 0}, [3]int{0, 1, 0}, [3]int{0, 31, 32}},
		{2, 0, [3]int{0, 1, 0}, [3]int{0, 1, 0}, [3]int{2, 31, 32}},
		{0, 2, [3]int{0, 1, 2}, [3]int{2, 1, 0}, [3]int{2, 31, 0}},
		{1, 1, [3]int{0, 2, 1}, [3]int{0, 2, 1}, [3]int{30, 31, 1}},
	} {
		nodes := []*graphNode{{index: 30}, {index: 31}, {index: 32}}
		otherView := nodeQueue{nodes[c.ids[0]], nodes[c.ids[1]], nodes[c.ids[2]]}
		q := otherView[:3:3]
		q.Swap(c.i, c.j)
		want := nodeQueue{nodes[c.want[0]], nodes[c.want[1]], nodes[c.want[2]]}
		gotIndices := [3]int{nodes[0].index, nodes[1].index, nodes[2].index}
		if !slices.Equal(otherView, want) || gotIndices != c.indices {
			t.Fatalf("Swap(%d,%d) for %v: cached indices %v, want %v; slots match: %t",
				c.i, c.j, c.ids, gotIndices, c.indices, slices.Equal(otherView, want))
		}
	}
}
