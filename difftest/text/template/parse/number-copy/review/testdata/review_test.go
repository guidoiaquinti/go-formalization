package parse

import (
	"math"
	"testing"
)

func TestGoLeanNumberCopyReview(t *testing.T) {
	first := &Tree{Name: "equal"}
	second := &Tree{Name: "equal"}
	const bits = 0xfff8000000000037
	node := &NumberNode{NodeType: NodeDot, tr: second, Pos: -2, Text: "0x1_ff",
		IsFloat: true, Float64: math.Float64frombits(bits)}
	checkCopy := func(call func(*NumberNode) Node) bool {
		got, ok := call(node).(*NumberNode)
		return ok && got != nil && got != node && got.NodeType == NodeDot && got.tr == second &&
			got.Pos == -2 && got.Text == "0x1_ff" && got.IsFloat && math.Float64bits(got.Float64) == bits
	}
	if !checkCopy((*NumberNode).Copy) || checkCopy(func(old *NumberNode) Node {
		clone := *old
		clone.NodeType = NodeNumber
		return &clone
	}) {
		t.Error("Copy control failed fresh field preservation or accepted a canonicalized tag")
	}
	checkTree := func(call func(*NumberNode) *Tree) bool {
		return call(node) == second && call(&NumberNode{}) == nil
	}
	if !checkTree((*NumberNode).tree) || checkTree(func(old *NumberNode) *Tree {
		if old.tr == nil {
			return nil
		}
		return first
	}) {
		t.Error("tree control failed pointer preservation or accepted an equal-looking tree")
	}
}
