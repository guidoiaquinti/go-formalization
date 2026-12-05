package parse

import (
	"bufio"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"testing"
)

type concreteCopyChild struct {
	Node
	stage int
	fails bool
	trace *[]int
}

func (c *concreteCopyChild) Copy() Node {
	*c.trace = append(*c.trace, c.stage)
	if c.fails {
		panic("branch child copy sentinel")
	}
	copied := *c
	return &copied
}

func observeConcreteCopy(copy func() Node) (result Node, panicked bool) {
	defer func() { panicked = recover() != nil }()
	return copy(), false
}

func TestGoLeanConcreteBranchCopy(t *testing.T) {
	file, err := os.Create(os.Getenv("GOLEAN_TEMPLATE_PARSE_CONCRETE_BRANCH_COPY"))
	if err != nil {
		t.Fatal(err)
	}
	out := bufio.NewWriter(file)
	trees := []*Tree{nil, {Name: "first"}, {Name: "second"}}
	emit := func(present, tag, pos, line, tree, pipe, body, elseBody int) {
		t.Helper()
		var trace []int
		newChild := func(tag, stage int) Node {
			return &concreteCopyChild{stage: stage, fails: tag == 3, trace: &trace}
		}
		var pipeline *PipeNode
		if pipe != 0 {
			pipeline = &PipeNode{}
			if pipe > 1 {
				pipeline.Cmds = []*CommandNode{{Args: []Node{newChild(pipe, 1)}}}
			}
		}
		newList := func(tag, stage int) *ListNode {
			if tag == 0 {
				return nil
			}
			list := &ListNode{}
			if tag > 1 {
				list.Nodes = []Node{newChild(tag, stage)}
			}
			return list
		}
		branch := BranchNode{NodeType: NodeType(tag), Pos: Pos(pos), Line: line, tr: trees[tree],
			Pipe: pipeline, List: newList(body, 2), ElseList: newList(elseBody, 3)}
		var ifNode *IfNode
		var rangeNode *RangeNode
		var withNode *WithNode
		if present != 0 {
			ifNode, rangeNode, withNode = &IfNode{branch}, &RangeNode{branch}, &WithNode{branch}
		}
		fmt.Fprintf(out, "%d %d %d %d %d %d %d %d@", present, tag, pos, line, tree, pipe, body, elseBody)
		for index, c := range []struct {
			copy     func() Node
			original Node
		}{{ifNode.Copy, ifNode}, {rangeNode.Copy, rangeNode}, {withNode.Copy, withNode}} {
			if index != 0 {
				fmt.Fprint(out, "~")
			}
			trace = nil
			copy, panicked := observeConcreteCopy(c.copy)
			if panicked {
				fmt.Fprint(out, "panic:")
			} else {
				var node *BranchNode
				var kind NodeType
				switch copy := copy.(type) {
				case *IfNode:
					node, kind = &copy.BranchNode, NodeIf
				case *RangeNode:
					node, kind = &copy.BranchNode, NodeRange
				case *WithNode:
					node, kind = &copy.BranchNode, NodeWith
				default:
					t.Fatalf("unexpected concrete copy %T", copy)
				}
				if node.tr != branch.tr {
					t.Fatal("copy changed tree identity")
				}
				pipeTag := 0
				if node.Pipe != nil {
					if node.Pipe == branch.Pipe || node.Pipe.Decl == nil {
						t.Fatal("pipeline was not independently copied")
					}
					pipeTag = 9
					if len(node.Pipe.Cmds) != 0 {
						if node.Pipe.Cmds[0] == pipeline.Cmds[0] || node.Pipe.Cmds[0].Args[0] == pipeline.Cmds[0].Args[0] {
							t.Fatal("pipeline descendant was not independently copied")
						}
						pipeTag = 10
					}
				}
				listTag := func(copy, original *ListNode) int {
					if copy == nil {
						return 0
					}
					if copy == original {
						t.Fatal("list was not independently copied")
					}
					if len(copy.Nodes) == 0 {
						return 9
					}
					if copy.Nodes[0] == original.Nodes[0] {
						t.Fatal("list child was not independently copied")
					}
					return 10
				}
				fmt.Fprintf(out, "%d,%d,%d,%d,%d,%d,%d,%d,%t:", kind, node.NodeType, node.Pos, node.Line,
					tree, pipeTag, listTag(node.List, branch.List), listTag(node.ElseList, branch.ElseList), copy != c.original)
			}
			for i, stage := range trace {
				if i != 0 {
					fmt.Fprint(out, ",")
				}
				fmt.Fprint(out, stage)
			}
		}
		fmt.Fprintln(out)
	}

	for present := range 2 {
		for tree := range trees {
			for _, tag := range []int{int(NodeIf), int(NodeRange), int(NodeWith), int(NodeAction), -1} {
				for _, children := range [][3]int{{0, 0, 0}, {1, 1, 0}, {2, 2, 2}, {3, 2, 2}, {2, 3, 2}, {2, 2, 3}} {
					emit(present, tag, math.MinInt, math.MaxInt, tree, children[0], children[1], children[2])
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 17_000 {
			emit(random.IntN(2), int(random.Uint64()), int(random.Uint64()), int(random.Uint64()),
				random.IntN(len(trees)), random.IntN(4), random.IntN(4), random.IntN(4))
		}
	}
	if err := out.Flush(); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
}
