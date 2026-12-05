package parse

import (
	"strings"
	"testing"
)

func TestGoLeanElseNodeReview(t *testing.T) {
	const prefix = "prefix\x00"
	const rendered = "\xff<else>\x00"
	first := &Tree{leftDelim: "\xff<", rightDelim: ">\x00"}
	second := &Tree{leftDelim: first.leftDelim, rightDelim: first.rightDelim}
	node := &elseNode{NodeType: NodeDot, Pos: -17, Line: 42, tr: second}

	checkType := func(call func(*elseNode) NodeType) bool {
		return call(nil) == nodeElse && call(node) == nodeElse
	}
	if !checkType((*elseNode).Type) || checkType(func(*elseNode) NodeType { return NodeDot }) {
		t.Error("Type control failed canonical tag or accepted wrong constant")
	}

	checkString := func(call func(*elseNode) string) bool { return call(node) == rendered }
	if !checkString((*elseNode).String) || checkString(func(*elseNode) string { return "{{else}}" }) {
		t.Error("String control failed raw delimiters or accepted hard-coded delimiters")
	}

	checkTree := func(call func(*elseNode) *Tree) bool {
		return call(node) == second && call(&elseNode{}) == nil
	}
	if !checkTree((*elseNode).tree) || checkTree(func(*elseNode) *Tree { return first }) {
		t.Error("tree control failed pointer identity or accepted a different tree")
	}

	checkCopy := func(call func(*elseNode) Node) bool {
		for _, tree := range []*Tree{second, nil} {
			value := *node
			value.tr = tree
			copy, ok := call(&value).(*elseNode)
			if !ok || copy == nil || copy == &value || copy.NodeType != nodeElse ||
				copy.Pos != value.Pos || copy.Line != value.Line || copy.tr != tree {
				return false
			}
		}
		return true
	}
	if !checkCopy((*elseNode).Copy) || checkCopy(func(n *elseNode) Node {
		clone := *n
		return &clone
	}) {
		t.Error("Copy control failed fresh canonical copy or accepted retained source tag")
	}

	checkWrite := func(call func(*elseNode, *strings.Builder)) bool {
		var out strings.Builder
		out.WriteString(prefix)
		call(node, &out)
		return out.String() == prefix+rendered
	}
	if !checkWrite((*elseNode).writeTo) || checkWrite(func(n *elseNode, out *strings.Builder) {
		out.Reset()
		out.WriteString(n.String())
	}) {
		t.Error("writeTo control failed prefix preservation or accepted clearing mutant")
	}
}
