package types

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanNodeQueuePop(t *testing.T) {
	var rows strings.Builder
	record := func(ids []int, spare bool) {
		t.Helper()
		nodes := []*graphNode{
			{index: 30, ndeps: 13},
			{index: 31, ndeps: 17},
			{index: 32, ndeps: 23},
		}
		capacity := len(ids)
		if spare {
			capacity += 2
		}
		backing := make(nodeQueue, capacity)
		for i, id := range ids {
			backing[i] = nodes[id]
		}
		if spare {
			backing[len(ids)], backing[len(ids)+1] = nodes[2], nodes[0]
		}
		q := backing[:len(ids)]
		identity := func(node *graphNode) int {
			for id, ptr := range nodes {
				if node == ptr {
					return id
				}
			}
			t.Fatal("unexpected graph node")
			return -1
		}
		fmt.Fprintf(&rows, "%d", len(q))
		for _, node := range backing {
			fmt.Fprintf(&rows, " %d", identity(node))
		}
		var steps []string
		for range len(ids) {
			node, ok := q.Pop().(*graphNode)
			if !ok {
				t.Fatal("Pop did not return a graph node pointer")
			}
			fields := []int{identity(node), len(q), cap(q)}
			for _, ptr := range backing {
				fields = append(fields, identity(ptr))
			}
			for _, ptr := range nodes {
				fields = append(fields, ptr.index)
			}
			parts := make([]string, len(fields))
			for i, field := range fields {
				parts[i] = strconv.Itoa(field)
			}
			steps = append(steps, strings.Join(parts, ","))
		}
		if nodes[0].ndeps != 13 || nodes[1].ndeps != 17 || nodes[2].ndeps != 23 {
			t.Fatal("Pop changed dependency counts")
		}
		fmt.Fprintf(&rows, "|%s\n", strings.Join(steps, "/"))
	}

	for length := 1; length <= 5; length++ {
		ids := make([]int, length)
		var visit func(int)
		visit = func(k int) {
			if k == length {
				record(ids, false)
				record(ids, true)
				return
			}
			for id := range 3 {
				ids[k] = id
				visit(k + 1)
			}
		}
		visit(0)
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_NODE_QUEUE_POP_OUTPUT"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
