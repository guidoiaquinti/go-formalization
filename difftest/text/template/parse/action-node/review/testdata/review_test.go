package parse

import (
	"strings"
	"testing"
)

type actionReviewChild struct {
	Node
	render   func(*strings.Builder)
	copyNode func() Node
}

func (c actionReviewChild) writeTo(sb *strings.Builder) { c.render(sb) }
func (c actionReviewChild) Copy() Node                  { return c.copyNode() }

func actionReviewPanic(run func()) (value any) {
	defer func() { value = recover() }()
	run()
	return nil
}

func TestGoLeanActionNodeReview(t *testing.T) {
	tree := &Tree{leftDelim: "<\xff", rightDelim: "\x00>"}
	pipe := func(child Node) *PipeNode {
		return &PipeNode{Cmds: []*CommandNode{{Args: []Node{child}}}}
	}
	node := &ActionNode{NodeType: NodeDot, tr: tree, Pos: -5, Line: 31,
		Pipe: pipe(&IdentifierNode{Ident: "word"})}
	checkString := func(render func(*ActionNode) string) bool {
		return render(node) == "<\xffword\x00>"
	}
	if !checkString((*ActionNode).String) {
		t.Error("String changed raw delimiters or child text")
	}
	if checkString(func(a *ActionNode) string { return "{{" + a.Pipe.String() + "}}" }) {
		t.Error("String accepted default delimiter mutant")
	}

	checkTree := func(read func(*ActionNode) *Tree) bool {
		other := &Tree{leftDelim: tree.leftDelim, rightDelim: tree.rightDelim}
		return read(node) == tree && read(&ActionNode{tr: other}) == other &&
			read(&ActionNode{}) == nil
	}
	if !checkTree((*ActionNode).tree) {
		t.Error("tree changed pointer identity")
	}
	if checkTree(func(a *ActionNode) *Tree { return tree }) {
		t.Error("tree accepted cached pointer mutant")
	}

	checkCopy := func(copyNode func(*ActionNode) Node) bool {
		copies := 0
		resultChild := &IdentifierNode{Ident: "replacement"}
		input := *node
		input.tr = nil
		input.Pipe = pipe(actionReviewChild{copyNode: func() Node {
			copies++
			return resultChild
		}})
		got, ok := copyNode(&input).(*ActionNode)
		return ok && got != nil && got != &input && got.tr == nil && got.NodeType == NodeAction &&
			got.Pos == input.Pos && got.Line == input.Line && got.Pipe != nil &&
			got.Pipe != input.Pipe && got.Pipe.Cmds[0].Args[0] == resultChild && copies == 1
	}
	if !checkCopy((*ActionNode).Copy) {
		t.Error("Copy failed nil-tree allocation, metadata or delegated replacement")
	}
	if checkCopy(func(a *ActionNode) Node { return a.tr.newAction(a.Pos, a.Line, a.Pipe) }) {
		t.Error("Copy accepted original pipeline mutant")
	}
	if got := (&ActionNode{tr: tree}).Copy().(*ActionNode); got.tr != tree || got.Pipe != nil {
		t.Error("Copy changed nonnil tree or nil pipeline")
	}

	stop := new(int)
	checkWrite := func(write func(*ActionNode, *strings.Builder)) bool {
		before := ""
		withPanic := &ActionNode{tr: tree, Pipe: pipe(actionReviewChild{
			render: func(sb *strings.Builder) {
				before = sb.String()
				sb.WriteString("partial")
				panic(stop)
			},
		})}
		var sb strings.Builder
		sb.WriteString("prefix")
		return actionReviewPanic(func() { write(withPanic, &sb) }) == stop &&
			before == "prefix<\xff" && sb.String() == "prefix<\xffpartial"
	}
	if !checkWrite((*ActionNode).writeTo) {
		t.Error("writeTo changed write order or lost partial output")
	}
	if checkWrite(func(a *ActionNode, sb *strings.Builder) {
		sb.WriteString(a.tr.leftDelim)
		defer sb.WriteString(a.tr.rightDelim)
		a.Pipe.writeTo(sb)
	}) {
		t.Error("writeTo accepted deferred right delimiter mutant")
	}
	var sb strings.Builder
	sb.WriteString("prefix")
	if actionReviewPanic(func() { (&ActionNode{tr: tree}).writeTo(&sb) }) == nil || sb.String() != "prefix<\xff" {
		t.Error("nil pipe did not panic after the left delimiter")
	}

	panicNode := &ActionNode{tr: tree, Pipe: pipe(actionReviewChild{
		render:   func(*strings.Builder) { panic(stop) },
		copyNode: func() Node { panic(stop) },
	})}
	if actionReviewPanic(func() { _ = panicNode.String() }) != stop ||
		actionReviewPanic(func() { _ = panicNode.Copy() }) != stop {
		t.Error("wrapper failed to propagate a delegate panic")
	}
	for name, call := range map[string]func(){
		"copy":   func() { _ = (*ActionNode)(nil).Copy() },
		"tree":   func() { _ = (*ActionNode)(nil).tree() },
		"string": func() { _ = (*ActionNode)(nil).String() },
	} {
		if actionReviewPanic(call) == nil {
			t.Errorf("%s returned on a nil receiver", name)
		}
	}
}
