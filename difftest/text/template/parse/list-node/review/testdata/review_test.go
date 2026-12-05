package parse

import (
	"slices"
	"strings"
	"testing"
)

type listReviewChild struct {
	Node
	render   func(*strings.Builder)
	copyNode func() Node
}

func (c *listReviewChild) writeTo(sb *strings.Builder) { c.render(sb) }
func (c *listReviewChild) Copy() Node                  { return c.copyNode() }

func listReviewPanic(run func()) (value any) {
	defer func() { value = recover() }()
	run()
	return nil
}

func TestGoLeanListNodeReview(t *testing.T) {
	tree := &Tree{Name: "equal"}
	other := &Tree{Name: "equal"}
	first := &IdentifierNode{Ident: "source\xff"}
	second := &IdentifierNode{Ident: "arg\x00"}
	pipe := &PipeNode{Cmds: []*CommandNode{{Args: []Node{second}}}}
	node := &ListNode{tr: tree, Pos: -5, NodeType: NodeDot, Nodes: []Node{first, pipe}}
	const exact = "source\xffarg\x00"
	if got := node.String(); got != exact {
		t.Errorf("String() = %q, want %q", got, exact)
	}
	withSeparator := func(c *ListNode) string { return c.Nodes[0].String() + " " + c.Nodes[1].String() }
	if withSeparator(node) == exact {
		t.Error("String control accepted child separator")
	}

	checkTree := func(call func(*ListNode) *Tree) bool {
		return call(node) == tree && call(&ListNode{tr: other}) == other &&
			call(&ListNode{}) == nil
	}
	if !checkTree((*ListNode).tree) {
		t.Error("tree changed pointer identity")
	}
	if checkTree(func(c *ListNode) *Tree {
		if c.tr == nil {
			return nil
		}
		return tree
	}) {
		t.Error("tree control accepted one pointer for separate equal trees")
	}

	checkAppend := func(call func(*ListNode, Node)) bool {
		original := &ListNode{tr: tree, NodeType: NodeDot, Pos: 9, Nodes: []Node{first}}
		var typedNil *PipeNode
		call(original, typedNil)
		call(original, nil)
		call(original, second)
		return original.tr == tree && original.NodeType == NodeDot && original.Pos == 9 &&
			slices.Equal(original.Nodes, []Node{first, typedNil, nil, second})
	}
	if !checkAppend((*ListNode).append) {
		t.Error("append changed metadata or child interface identity/order")
	}
	if checkAppend(func(c *ListNode, child Node) {
		if child != nil {
			c.Nodes = append(c.Nodes, child)
		}
	}) {
		t.Error("append control accepted dropping nil interfaces")
	}

	stop := new(int)
	checkWrite := func(call func(*ListNode, *strings.Builder)) bool {
		var sb strings.Builder
		var calls []string
		broken := &listReviewChild{render: func(sb *strings.Builder) {
			calls = append(calls, sb.String())
			sb.WriteString("partial")
			panic(stop)
		}}
		later := &listReviewChild{render: func(*strings.Builder) { calls = append(calls, "later") }}
		probe := &ListNode{Nodes: []Node{first, broken, later}}
		sb.WriteString("prefix:")
		return listReviewPanic(func() { call(probe, &sb) }) == stop &&
			sb.String() == "prefix:source\xffpartial" &&
			slices.Equal(calls, []string{"prefix:source\xff"})
	}
	if !checkWrite((*ListNode).writeTo) {
		t.Error("writeTo changed prior bytes or late failure cutoff")
	}
	if checkWrite(func(c *ListNode, sb *strings.Builder) {
		for _, child := range c.Nodes {
			var buffer strings.Builder
			child.writeTo(&buffer)
			sb.WriteString(buffer.String())
		}
	}) {
		t.Error("writeTo control accepted buffering that loses partial bytes")
	}

	checkCopyList := func(call func(*ListNode) *ListNode) bool {
		var calls []int
		var typedNil *PipeNode
		before := &ListNode{NodeType: NodeDot, tr: tree, Pos: -7, Nodes: []Node{
			&listReviewChild{copyNode: func() Node { calls = append(calls, 1); return second }},
			&listReviewChild{copyNode: func() Node { calls = append(calls, 2); return typedNil }},
			&listReviewChild{copyNode: func() Node { calls = append(calls, 3); return nil }},
		}}
		fresh := call(before)
		return fresh != nil && fresh != before && fresh.NodeType == NodeList &&
			fresh.Pos == before.Pos && fresh.tr == tree &&
			slices.Equal(calls, []int{1, 2, 3}) && slices.Equal(fresh.Nodes, []Node{second, typedNil, nil})
	}
	if !checkCopyList((*ListNode).CopyList) {
		t.Error("CopyList changed metadata, copy call order, or delegated results")
	}
	if checkCopyList(func(c *ListNode) *ListNode {
		return &ListNode{NodeType: NodeList, Pos: c.Pos, tr: c.tr, Nodes: slices.Clone(c.Nodes)}
	}) {
		t.Error("CopyList control accepted shallow child copy")
	}
	if !checkCopyList(func(c *ListNode) *ListNode { return c.Copy().(*ListNode) }) {
		t.Error("Copy does not preserve CopyList behavior for live nodes")
	}
	var nilNode *ListNode
	checkNilCopy := func(call func(*ListNode) Node) bool {
		got := call(nilNode)
		return got != nil && got == nilNode
	}
	if nilNode.CopyList() != nil || !checkNilCopy((*ListNode).Copy) {
		t.Error("CopyList and Copy lost their concrete and interface nil distinctions")
	}
	if checkNilCopy(func(*ListNode) Node { return nil }) {
		t.Error("Copy control accepted a nil interface instead of typed nil")
	}
	if got := (&ListNode{Nodes: []Node{}}).CopyList(); got.Nodes != nil || got.tr != nil {
		t.Error("CopyList of an empty child slice did not preserve nil-default output")
	}
	calls := 0
	copies := &ListNode{Nodes: []Node{
		&listReviewChild{copyNode: func() Node { calls++; panic(stop) }},
		&listReviewChild{copyNode: func() Node { calls++; return nil }},
	}}
	if listReviewPanic(func() { _ = copies.Copy() }) != stop || calls != 1 {
		t.Error("Copy failed to propagate child panic immediately")
	}
}
