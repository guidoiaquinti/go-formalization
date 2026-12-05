package parse

import (
	"strings"
	"testing"
)

func endReviewPanic(run func()) (value any) {
	defer func() { value = recover() }()
	run()
	return nil
}

func TestGoLeanEndNodeReview(t *testing.T) {
	left, right := "<\xff", "\x00>"
	first := &Tree{Name: "equal", leftDelim: left, rightDelim: right}
	second := &Tree{Name: "equal", leftDelim: left, rightDelim: right}
	node := &endNode{NodeType: NodeDot, tr: first, Pos: -5}
	const rendered = "<\xffend\x00>"

	checkString := func(call func(*endNode) string) bool {
		return call(node) == rendered && call(&endNode{tr: &Tree{}}) == "end"
	}
	if !checkString((*endNode).String) {
		t.Error("String did not preserve the raw delimiters")
	}
	if checkString(func(*endNode) string { return "{{end}}" }) {
		t.Error("String control accepted hard-coded delimiters")
	}

	checkWrite := func(call func(*endNode, *strings.Builder)) bool {
		var sb strings.Builder
		sb.WriteString("prefix\xff")
		call(node, &sb)
		return sb.String() == "prefix\xff"+rendered
	}
	if !checkWrite((*endNode).writeTo) {
		t.Error("writeTo changed the prefix or rendered bytes")
	}
	if checkWrite(func(e *endNode, sb *strings.Builder) {
		sb.Reset()
		sb.WriteString(e.String())
	}) {
		t.Error("writeTo control accepted resetting the builder")
	}

	checkTree := func(call func(*endNode) *Tree) bool {
		return call(node) == first && call(&endNode{tr: second}) == second && call(&endNode{}) == nil
	}
	if !checkTree((*endNode).tree) {
		t.Error("tree changed pointer identity")
	}
	if checkTree(func(e *endNode) *Tree {
		if e.tr == nil {
			return nil
		}
		return first
	}) {
		t.Error("tree control accepted one pointer for separate equal trees")
	}

	checkCopy := func(call func(*endNode) Node) bool {
		for _, tree := range []*Tree{first, nil} {
			source := *node
			source.tr = tree
			got, ok := call(&source).(*endNode)
			if !ok || got == nil || got == &source || got.NodeType != nodeEnd ||
				got.tr != tree || got.Pos != -5 {
				return false
			}
			got.Pos = 19
			if source.Pos != -5 {
				return false
			}
		}
		return true
	}
	if !checkCopy((*endNode).Copy) {
		t.Error("Copy failed canonical tag, retained metadata, or separate node")
	}
	if checkCopy(func(e *endNode) Node { copied := *e; return &copied }) {
		t.Error("Copy control accepted retaining the original tag")
	}

	var sb strings.Builder
	sb.WriteString("untouched")
	var nilNode *endNode
	for _, missing := range []*endNode{nilNode, {}} {
		if endReviewPanic(func() { missing.writeTo(&sb) }) == nil || sb.String() != "untouched" {
			t.Error("missing receiver or tree did not panic before writing")
		}
		if endReviewPanic(func() { _ = missing.String() }) == nil {
			t.Error("String returned for missing receiver or tree")
		}
	}
	if endReviewPanic(func() { _ = nilNode.tree() }) == nil ||
		endReviewPanic(func() { _ = nilNode.Copy() }) == nil ||
		endReviewPanic(func() { node.writeTo(nil) }) == nil {
		t.Error("nil receiver or builder unexpectedly returned")
	}
}
