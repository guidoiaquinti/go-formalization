package parse

import (
	"strings"
	"testing"
)

func commentReviewPanic(run func()) (value any) {
	defer func() { value = recover() }()
	run()
	return nil
}

func TestGoLeanCommentNodeReview(t *testing.T) {
	first := &Tree{leftDelim: "<\xff", rightDelim: "\x00>"}
	second := &Tree{leftDelim: first.leftDelim, rightDelim: first.rightDelim}
	node := &CommentNode{NodeType: NodeDot, tr: first, Pos: -5, Text: "/* a\x00\xff */"}
	const rendered = "<\xff/* a\x00\xff */\x00>"

	checkString := func(call func(*CommentNode) string) bool { return call(node) == rendered }
	if !checkString((*CommentNode).String) {
		t.Error("String failed exact custom delimiter and text bytes")
	}
	if checkString(func(c *CommentNode) string { return "{{" + c.Text + "}}" }) {
		t.Error("String accepted default delimiter mutant")
	}

	checkWrite := func(call func(*CommentNode, *strings.Builder)) bool {
		var sb strings.Builder
		sb.WriteString("prefix\xff")
		call(node, &sb)
		return sb.String() == "prefix\xff"+rendered
	}
	if !checkWrite((*CommentNode).writeTo) {
		t.Error("writeTo changed the prefix, delimiters or raw text")
	}
	if checkWrite(func(c *CommentNode, sb *strings.Builder) {
		sb.Reset()
		c.writeTo(sb)
	}) {
		t.Error("writeTo accepted clearing prefix mutant")
	}

	checkTree := func(call func(*CommentNode) *Tree) bool {
		return call(node) == first && call(&CommentNode{tr: second}) == second &&
			call(&CommentNode{}) == nil
	}
	if !checkTree((*CommentNode).tree) {
		t.Error("tree changed pointer identity")
	}
	if checkTree(func(c *CommentNode) *Tree {
		if c.tr == nil {
			return nil
		}
		cloned := *c.tr
		return &cloned
	}) {
		t.Error("tree accepted cloned tree mutant")
	}

	checkCopy := func(call func(*CommentNode) Node) bool {
		for _, tree := range []*Tree{first, nil} {
			source := *node
			source.tr = tree
			got, ok := call(&source).(*CommentNode)
			if !ok || got == nil || got == &source || got.NodeType != NodeComment ||
				got.tr != tree || got.Pos != source.Pos || got.Text != node.Text {
				return false
			}
			got.Text = "changed"
			if source.Text != node.Text {
				return false
			}
		}
		return true
	}
	if !checkCopy((*CommentNode).Copy) {
		t.Error("Copy failed fresh allocation, canonical tag or preserved metadata")
	}
	if checkCopy(func(c *CommentNode) Node { copied := *c; return &copied }) {
		t.Error("Copy accepted original-tag mutant")
	}

	var sb strings.Builder
	sb.WriteString("untouched")
	var nilNode *CommentNode
	for _, c := range []*CommentNode{nilNode, {Text: "unreachable"}} {
		if got := commentReviewPanic(func() { c.writeTo(&sb) }); got == nil || sb.String() != "untouched" {
			t.Errorf("missing receiver or tree: panic %v, builder %q", got, sb.String())
		}
		if commentReviewPanic(func() { _ = c.String() }) == nil {
			t.Error("String returned with missing receiver or tree")
		}
	}
	if commentReviewPanic(func() { node.writeTo(nil) }) == nil ||
		commentReviewPanic(func() { _ = nilNode.tree() }) == nil ||
		commentReviewPanic(func() { _ = nilNode.Copy() }) == nil {
		t.Error("nil receiver or builder unexpectedly returned")
	}
}
