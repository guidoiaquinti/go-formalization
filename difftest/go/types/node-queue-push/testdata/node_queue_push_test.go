package types

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanNodeQueuePush(t *testing.T) {
	var rows strings.Builder
	const receiverModes = 6
	args := []any{nil, (*graphNode)(nil), &graphNode{index: 80}, 27, []int{1}, map[int]bool{2: true}, func() {}}
	for mode := range receiverModes {
		for argument, value := range args {
			left := &graphNode{index: 31, ndeps: 13}
			right := &graphNode{index: 47, ndeps: 17}
			var backing nodeQueue
			var q nodeQueue
			var receiver *nodeQueue
			if mode != 0 {
				receiver = &q
			}
			switch mode {
			case 2:
				q = make(nodeQueue, 0)
			case 3:
				backing = nodeQueue{left, right}
				q = backing[:0]
			case 4:
				backing = nodeQueue{left, right}
				q = backing[:1]
			case 5:
				backing = nodeQueue{left, right, left}
				q = backing[:2:2]
			}

			snapshot := func() []int {
				receiverKind := -1
				length, capacity := 0, 0
				if receiver != nil {
					receiverKind = 0
					if *receiver != nil {
						receiverKind = 1
					}
					length, capacity = len(*receiver), cap(*receiver)
				}
				state := []int{receiverKind, length, capacity, len(backing)}
				id := func(ptr *graphNode) int {
					switch ptr {
					case left:
						return 1
					case right:
						return 2
					case nil:
						return 0
					default:
						return -1
					}
				}
				for _, ptr := range q {
					state = append(state, id(ptr))
				}
				for _, ptr := range backing {
					state = append(state, id(ptr))
				}
				return append(state, left.index, left.ndeps, right.index, right.ndeps)
			}
			before := snapshot()
			panicValue := func() (got any) {
				defer func() { got = recover() }()
				receiver.Push(value)
				return nil
			}()
			message, ok := panicValue.(string)
			if !ok {
				t.Fatalf("receiver mode %d argument %d recovered %#v, want string panic", mode, argument, panicValue)
			}
			after := snapshot()
			fmt.Fprint(&rows, argument)
			for _, item := range before {
				fmt.Fprint(&rows, " ", item)
			}
			literals := make([]string, len(after))
			for i, item := range after {
				literals[i] = strconv.Itoa(item)
			}
			fmt.Fprintf(&rows, "|%s:%s\n", message, strings.Join(literals, ","))
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_NODE_QUEUE_PUSH_OUTPUT"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
