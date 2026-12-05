package parse

import (
	"math"
	"strings"
	"testing"
)

func identifierReviewPanic(run func()) (value any) {
	defer func() { value = recover() }()
	run()
	return nil
}

func TestGoLeanIdentifierNodeReview(t *testing.T) {
	first := &Tree{Name: "equal"}
	second := &Tree{Name: "equal"}
	const raw = " \x00\xffident\t"
	node := IdentifierNode{NodeType: NodeDot, tr: first, Pos: -5, Ident: raw}

	checkConstructor := func(call func(string) *IdentifierNode) bool {
		for _, ident := range []string{"", raw} {
			first, second := call(ident), call(ident)
			if first == nil || second == nil || first == second {
				return false
			}
			for _, got := range []*IdentifierNode{first, second} {
				if got.NodeType != NodeIdentifier || got.Pos != 0 || got.tr != nil || got.Ident != ident {
					return false
				}
			}
		}
		return true
	}
	if !checkConstructor(NewIdentifier) {
		t.Error("NewIdentifier failed canonical fields, raw bytes or distinct allocation")
	}
	if checkConstructor(func(ident string) *IdentifierNode {
		return &IdentifierNode{NodeType: NodeIdentifier, Ident: strings.TrimSpace(ident)}
	}) {
		t.Error("NewIdentifier control accepted trimming mutant")
	}
	var reused IdentifierNode
	if checkConstructor(func(ident string) *IdentifierNode {
		reused = IdentifierNode{NodeType: NodeIdentifier, Ident: ident}
		return &reused
	}) {
		t.Error("NewIdentifier control accepted reused pointer")
	}

	type posSetter func(*IdentifierNode, Pos) *IdentifierNode
	checkPos := func(call posSetter) bool {
		old := node
		return call(&old, Pos(math.MinInt)) == &old && old.Pos == Pos(math.MinInt) &&
			old.NodeType == NodeDot && old.Ident == raw && old.tr == first
	}
	if !checkPos((*IdentifierNode).SetPos) {
		t.Error("SetPos lost receiver identity or unrelated fields")
	}
	if checkPos(func(c *IdentifierNode, pos Pos) *IdentifierNode {
		clone := *c
		clone.Pos = pos
		return &clone
	}) {
		t.Error("SetPos control accepted copy-on-write mutant")
	}

	type treeSetter func(*IdentifierNode, *Tree) *IdentifierNode
	checkSetTree := func(call treeSetter) bool {
		old := node
		for _, want := range []*Tree{second, nil} {
			if call(&old, want) != &old || old.tr != want ||
				old.NodeType != NodeDot || old.Ident != raw || old.Pos != -5 {
				return false
			}
		}
		return true
	}
	if !checkSetTree((*IdentifierNode).SetTree) {
		t.Error("SetTree failed pointer replacement or clearing")
	}
	if checkSetTree(func(c *IdentifierNode, tree *Tree) *IdentifierNode {
		if tree != nil {
			c.tr = tree
		}
		return c
	}) {
		t.Error("SetTree control accepted ignoring nil replacement")
	}

	checkTree := func(call func(*IdentifierNode) *Tree) bool {
		return call(&node) == first && call(&IdentifierNode{tr: second}) == second &&
			call(&IdentifierNode{}) == nil
	}
	if !checkTree((*IdentifierNode).tree) {
		t.Error("tree changed pointer identity")
	}
	if checkTree(func(c *IdentifierNode) *Tree {
		if c.tr == nil {
			return nil
		}
		return first
	}) {
		t.Error("tree control accepted reuse across structurally equal trees")
	}

	checkCopy := func(call func(*IdentifierNode) Node) bool {
		for _, tree := range []*Tree{first, nil} {
			source := node
			source.tr = tree
			got, ok := call(&source).(*IdentifierNode)
			if !ok || got == nil || got == &source || got.NodeType != NodeIdentifier ||
				got.tr != tree || got.Pos != source.Pos || got.Ident != raw {
				return false
			}
			got.Ident = "changed"
			if source.Ident != raw {
				return false
			}
		}
		return true
	}
	if !checkCopy((*IdentifierNode).Copy) {
		t.Error("Copy failed fresh allocation, canonical tag or retained metadata")
	}
	if checkCopy(func(c *IdentifierNode) Node { clone := *c; return &clone }) {
		t.Error("Copy control accepted retained source tag")
	}

	if node.String() != raw || strings.TrimSpace(node.Ident) == raw {
		t.Error("String control missed raw bytes or trimming mutant")
	}
	checkWrite := func(call func(*IdentifierNode, *strings.Builder)) bool {
		var sb strings.Builder
		sb.WriteString("prefix\xff")
		call(&node, &sb)
		return sb.String() == "prefix\xff"+raw
	}
	if !checkWrite((*IdentifierNode).writeTo) {
		t.Error("writeTo changed the prefix or raw identifier bytes")
	}
	if checkWrite(func(c *IdentifierNode, sb *strings.Builder) {
		sb.Reset()
		sb.WriteString(c.Ident)
	}) {
		t.Error("writeTo control accepted clearing the prefix")
	}

	var sb strings.Builder
	sb.WriteString("untouched")
	var nilNode *IdentifierNode
	for _, probe := range []struct {
		method string
		call   func()
	}{
		{"Copy", func() { _ = nilNode.Copy() }},
		{"SetPos", func() { _ = nilNode.SetPos(1) }},
		{"SetTree", func() { _ = nilNode.SetTree(nil) }},
		{"String", func() { _ = nilNode.String() }},
		{"tree", func() { _ = nilNode.tree() }},
		{"writeTo", func() { nilNode.writeTo(&sb) }},
		{"writeTo empty identifier with nil builder", func() { (&IdentifierNode{}).writeTo(nil) }},
	} {
		if identifierReviewPanic(probe.call) == nil {
			t.Errorf("%s unexpectedly returned", probe.method)
		}
	}
	if sb.String() != "untouched" {
		t.Error("writeTo wrote before nil receiver panic")
	}
}
