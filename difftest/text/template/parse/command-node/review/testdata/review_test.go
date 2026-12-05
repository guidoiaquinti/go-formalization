package parse

import (
	"slices"
	"strings"
	"testing"
)

type commandReviewArg struct {
	Node
	render   func(*strings.Builder)
	copyNode func() Node
}

func (a *commandReviewArg) writeTo(sb *strings.Builder) { a.render(sb) }
func (a *commandReviewArg) Copy() Node                  { return a.copyNode() }

func commandReviewPanic(run func()) (value any) {
	defer func() { value = recover() }()
	run()
	return nil
}

func TestGoLeanCommandNodeReview(t *testing.T) {
	tree := &Tree{Name: "equal"}
	other := &Tree{Name: "equal"}
	first := &IdentifierNode{Ident: "source\xff"}
	second := &IdentifierNode{Ident: "pipe\x00"}
	pipe := func(arg Node) *PipeNode {
		return &PipeNode{Cmds: []*CommandNode{{Args: []Node{arg}}}}
	}
	node := &CommandNode{tr: tree, Pos: -5, NodeType: NodeDot, Args: []Node{first, pipe(second)}}

	const exact = "source\xff (pipe\x00)"
	if got := node.String(); got != exact {
		t.Errorf("String() = %q, want %q", got, exact)
	}
	noParens := func(c *CommandNode) string { return c.Args[0].String() + " " + c.Args[1].String() }
	if noParens(node) == exact {
		t.Error("String control accepted missing pipeline parentheses")
	}

	checkTree := func(call func(*CommandNode) *Tree) bool {
		return call(node) == tree && call(&CommandNode{tr: other}) == other &&
			call(&CommandNode{}) == nil
	}
	if !checkTree((*CommandNode).tree) {
		t.Error("tree changed pointer identity")
	}
	if checkTree(func(c *CommandNode) *Tree {
		if c.tr == nil {
			return nil
		}
		return tree
	}) {
		t.Error("tree control accepted one pointer for separate equal trees")
	}

	checkAppend := func(call func(*CommandNode, Node)) bool {
		original := &CommandNode{tr: tree, NodeType: NodeDot, Pos: 9, Args: []Node{first}}
		var typedNil *PipeNode
		call(original, typedNil)
		call(original, nil)
		call(original, second)
		return original.tr == tree && original.NodeType == NodeDot && original.Pos == 9 &&
			slices.Equal(original.Args, []Node{first, typedNil, nil, second})
	}
	if !checkAppend((*CommandNode).append) {
		t.Error("append changed metadata or argument interface identity/order")
	}
	if checkAppend(func(c *CommandNode, arg Node) {
		if p, ok := arg.(*PipeNode); ok && p == nil {
			arg = nil
		}
		c.Args = append(c.Args, arg)
	}) {
		t.Error("append control accepted typed-nil collapse")
	}

	stop := new(int)
	checkWrite := func(call func(*CommandNode, *strings.Builder)) bool {
		var sb strings.Builder
		var calls []string
		broken := &commandReviewArg{render: func(sb *strings.Builder) {
			calls = append(calls, sb.String())
			sb.WriteString("partial")
			panic(stop)
		}}
		later := &commandReviewArg{render: func(*strings.Builder) { calls = append(calls, "later") }}
		probe := &CommandNode{Args: []Node{first, pipe(broken), later}}
		sb.WriteString("prefix:")
		return commandReviewPanic(func() { call(probe, &sb) }) == stop &&
			sb.String() == "prefix:source\xff (partial" &&
			slices.Equal(calls, []string{"prefix:source\xff ("})
	}
	if !checkWrite((*CommandNode).writeTo) {
		t.Error("writeTo changed prior bytes, later panic order, or delegation cutoff")
	}
	if checkWrite(func(c *CommandNode, sb *strings.Builder) {
		c.Args[0].writeTo(sb)
		sb.WriteString(" (")
		defer sb.WriteByte(')')
		c.Args[1].writeTo(sb)
	}) {
		t.Error("writeTo control accepted deferred closing parenthesis")
	}

	checkCopy := func(call func(*CommandNode) Node) bool {
		var calls []int
		var typedNil *PipeNode
		before := &CommandNode{NodeType: NodeDot, tr: tree, Pos: -7, Args: []Node{
			&commandReviewArg{copyNode: func() Node { calls = append(calls, 1); return second }},
			&commandReviewArg{copyNode: func() Node { calls = append(calls, 2); return typedNil }},
			&commandReviewArg{copyNode: func() Node { calls = append(calls, 3); return nil }},
		}}
		fresh, ok := call(before).(*CommandNode)
		return ok && fresh != nil && fresh != before && fresh.NodeType == NodeCommand &&
			fresh.Pos == before.Pos && fresh.tr == tree &&
			slices.Equal(calls, []int{1, 2, 3}) && slices.Equal(fresh.Args, []Node{second, typedNil, nil})
	}
	if !checkCopy((*CommandNode).Copy) {
		t.Error("Copy changed metadata, copy call order, or delegated results")
	}
	if checkCopy(func(c *CommandNode) Node {
		return &CommandNode{NodeType: NodeCommand, Pos: c.Pos, tr: c.tr, Args: slices.Clone(c.Args)}
	}) {
		t.Error("Copy control accepted shallow argument copy")
	}
	if got := (*CommandNode)(nil).Copy(); got == nil || got != (*CommandNode)(nil) {
		t.Error("Copy failed to return a typed-nil CommandNode")
	}
	if got := (&CommandNode{Args: []Node{}}).Copy().(*CommandNode); got.Args != nil || got.tr != nil {
		t.Error("Copy of an empty argument slice did not preserve nil-default output")
	}
	calls := 0
	copies := &CommandNode{Args: []Node{
		&commandReviewArg{copyNode: func() Node { calls++; panic(stop) }},
		&commandReviewArg{copyNode: func() Node { calls++; return nil }},
	}}
	if commandReviewPanic(func() { _ = copies.Copy() }) != stop || calls != 1 {
		t.Error("Copy failed to propagate callback panic immediately")
	}
}
