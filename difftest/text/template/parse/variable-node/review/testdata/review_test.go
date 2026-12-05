package parse

import (
	"slices"
	"strings"
	"testing"
)

func variableReviewPanic(run func()) (value any) {
	defer func() { value = recover() }()
	run()
	return nil
}

func TestGoLeanVariableNodeReview(t *testing.T) {
	tree := &Tree{Name: "equal"}
	node := &VariableNode{NodeType: NodeDot, tr: tree, Pos: -5, Ident: []string{"$v", "", "Q.\xff", "\x00"}}
	const rendered = "$v..Q.\xff.\x00"

	if got := node.String(); got != rendered {
		t.Errorf("String() = %q, want %q", got, rendered)
	}
	withLeadingPeriod := func(c *VariableNode) string { return "." + strings.Join(c.Ident, ".") }
	if withLeadingPeriod(node) == rendered {
		t.Error("String fixture accepted leading period mutant")
	}

	checkWrite := func(call func(*VariableNode, *strings.Builder)) bool {
		var sb strings.Builder
		sb.WriteString("prefix\xff")
		call(node, &sb)
		return sb.String() == "prefix\xff"+rendered
	}
	if !checkWrite((*VariableNode).writeTo) {
		t.Error("writeTo changed the prefix, period placement or raw bytes")
	}
	if checkWrite(func(c *VariableNode, sb *strings.Builder) {
		for _, id := range c.Ident {
			if id != "" {
				if sb.Len() != len("prefix\xff") {
					sb.WriteByte('.')
				}
				sb.WriteString(id)
			}
		}
	}) {
		t.Error("writeTo accepted dropping empty identifiers")
	}

	other := &Tree{Name: tree.Name}
	checkTree := func(call func(*VariableNode) *Tree) bool {
		return call(node) == tree && call(&VariableNode{tr: other}) == other &&
			call(&VariableNode{}) == nil
	}
	if !checkTree((*VariableNode).tree) {
		t.Error("tree changed pointer identity")
	}
	if checkTree(func(c *VariableNode) *Tree {
		if c.tr == nil {
			return nil
		}
		return tree
	}) {
		t.Error("tree accepted reuse across structurally equal trees")
	}

	checkCopy := func(call func(*VariableNode) Node) bool {
		for _, ids := range [][]string{node.Ident, nil, {}} {
			source := *node
			source.Ident = slices.Clone(ids)
			got, ok := call(&source).(*VariableNode)
			if !ok || got == nil || got == &source || got.NodeType != NodeVariable ||
				got.tr != tree || got.Pos != source.Pos || got.Ident == nil ||
				!slices.Equal(got.Ident, ids) {
				return false
			}
			if len(ids) != 0 {
				source.Ident[1] = "changed source"
				if got.Ident[1] != "" {
					return false
				}
				got.Ident[0] = "changed copy"
				if source.Ident[0] != "$v" {
					return false
				}
			}
		}
		return true
	}
	if !checkCopy((*VariableNode).Copy) {
		t.Error("Copy failed fresh allocation, canonical tag, retained metadata or independent identifiers")
	}
	if checkCopy(func(c *VariableNode) Node {
		return &VariableNode{NodeType: NodeVariable, tr: c.tr, Pos: c.Pos, Ident: slices.Clone(c.Ident)}
	}) {
		t.Error("Copy accepted a nil result slice for a nil input slice")
	}

	var sb strings.Builder
	sb.WriteString("untouched")
	var nilNode *VariableNode
	if variableReviewPanic(func() { nilNode.writeTo(&sb) }) == nil || sb.String() != "untouched" {
		t.Error("nil receiver did not panic before writing")
	}
	if variableReviewPanic(func() { _ = nilNode.String() }) == nil ||
		variableReviewPanic(func() { _ = nilNode.tree() }) == nil ||
		variableReviewPanic(func() { _ = nilNode.Copy() }) == nil {
		t.Error("nil receiver unexpectedly returned")
	}
	for _, ids := range [][]string{nil, {}, {""}} {
		c := &VariableNode{Ident: ids}
		if panicked := variableReviewPanic(func() { c.writeTo(nil) }) != nil; panicked != (len(ids) != 0) {
			t.Errorf("nil builder with ident %q: panic %t", ids, panicked)
		}
	}
}
