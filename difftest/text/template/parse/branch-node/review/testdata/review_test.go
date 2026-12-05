package parse

import (
	"slices"
	"strings"
	"testing"
)

type branchReviewChild struct {
	Node
	render func(*strings.Builder)
}

func (c *branchReviewChild) writeTo(sb *strings.Builder) { c.render(sb) }

func branchReviewPanic(run func()) (value any) {
	defer func() { value = recover() }()
	run()
	return nil
}

func TestGoLeanBranchNodeReview(t *testing.T) {
	tree := &Tree{Name: "equal", leftDelim: "<\xff", rightDelim: "\x00>"}
	other := &Tree{Name: tree.Name, leftDelim: tree.leftDelim, rightDelim: tree.rightDelim}
	list := func(children ...Node) *ListNode { return &ListNode{Nodes: children} }
	pipe := &PipeNode{Cmds: []*CommandNode{{Args: []Node{&IdentifierNode{Ident: "source"}}}}}
	body := list(&IdentifierNode{Ident: "body\xff"})
	elseBody := list(&IdentifierNode{Ident: "else\x00body"})
	node := BranchNode{NodeType: NodeRange, tr: tree, Pos: -5, Line: 31, Pipe: pipe, List: body, ElseList: elseBody}

	checkString := func(call func(*BranchNode) string) bool {
		for _, trial := range []struct {
			tag  NodeType
			word string
		}{{NodeIf, "if"}, {NodeRange, "range"}, {NodeWith, "with"}} {
			branch := node
			branch.NodeType = trial.tag
			want := "<\xff" + trial.word + " source\x00>body\xff<\xffelse\x00>else\x00body<\xffend\x00>"
			if call(&branch) != want {
				return false
			}
			branch.ElseList = nil
			want = "<\xff" + trial.word + " source\x00>body\xff<\xffend\x00>"
			if call(&branch) != want {
				return false
			}
		}
		return true
	}
	if !checkString((*BranchNode).String) {
		t.Error("String failed exact keyword, delimiters, body bytes or optional else")
	}
	if checkString(func(b *BranchNode) string {
		altered := *b
		altered.NodeType = NodeIf
		return altered.String()
	}) {
		t.Error("String control accepted always-if mutant")
	}

	checkTree := func(call func(*BranchNode) *Tree) bool {
		return call(&node) == tree && call(&BranchNode{tr: other}) == other &&
			call(&BranchNode{}) == nil
	}
	if !checkTree((*BranchNode).tree) {
		t.Error("tree changed pointer identity")
	}
	if checkTree(func(b *BranchNode) *Tree {
		if b.tr == nil {
			return nil
		}
		return tree
	}) {
		t.Error("tree control accepted one pointer for separate equal trees")
	}

	extract := func(out Node) (*BranchNode, NodeType) {
		switch out := out.(type) {
		case *IfNode:
			return &out.BranchNode, NodeIf
		case *RangeNode:
			return &out.BranchNode, NodeRange
		case *WithNode:
			return &out.BranchNode, NodeWith
		default:
			return nil, NodeText
		}
	}
	checkCopy := func(call func(*BranchNode) Node) bool {
		for _, tr := range []*Tree{tree, nil} {
			for _, kind := range []NodeType{NodeIf, NodeRange, NodeWith} {
				source := node
				source.tr, source.NodeType = tr, kind
				fresh, tag := extract(call(&source))
				if fresh == nil || fresh == &source || tag != kind || *fresh != source {
					return false
				}
			}
		}
		return true
	}
	if !checkCopy((*BranchNode).Copy) {
		t.Error("Copy failed concrete wrapper dispatch or shallow pointer retention")
	}
	if checkCopy(func(b *BranchNode) Node {
		out := b.Copy()
		fresh, _ := extract(out)
		fresh.List = b.List.CopyList()
		return out
	}) {
		t.Error("Copy control accepted a deep-copied child")
	}

	stop := new(int)
	checkWrite := func(call func(*BranchNode, *strings.Builder)) bool {
		var sb strings.Builder
		var calls []string
		broken := &branchReviewChild{render: func(sb *strings.Builder) {
			calls = append(calls, sb.String())
			sb.WriteString("partial")
			panic(stop)
		}}
		later := &branchReviewChild{render: func(*strings.Builder) { calls = append(calls, "later") }}
		probe := node
		probe.ElseList = list(broken, later)
		sb.WriteString("prefix:")
		const before = "prefix:<\xffrange source\x00>body\xff<\xffelse\x00>"
		return branchReviewPanic(func() { call(&probe, &sb) }) == stop &&
			sb.String() == before+"partial" && slices.Equal(calls, []string{before})
	}
	if !checkWrite((*BranchNode).writeTo) {
		t.Error("writeTo changed bytes or failed to stop after the else-body panic")
	}
	if checkWrite(func(b *BranchNode, sb *strings.Builder) {
		succeeded := false
		defer func() {
			if !succeeded {
				sb.WriteString(b.tr.leftDelim + "end" + b.tr.rightDelim)
			}
		}()
		b.writeTo(sb)
		succeeded = true
	}) {
		t.Error("writeTo control accepted writing an end action after panic")
	}

	var sb strings.Builder
	sb.WriteString("prior")
	for _, invalid := range []*BranchNode{nil, {NodeType: NodeDot, tr: tree}, {NodeType: NodeIf}} {
		if branchReviewPanic(func() { invalid.writeTo(&sb) }) == nil || sb.String() != "prior" {
			t.Error("invalid branch wrote before panic")
		}
	}
	if branchReviewPanic(func() { _ = (&BranchNode{NodeType: NodeDot}).Copy() }) == nil {
		t.Error("Copy returned for unsupported branch tag")
	}
}
