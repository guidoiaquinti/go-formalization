package types

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanNodeQueueSwap(t *testing.T) {
	var rows strings.Builder
	record := func(ids []int, i, j int) {
		t.Helper()
		nodes := []*graphNode{
			{index: 30, ndeps: 13},
			{index: 31, ndeps: 17},
			{index: 32, ndeps: 23},
		}
		backing := make(nodeQueue, len(ids)+2)
		backing[0], backing[len(backing)-1] = nodes[0], nodes[2]
		q := backing[1 : len(backing)-1]
		for k, id := range ids {
			q[k] = nodes[id]
		}
		q.Swap(i, j)
		if backing[0] != nodes[0] || backing[len(backing)-1] != nodes[2] ||
			nodes[0].ndeps != 13 || nodes[1].ndeps != 17 || nodes[2].ndeps != 23 {
			t.Fatal("Swap changed unrelated storage or node metadata")
		}

		fmt.Fprintf(&rows, "%d %d", i, j)
		for _, id := range ids {
			fmt.Fprintf(&rows, " %d", id)
		}
		slots := make([]string, len(q))
		for k, ptr := range q {
			for id, node := range nodes {
				if ptr == node {
					slots[k] = strconv.Itoa(id)
					break
				}
			}
			if slots[k] == "" {
				t.Fatal("Swap created an unexpected node pointer")
			}
		}
		fmt.Fprintf(&rows, "|%s:%d,%d,%d\n", strings.Join(slots, ","),
			nodes[0].index, nodes[1].index, nodes[2].index)
	}
	for length := 1; length <= 5; length++ {
		ids := make([]int, length)
		var visit func(int)
		visit = func(k int) {
			if k == length {
				for i := range ids {
					for j := range ids {
						record(ids, i, j)
					}
				}
				return
			}
			for id := range 3 {
				ids[k] = id
				visit(k + 1)
			}
		}
		visit(0)
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_NODE_QUEUE_SWAP_OUTPUT"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
