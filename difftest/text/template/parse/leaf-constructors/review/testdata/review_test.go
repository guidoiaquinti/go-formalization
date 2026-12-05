package parse

import (
	"math"
	"testing"
)

type leafReviewFields struct {
	tag   NodeType
	pos   Pos
	line  int
	value bool
	tree  *Tree
}

func inspectLeafReview(node Node) leafReviewFields {
	switch n := node.(type) {
	case *BoolNode:
		return leafReviewFields{n.NodeType, n.Pos, 0, n.True, n.tr}
	case *BreakNode:
		return leafReviewFields{n.NodeType, n.Pos, n.Line, false, n.tr}
	case *ContinueNode:
		return leafReviewFields{n.NodeType, n.Pos, n.Line, false, n.tr}
	case *DotNode:
		return leafReviewFields{n.NodeType, n.Pos, 0, false, n.tr}
	case *endNode:
		return leafReviewFields{n.NodeType, n.Pos, 0, false, n.tr}
	default:
		panic("unexpected node type")
	}
}

func matchesLeafReview(a, b Node, want leafReviewFields) bool {
	return a != b && inspectLeafReview(a) == want && inspectLeafReview(b) == want
}

func TestGoLeanLeafConstructorsReview(t *testing.T) {
	owner := &Tree{Name: "owner"}
	constructions := []struct {
		name string
		make func(*Tree) Node
		want leafReviewFields
	}{
		{"newBool", func(r *Tree) Node { return r.newBool(-7, true) }, leafReviewFields{NodeBool, -7, 0, true, nil}},
		{"newBreak", func(r *Tree) Node { return r.newBreak(math.MinInt, math.MaxInt) }, leafReviewFields{NodeBreak, math.MinInt, math.MaxInt, false, nil}},
		{"newContinue", func(r *Tree) Node { return r.newContinue(math.MaxInt, math.MinInt) }, leafReviewFields{NodeContinue, math.MaxInt, math.MinInt, false, nil}},
		{"newDot", func(r *Tree) Node { return r.newDot(43) }, leafReviewFields{NodeDot, 43, 0, false, nil}},
		{"newEnd", func(r *Tree) Node { return r.newEnd(-97) }, leafReviewFields{nodeEnd, -97, 0, false, nil}},
	}
	var mismatches [5]int
	for _, c := range constructions {
		for _, tree := range []*Tree{nil, owner} {
			required := c.want
			required.tree = tree
			a, b := c.make(tree), c.make(tree)
			if !matchesLeafReview(a, b, required) {
				t.Fatalf("%s tree %p: incorrect stored fields or a reused node", c.name, tree)
			}
			observation := inspectLeafReview(a)
			mutantTag := observation
			mutantTag.tag = NodeText
			mutantPos := observation
			mutantPos.pos = 0
			mutantOwner := observation
			mutantOwner.tree = nil
			mutantPayload := observation
			mutantPayload.line, mutantPayload.value = 0, false
			// Returning the first result a second time preserves every
			// field but violates the distinct identity requirement.
			for i, rejected := range []bool{
				mutantTag != required, mutantPos != required, mutantOwner != required,
				mutantPayload != required, !matchesLeafReview(a, a, required),
			} {
				if rejected {
					mismatches[i]++
				}
			}
		}
	}
	if mismatches != [5]int{10, 10, 5, 6, 10} {
		t.Fatalf("wrong tag, zero position, nil owner, dropped payload, cached-node mutants: %v", mismatches)
	}
	if owner.Name != "owner" {
		t.Fatal("constructor changed its tree")
	}
	t.Logf("ten constructor cases passed; wrong tag, zero position, nil owner, dropped payload, cached-node mutants: %v", mismatches)
}
