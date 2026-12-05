package types

import (
	"slices"
	"testing"
)

func TestGoLeanNodeQueuePopReview(t *testing.T) {
	a := &graphNode{index: 30, ndeps: 13}
	b := &graphNode{index: 31, ndeps: 17}
	c := &graphNode{index: 32, ndeps: 23}
	backing := nodeQueue{c, a, b, a, c, b}
	original := slices.Clone(backing)
	queue := backing[1:4]
	alias := queue

	for _, test := range []struct {
		node    *graphNode
		live    int
		indices [3]int
	}{
		{a, 2, [3]int{-1, 31, 32}},
		{b, 1, [3]int{-1, -1, 32}},
		{a, 0, [3]int{-1, -1, 32}},
	} {
		got := queue.Pop()
		if got != test.node || len(queue) != test.live || cap(queue) != 5 ||
			len(alias) != 3 || !slices.Equal(backing, original) ||
			[3]int{a.index, b.index, c.index} != test.indices ||
			[3]int{a.ndeps, b.ndeps, c.ndeps} != [3]int{13, 17, 23} {
			t.Fatalf("after live=%d: pointer=%p queue=%d/%d indices=%v backing=%v",
				test.live, got, len(queue), cap(queue), [3]int{a.index, b.index, c.index}, backing)
		}
	}
	// Reslicing from the shortened header still reaches the original slots.
	if !slices.Equal(queue[:cap(queue)], backing[1:]) {
		t.Fatal("shortened slice no longer refers to its original backing range")
	}
}
