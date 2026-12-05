package parse

import (
	"strings"
	"testing"
)

func TestGoLeanTemplateNodeReview(t *testing.T) {
	tree := &Tree{leftDelim: "<%", rightDelim: "%>"}
	sameDelimiters := &Tree{leftDelim: "<%", rightDelim: "%>"}
	node := &TemplateNode{tr: tree, NodeType: NodeDot, Name: "a\x00", Pos: -3, Line: 5}
	const head = `<%template "a\x00"`
	if got := node.String(); got != head+"%>" || got == "<%template "+node.Name+"%>" {
		t.Fatalf("unexpected quoted template: %q", got)
	}
	if node.tree() != tree || node.tree() == sameDelimiters {
		t.Fatal("tree accessor lost pointer identity")
	}
	node.Pipe = &PipeNode{}
	checkCopy := func(call func(*TemplateNode) Node) bool {
		copied, ok := call(node).(*TemplateNode)
		return ok && copied != nil && copied != node && copied.NodeType == NodeTemplate &&
			copied.Pipe != nil && copied.Pipe != node.Pipe && copied.tr == tree &&
			copied.Name == node.Name && copied.Pos == node.Pos && copied.Line == node.Line
	}
	if !checkCopy((*TemplateNode).Copy) {
		t.Fatal("Copy lost canonical tag, fields or independent pipeline")
	}
	if checkCopy(func(old *TemplateNode) Node {
		shallow := *old
		shallow.NodeType = NodeTemplate
		return &shallow
	}) {
		t.Fatal("control accepted shallow pipeline copying")
	}
	node.Pipe.Cmds = []*CommandNode{nil}
	var out strings.Builder
	out.WriteString("prefix:")
	panicked := func() (panicked bool) {
		defer func() { panicked = recover() != nil }()
		node.writeTo(&out)
		return false
	}()
	if !panicked || out.String() != "prefix:"+head+" " {
		t.Fatalf("writeTo panic=%v, partial output=%q", panicked, out.String())
	}
}
