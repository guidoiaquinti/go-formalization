package parse

import (
	"slices"
	"strings"
	"testing"
)

func fieldReviewPanic(run func()) (value any) {
	defer func() { value = recover() }()
	run()
	return nil
}

func TestGoLeanFieldNodeReview(t *testing.T) {
	tree := &Tree{Name: "equal"}
	node := &FieldNode{NodeType: NodeDot, tr: tree, Pos: -5, Ident: []string{"", "Q.\xff", "\x00"}}
	const rendered = "..Q.\xff.\x00"

	checkString := func(call func(*FieldNode) string) bool { return call(node) == rendered }
	if !checkString((*FieldNode).String) {
		t.Error("String failed exact ordered field bytes")
	}
	if checkString(func(c *FieldNode) string { return strings.Join(c.Ident, ".") }) {
		t.Error("String accepted missing leading period mutant")
	}

	checkWrite := func(call func(*FieldNode, *strings.Builder)) bool {
		var sb strings.Builder
		sb.WriteString("prefix\xff")
		call(node, &sb)
		return sb.String() == "prefix\xff"+rendered
	}
	if !checkWrite((*FieldNode).writeTo) {
		t.Error("writeTo changed the prefix, period placement or raw bytes")
	}
	if checkWrite(func(c *FieldNode, sb *strings.Builder) {
		sb.Reset()
		c.writeTo(sb)
	}) {
		t.Error("writeTo accepted clearing prefix mutant")
	}

	checkTree := func(call func(*FieldNode) *Tree) bool {
		other := &Tree{Name: tree.Name}
		return call(node) == tree && call(&FieldNode{tr: other}) == other &&
			call(&FieldNode{}) == nil
	}
	if !checkTree((*FieldNode).tree) {
		t.Error("tree changed pointer identity")
	}
	if checkTree(func(c *FieldNode) *Tree {
		if c.tr == nil {
			return nil
		}
		return &Tree{Name: c.tr.Name}
	}) {
		t.Error("tree accepted recreated tree mutant")
	}

	checkCopy := func(call func(*FieldNode) Node) bool {
		for _, ids := range [][]string{node.Ident, nil, {}} {
			source := *node
			source.Ident = slices.Clone(ids)
			got, ok := call(&source).(*FieldNode)
			if !ok || got == nil || got == &source || got.NodeType != NodeField ||
				got.tr != tree || got.Pos != source.Pos || got.Ident == nil ||
				!slices.Equal(got.Ident, ids) {
				return false
			}
			if len(ids) != 0 {
				got.Ident[0] = "changed"
				if !slices.Equal(source.Ident, ids) {
					return false
				}
				source.Ident[1] = "changed source"
				if got.Ident[1] != ids[1] {
					return false
				}
			}
		}
		return true
	}
	if !checkCopy((*FieldNode).Copy) {
		t.Error("Copy failed fresh allocation, canonical tag, or preserved metadata")
	}
	if checkCopy(func(c *FieldNode) Node {
		ids := c.Ident
		if ids == nil {
			ids = []string{}
		}
		return &FieldNode{NodeType: NodeField, tr: c.tr, Pos: c.Pos, Ident: ids}
	}) {
		t.Error("Copy accepted aliased identifier backing mutant")
	}

	var sb strings.Builder
	sb.WriteString("untouched")
	var nilNode *FieldNode
	if fieldReviewPanic(func() { nilNode.writeTo(&sb) }) == nil || sb.String() != "untouched" {
		t.Error("nil receiver did not panic before writing")
	}
	if fieldReviewPanic(func() { _ = nilNode.String() }) == nil ||
		fieldReviewPanic(func() { _ = nilNode.tree() }) == nil ||
		fieldReviewPanic(func() { _ = nilNode.Copy() }) == nil {
		t.Error("nil receiver unexpectedly returned")
	}
	for _, ids := range [][]string{nil, {}, {""}} {
		c := &FieldNode{Ident: ids}
		if panicked := fieldReviewPanic(func() { c.writeTo(nil) }) != nil; panicked != (len(ids) != 0) {
			t.Errorf("nil builder with ident %q: panic %t", ids, panicked)
		}
	}
}
