package parse

import (
	"slices"
	"strings"
	"testing"
)

type pipeReviewArg struct {
	Node
	render   func(*strings.Builder)
	copyNode func() Node
}

func (c *pipeReviewArg) writeTo(sb *strings.Builder) { c.render(sb) }
func (c *pipeReviewArg) Copy() Node                  { return c.copyNode() }

func pipeReviewPanic(run func()) (value any) {
	defer func() { value = recover() }()
	run()
	return nil
}

func TestGoLeanPipeNodeReview(t *testing.T) {
	tree := &Tree{Name: "equal"}
	other := &Tree{Name: "equal"}
	cmd := func(node Node) *CommandNode { return &CommandNode{Args: []Node{node}} }
	first := cmd(&IdentifierNode{Ident: "source\xff"})
	second := cmd(&IdentifierNode{Ident: "arg\x00"})
	decl := []*VariableNode{{Ident: []string{"$a", ""}}, {Ident: []string{"$b"}}}
	node := &PipeNode{
		tr: tree, Pos: -5, Line: 12, NodeType: NodeDot, IsAssign: true,
		Decl: decl, Cmds: []*CommandNode{first, second},
	}
	const exact = "$a., $b = source\xff | arg\x00"
	checkString := func(call func(*PipeNode) string) bool { return call(node) == exact }
	if !checkString((*PipeNode).String) {
		t.Error("String failed assignment, declaration, or command rendering")
	}
	if checkString(func(p *PipeNode) string {
		altered := *p
		altered.IsAssign = false
		return altered.String()
	}) {
		t.Error("String control accepted always-declare mutant")
	}
	if got := (&PipeNode{Decl: decl}).String(); got != "$a., $b := " {
		t.Errorf("declaration without commands = %q", got)
	}
	if got := (&PipeNode{IsAssign: true, Cmds: []*CommandNode{second}}).String(); got != "arg\x00" {
		t.Errorf("assignment flag without declarations = %q", got)
	}

	checkTree := func(call func(*PipeNode) *Tree) bool {
		return call(node) == tree && call(&PipeNode{tr: other}) == other &&
			call(&PipeNode{}) == nil
	}
	if !checkTree((*PipeNode).tree) {
		t.Error("tree changed pointer identity")
	}
	if checkTree(func(p *PipeNode) *Tree {
		if p.tr == nil {
			return nil
		}
		return tree
	}) {
		t.Error("tree control accepted one pointer for separate equal trees")
	}

	checkAppend := func(call func(*PipeNode, *CommandNode)) bool {
		original := *node
		original.Cmds = slices.Clone(node.Cmds)
		call(&original, nil)
		call(&original, first)
		return original.tr == tree && original.NodeType == NodeDot && original.Pos == -5 &&
			original.Line == 12 && original.IsAssign && slices.Equal(original.Decl, decl) &&
			slices.Equal(original.Cmds, []*CommandNode{first, second, nil, first})
	}
	if !checkAppend((*PipeNode).append) {
		t.Error("append changed metadata or command pointers/order")
	}
	if checkAppend(func(p *PipeNode, c *CommandNode) {
		if c != nil {
			p.Cmds = append(p.Cmds, c)
		}
	}) {
		t.Error("append control accepted dropping nil command")
	}

	stop := new(int)
	checkWrite := func(call func(*PipeNode, *strings.Builder)) bool {
		var sb strings.Builder
		var calls []string
		broken := &pipeReviewArg{render: func(sb *strings.Builder) {
			calls = append(calls, sb.String())
			sb.WriteString("partial")
			panic(stop)
		}}
		later := &pipeReviewArg{render: func(*strings.Builder) { calls = append(calls, "later") }}
		probe := *node
		probe.Cmds = []*CommandNode{first, cmd(broken), cmd(later)}
		sb.WriteString("prefix:")
		const prefix = "prefix:$a., $b = source\xff | "
		return pipeReviewPanic(func() { call(&probe, &sb) }) == stop &&
			sb.String() == prefix+"partial" && slices.Equal(calls, []string{prefix})
	}
	if !checkWrite((*PipeNode).writeTo) {
		t.Error("writeTo changed bytes or failed to stop after the second command")
	}
	if checkWrite(func(p *PipeNode, sb *strings.Builder) {
		var buffer strings.Builder
		p.writeTo(&buffer)
		sb.WriteString(buffer.String())
	}) {
		t.Error("writeTo control accepted buffering that loses prior writes")
	}

	checkCopyPipe := func(call func(*PipeNode) *PipeNode) bool {
		copies := 0
		before := *node
		before.Cmds = []*CommandNode{cmd(&pipeReviewArg{copyNode: func() Node {
			copies++
			return second.Args[0]
		}}), nil}
		fresh := call(&before)
		return fresh != nil && fresh != &before && fresh.NodeType == NodePipe &&
			fresh.Pos == before.Pos && fresh.Line == before.Line && fresh.tr == tree && fresh.IsAssign &&
			len(fresh.Decl) == 2 && fresh.Decl[0] != decl[0] && slices.Equal(fresh.Decl[0].Ident, decl[0].Ident) &&
			fresh.Decl[1] != decl[1] && slices.Equal(fresh.Decl[1].Ident, decl[1].Ident) &&
			len(fresh.Cmds) == 2 && fresh.Cmds[0] != before.Cmds[0] &&
			fresh.Cmds[0].Args[0] == second.Args[0] && fresh.Cmds[1] == nil && copies == 1
	}
	if !checkCopyPipe((*PipeNode).CopyPipe) {
		t.Error("CopyPipe changed metadata or failed independent nested copies")
	}
	if checkCopyPipe(func(p *PipeNode) *PipeNode {
		fresh := p.CopyPipe()
		fresh.Decl = slices.Clone(p.Decl)
		return fresh
	}) {
		t.Error("CopyPipe control accepted retaining original declarations")
	}
	if !checkCopyPipe(func(p *PipeNode) *PipeNode { return p.Copy().(*PipeNode) }) {
		t.Error("Copy does not preserve CopyPipe behavior for live nodes")
	}
	var nilNode *PipeNode
	checkNilCopy := func(call func(*PipeNode) Node) bool {
		got := call(nilNode)
		return got != nil && got == nilNode
	}
	if nilNode.CopyPipe() != nil || !checkNilCopy((*PipeNode).Copy) {
		t.Error("CopyPipe and Copy lost their concrete and interface nil distinctions")
	}
	if checkNilCopy(func(*PipeNode) Node { return nil }) {
		t.Error("Copy control accepted a nil interface instead of typed nil")
	}
	if got := (&PipeNode{}).CopyPipe(); got.Decl == nil || got.Cmds != nil || got.tr != nil {
		t.Error("CopyPipe of empty pipeline returned incorrect slice nilness")
	}

	copies := 0
	earlyFailure := &PipeNode{Decl: []*VariableNode{nil}, Cmds: []*CommandNode{
		cmd(&pipeReviewArg{copyNode: func() Node { copies++; return nil }}),
	}}
	if pipeReviewPanic(func() { _ = earlyFailure.CopyPipe() }) == nil || copies != 0 {
		t.Error("CopyPipe copied a command before failing to copy a nil declaration")
	}
}
