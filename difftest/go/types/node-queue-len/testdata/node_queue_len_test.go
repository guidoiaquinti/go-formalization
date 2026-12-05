package types

import (
	"fmt"
	"os"
	"strings"
	"testing"
)

func TestGoLeanNodeQueueLen(t *testing.T) {
	var rows strings.Builder
	record := func(q nodeQueue, live int) {
		fmt.Fprintf(&rows, "%d %d|%d\n", live, cap(q), q.Len())
	}

	record(nil, 0)
	const maxCapacity = 128
	for capacity := range maxCapacity + 1 {
		backing := make(nodeQueue, capacity)
		for i := range backing {
			backing[i] = &graphNode{index: i, ndeps: capacity - i}
		}
		for live := range capacity + 1 {
			// Compare queues with and without spare capacity at both ends.
			record(backing[:live], live)
			record(backing[capacity-live:], live)
		}
	}

	q := make(nodeQueue, 32, 64)
	for i := range q {
		q[i] = &graphNode{index: i}
	}
	alias := q
	for live := len(q); live > 0; live-- {
		record(q, live)
		q.Pop()
		record(alias, 32)
	}
	record(q, 0)
	if err := os.WriteFile(os.Getenv("GOLEAN_NODE_QUEUE_LEN_OUTPUT"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
