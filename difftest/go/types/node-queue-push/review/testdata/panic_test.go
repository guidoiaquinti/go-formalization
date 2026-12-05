package types

import (
	"slices"
	"testing"
)

func TestGoLeanReviewNodeQueuePush(t *testing.T) {
	left := &graphNode{index: 4, ndeps: 9}
	right := &graphNode{index: 2, ndeps: 8}
	spare := &graphNode{index: -1, ndeps: 7}
	candidate := &graphNode{index: 55, ndeps: 6}
	backing := nodeQueue{left, right, spare, left}
	queue := backing[1:3:4]
	alias := backing[1:4]
	capture := func(receiver *nodeQueue, value any) (out any) {
		defer func() { out = recover() }()
		receiver.Push(value)
		return nil
	}
	for _, c := range []struct {
		receiver *nodeQueue
		value    any
	}{
		{nil, candidate},
		{&queue, candidate},
		{&queue, func() { t.Fatal("invoked function argument") }},
	} {
		if got, ok := capture(c.receiver, c.value).(string); !ok || got != "unreachable" {
			t.Fatalf("Push panic = %q (string=%t), want unreachable", got, ok)
		}
		if len(queue) != 2 || cap(queue) != 3 || !slices.Equal(queue, nodeQueue{right, spare}) ||
			!slices.Equal(alias, nodeQueue{right, spare, left}) ||
			right.index != 2 || right.ndeps != 8 || spare.index != -1 || spare.ndeps != 7 ||
			left.index != 4 || left.ndeps != 9 || candidate.index != 55 || candidate.ndeps != 6 {
			t.Fatal("Push modified the receiver or a node")
		}
	}
}
