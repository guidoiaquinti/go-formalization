package parse

import (
	"slices"
	"testing"
)

type concreteBranchReviewChild struct {
	Node
	copyNode func() Node
}

func (c *concreteBranchReviewChild) Copy() Node { return c.copyNode() }

func concreteBranchReviewCopy(run func() Node) (out Node, failure any) {
	defer func() { failure = recover() }()
	return run(), nil
}

func TestGoLeanConcreteBranchCopyReview(t *testing.T) {
	type branchVariant struct {
		tag    NodeType
		wrap   func(BranchNode) Node
		unwrap func(Node) *BranchNode
	}
	variants := []branchVariant{
		{NodeIf,
			func(b BranchNode) Node { return &IfNode{BranchNode: b} },
			func(n Node) *BranchNode {
				if b, ok := n.(*IfNode); ok {
					return &b.BranchNode
				}
				return nil
			}},
		{NodeRange,
			func(b BranchNode) Node { return &RangeNode{BranchNode: b} },
			func(n Node) *BranchNode {
				if b, ok := n.(*RangeNode); ok {
					return &b.BranchNode
				}
				return nil
			}},
		{NodeWith,
			func(b BranchNode) Node { return &WithNode{BranchNode: b} },
			func(n Node) *BranchNode {
				if b, ok := n.(*WithNode); ok {
					return &b.BranchNode
				}
				return nil
			}},
	}
	for _, variant := range variants {
		stop := new(int)
		check := func(copyNode func(Node) Node, failAt int, tree *Tree) bool {
			var trace []int
			results := [3]Node{&IdentifierNode{Ident: "one"}, &IdentifierNode{Ident: "two"}, &IdentifierNode{Ident: "three"}}
			child := func(stage int) Node {
				return &concreteBranchReviewChild{copyNode: func() Node {
					trace = append(trace, stage)
					if stage == failAt {
						panic(stop)
					}
					return results[stage-1]
				}}
			}
			branch := BranchNode{
				NodeType: NodeDot, tr: tree, Pos: -9, Line: 31,
				Pipe:     &PipeNode{Cmds: []*CommandNode{{Args: []Node{child(1)}}}},
				List:     &ListNode{Nodes: []Node{child(2)}},
				ElseList: &ListNode{Nodes: []Node{child(3)}},
			}
			original := variant.wrap(branch)
			got, failure := concreteBranchReviewCopy(func() Node { return copyNode(original) })
			wantTrace := []int{1, 2, 3}
			if failAt != 0 {
				return got == nil && failure == stop && slices.Equal(trace, wantTrace[:failAt])
			}
			fresh := variant.unwrap(got)
			return failure == nil && slices.Equal(trace, wantTrace) &&
				fresh != nil && got != original && fresh.NodeType == variant.tag &&
				fresh.Pos == -9 && fresh.Line == 31 && fresh.tr == tree &&
				fresh.Pipe != nil && fresh.Pipe != branch.Pipe &&
				fresh.List != nil && fresh.List != branch.List && fresh.ElseList != nil && fresh.ElseList != branch.ElseList &&
				slices.Equal(fresh.Pipe.Cmds[0].Args, []Node{results[0]}) &&
				slices.Equal(fresh.List.Nodes, []Node{results[1]}) &&
				slices.Equal(fresh.ElseList.Nodes, []Node{results[2]})
		}
		actual := func(n Node) Node { return n.Copy() }
		for failAt := range 4 {
			if !check(actual, failAt, &Tree{Name: "source"}) {
				t.Errorf("branch tag %d: incorrect copy or trace at stage %d", variant.tag, failAt)
			}
		}
		if !check(actual, 0, nil) {
			t.Errorf("branch tag %d: lost nil tree or child copies", variant.tag)
		}
		reordered := func(n Node) Node {
			b := variant.unwrap(n)
			cloned := *b
			cloned.Pipe = b.Pipe.CopyPipe()
			cloned.ElseList = b.ElseList.CopyList()
			cloned.List = b.List.CopyList()
			cloned.NodeType = variant.tag
			return variant.wrap(cloned)
		}
		if check(reordered, 2, nil) {
			t.Errorf("branch tag %d: control accepted copying else before body", variant.tag)
		}
		empty := variant.unwrap(variant.wrap(BranchNode{}).Copy())
		if empty == nil || empty.Pipe != nil || empty.List != nil || empty.ElseList != nil {
			t.Errorf("branch tag %d: changed nil children", variant.tag)
		}
	}

	for _, nilNode := range []Node{(*IfNode)(nil), (*RangeNode)(nil), (*WithNode)(nil)} {
		if _, failure := concreteBranchReviewCopy(nilNode.Copy); failure == nil {
			t.Errorf("%T.Copy unexpectedly returned for a nil receiver", nilNode)
		}
	}
}
