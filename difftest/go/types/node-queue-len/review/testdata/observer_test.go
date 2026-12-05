package types

import "testing"

func TestGoLeanReviewNodeQueueLen(t *testing.T) {
	backing := nodeQueue{nil, &graphNode{index: -1}, nil, &graphNode{index: 99}, nil, nil}
	for _, row := range []struct {
		queue nodeQueue
		want  int
	}{
		{nil, 0},
		{backing[1:4:4], 3},
		{backing[1:4:6], 3},
		{backing[2:2:5], 0},
		{backing[2:6:6], 4},
	} {
		if got := row.queue.Len(); got != row.want {
			t.Fatalf("capacity %d: Len = %d, want %d", cap(row.queue), got, row.want)
		}
	}
}
