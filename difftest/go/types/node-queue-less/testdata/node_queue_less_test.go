package types

import (
	"fmt"
	"go/constant"
	"go/token"
	"math"
	"os"
	"strings"
	"testing"
)

func TestGoLeanNodeQueueLess(t *testing.T) {
	type key struct {
		constant     int
		dependencies int
		order        uint32
	}
	type entry struct {
		key
		node *graphNode
	}
	var entries []entry
	for kind := range 3 {
		for _, deps := range []int{0, 1, 2, 17, math.MaxInt} {
			for _, order := range []uint32{1, 2, 17, 1 << 31, math.MaxUint32} {
				var obj dependency
				switch kind {
				case 0:
					obj = NewConst(token.NoPos, nil, "C", Typ[Int], constant.MakeInt64(1))
				case 1:
					obj = NewVar(token.NoPos, nil, "V", Typ[Int])
				case 2:
					obj = NewFunc(token.NoPos, nil, "F", NewSignatureType(nil, nil, nil, nil, nil, false))
				}
				obj.setOrder(order)
				isConst := 0
				if kind == 0 {
					isConst = 1
				}
				entries = append(entries, entry{key{isConst, deps, order}, &graphNode{obj: obj, ndeps: deps}})
			}
		}
	}
	var rows strings.Builder
	record := func(q nodeQueue, i, j int, x, y key) {
		fmt.Fprintf(&rows, "%d %d %d %d %d %d|%t\n",
			x.constant, x.dependencies, x.order, y.constant, y.dependencies, y.order, q.Less(i, j))
	}
	for _, x := range entries {
		record(nodeQueue{x.node}, 0, 0, x.key, x.key)
		for _, y := range entries {
			// Live slice indices are independent of the graph metadata.
			record(nodeQueue{y.node, x.node}, 1, 0, x.key, y.key)
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_NODE_QUEUE_LESS_OUTPUT"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
