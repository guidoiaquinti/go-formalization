package template

import (
	"reflect"
	"testing"
	"text/template/parse"
)

func TestGoLeanEscapeList(t *testing.T) {
	for _, initial := range []state{stateText, stateJS, stateDead} {
		c := context{state: initial, element: elementScript, jsBraceDepth: []int{1, 2}}
		if got := (*escaper)(nil).escapeList(c, nil); !reflect.DeepEqual(got, c) {
			t.Fatalf("nil list: got %v, want %v", got, c)
		}
		alphabet := []parse.Node{&parse.CommentNode{}, &parse.BreakNode{}, &parse.ContinueNode{}}
		var visit func([]parse.Node)
		visit = func(nodes []parse.Node) {
			want := c
			var firstJump parse.Node
			for _, node := range nodes {
				if _, comment := node.(*parse.CommentNode); !comment {
					want = context{state: stateDead}
					firstJump = node
					break
				}
				if initial == stateDead {
					break
				}
			}
			e := escaper{rangeContext: new(rangeContext)}
			got := e.escapeList(c, &parse.ListNode{Nodes: nodes})
			var breaks, continues []context
			saved := c
			saved.n = firstJump
			switch firstJump.(type) {
			case *parse.BreakNode:
				breaks = []context{saved}
			case *parse.ContinueNode:
				continues = []context{saved}
			}
			if !reflect.DeepEqual(got, want) ||
				!reflect.DeepEqual(e.rangeContext.breaks, breaks) ||
				!reflect.DeepEqual(e.rangeContext.continues, continues) {
				t.Fatalf("initial state %v, nodes %v: got %v, breaks %v, continues %v",
					initial, nodes, got, e.rangeContext.breaks, e.rangeContext.continues)
			}
			if len(nodes) < 6 {
				for _, node := range alphabet {
					visit(append(nodes, node))
				}
			}
		}
		visit(nil)
	}
}
