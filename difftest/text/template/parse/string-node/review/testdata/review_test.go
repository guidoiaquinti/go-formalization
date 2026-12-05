package parse

import (
	"strconv"
	"strings"
	"testing"
)

func stringReviewPanic(run func()) (value any) {
	defer func() { value = recover() }()
	run()
	return nil
}

func TestGoLeanStringNodeReview(t *testing.T) {
	first := &Tree{Name: "equal"}
	second := &Tree{Name: "equal"}
	const quoted = "\"\\x41\"\xff\x00"
	const raw = "decoded\x00\xfe"
	node := &StringNode{NodeType: NodeDot, tr: first, Pos: -5, Quoted: quoted, Text: raw}
	empty := &StringNode{Text: "nonempty decoded field"}
	checkString := func(call func(*StringNode) string) bool {
		return call(node) == quoted && call(empty) == ""
	}
	if !checkString((*StringNode).String) {
		t.Error("String did not preserve original quoted bytes")
	}
	if checkString(func(s *StringNode) string { return strconv.Quote(s.Text) }) {
		t.Error("String control accepted requoting the decoded field")
	}

	checkWrite := func(call func(*StringNode, *strings.Builder)) bool {
		var sb strings.Builder
		sb.WriteString("prefix\xff")
		call(node, &sb)
		call(empty, &sb)
		return sb.String() == "prefix\xff"+quoted
	}
	if !checkWrite((*StringNode).writeTo) {
		t.Error("writeTo changed the prefix or original quoted bytes")
	}
	if checkWrite(func(s *StringNode, sb *strings.Builder) { sb.WriteString(s.Text) }) {
		t.Error("writeTo control accepted writing decoded text")
	}

	checkTree := func(call func(*StringNode) *Tree) bool {
		return call(node) == first && call(&StringNode{tr: second}) == second && call(empty) == nil
	}
	if !checkTree((*StringNode).tree) {
		t.Error("tree changed pointer identity")
	}
	if checkTree(func(s *StringNode) *Tree {
		if s.tr == nil {
			return nil
		}
		return first
	}) {
		t.Error("tree control accepted one pointer for separate equal trees")
	}

	checkCopy := func(call func(*StringNode) Node) bool {
		for _, tree := range []*Tree{first, nil} {
			source := *node
			source.tr = tree
			got, ok := call(&source).(*StringNode)
			if !ok || got == nil || got == &source || got.NodeType != NodeString ||
				got.tr != tree || got.Pos != source.Pos || got.Quoted != quoted || got.Text != raw {
				return false
			}
			got.Quoted, got.Text = "changed", "different"
			if source.Quoted != quoted || source.Text != raw {
				return false
			}
		}
		return true
	}
	if !checkCopy((*StringNode).Copy) {
		t.Error("Copy failed canonical tag, retained metadata, or separate node")
	}
	if checkCopy(func(s *StringNode) Node {
		return s.tr.newString(s.Pos, s.Text, s.Quoted)
	}) {
		t.Error("Copy control accepted swapped text and quoted fields")
	}

	var sb strings.Builder
	sb.WriteString("untouched")
	var nilNode *StringNode
	if stringReviewPanic(func() { nilNode.writeTo(&sb) }) == nil || sb.String() != "untouched" {
		t.Error("nil receiver did not panic before writing")
	}
	if stringReviewPanic(func() { _ = nilNode.String() }) == nil ||
		stringReviewPanic(func() { _ = nilNode.tree() }) == nil ||
		stringReviewPanic(func() { _ = nilNode.Copy() }) == nil ||
		stringReviewPanic(func() { empty.writeTo(nil) }) == nil {
		t.Error("nil receiver or builder unexpectedly returned")
	}
}
