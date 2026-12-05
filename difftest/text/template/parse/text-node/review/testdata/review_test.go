package parse

import (
	"bytes"
	"strings"
	"testing"
)

func textReviewPanic(run func()) (value any) {
	defer func() { value = recover() }()
	run()
	return nil
}

func TestGoLeanTextNodeReview(t *testing.T) {
	saved := textFormat
	t.Cleanup(func() { textFormat = saved })
	if saved != "%s" {
		t.Fatalf("unexpected native default text format: %q", saved)
	}

	first := &Tree{Name: "equal"}
	second := &Tree{Name: "equal"}
	const raw = "\xff\x00\né"
	node := &TextNode{NodeType: NodeDot, tr: first, Pos: -5, Text: []byte(raw)}
	views := []struct{ format, want, empty string }{
		{"%s", raw, ""},
		{"%q", "\"\\xff\\x00\\né\"", "\"\""},
	}
	checkString := func(call func(*TextNode) string) bool {
		for _, trial := range views {
			textFormat = trial.format
			if call(node) != trial.want || call(&TextNode{}) != trial.empty ||
				call(&TextNode{Text: []byte{}}) != trial.empty {
				return false
			}
		}
		return true
	}
	if !checkString((*TextNode).String) {
		t.Error("String failed raw bytes, quoted bytes, or nil/empty text equivalence")
	}
	if checkString(func(t *TextNode) string { return string(t.Text) }) {
		t.Error("String control accepted always-raw mutant")
	}

	checkWrite := func(call func(*TextNode, *strings.Builder)) bool {
		for _, trial := range views {
			textFormat = trial.format
			var sb strings.Builder
			sb.WriteString("prefix\xff")
			call(node, &sb)
			if sb.String() != "prefix\xff"+trial.want {
				return false
			}
		}
		return true
	}
	if !checkWrite((*TextNode).writeTo) {
		t.Error("writeTo changed the prefix or formatted bytes")
	}
	if checkWrite(func(t *TextNode, sb *strings.Builder) {
		sb.Reset()
		t.writeTo(sb)
	}) {
		t.Error("writeTo control accepted clearing the prefix")
	}

	checkTree := func(call func(*TextNode) *Tree) bool {
		return call(node) == first && call(&TextNode{tr: second}) == second && call(&TextNode{}) == nil
	}
	if !checkTree((*TextNode).tree) {
		t.Error("tree changed pointer identity")
	}
	if checkTree(func(t *TextNode) *Tree {
		if t.tr == nil {
			return nil
		}
		return first
	}) {
		t.Error("tree control accepted one pointer for separate equal trees")
	}

	checkCopy := func(call func(*TextNode) Node) bool {
		for _, text := range [][]byte{[]byte(raw), nil, {}} {
			source := *node
			source.Text = bytes.Clone(text)
			got, ok := call(&source).(*TextNode)
			if !ok || got == nil || got == &source || got.NodeType != NodeText ||
				got.tr != first || got.Pos != source.Pos || got.Text == nil ||
				!bytes.Equal(got.Text, text) {
				return false
			}
			if len(text) != 0 {
				source.Text[0] = 'a'
				got.Text[1] = 'b'
				if got.Text[0] != text[0] || source.Text[1] != text[1] {
					return false
				}
			}
		}
		return true
	}
	if !checkCopy((*TextNode).Copy) {
		t.Error("Copy failed canonical tag, retained metadata, nilness, or backing independence")
	}
	if checkCopy(func(t *TextNode) Node {
		text := t.Text
		if text == nil {
			text = []byte{}
		}
		return &TextNode{NodeType: NodeText, tr: t.tr, Pos: t.Pos, Text: text}
	}) {
		t.Error("Copy control accepted aliased text backing")
	}

	for _, trial := range views {
		textFormat = trial.format
		var sb strings.Builder
		sb.WriteString("untouched")
		var nilNode *TextNode
		if textReviewPanic(func() { nilNode.writeTo(&sb) }) == nil || sb.String() != "untouched" {
			t.Errorf("%s nil receiver did not panic before writing", trial.format)
		}
		if textReviewPanic(func() { _ = nilNode.String() }) == nil ||
			textReviewPanic(func() { _ = nilNode.tree() }) == nil ||
			textReviewPanic(func() { _ = nilNode.Copy() }) == nil ||
			textReviewPanic(func() { (&TextNode{}).writeTo(nil) }) == nil {
			t.Errorf("%s nil receiver or builder unexpectedly returned", trial.format)
		}
	}
}
