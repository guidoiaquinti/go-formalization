package parse

import (
	"bufio"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"strings"
	"testing"
)

type branchTestChild struct {
	Node
	tag int
}

func (c *branchTestChild) writeTo(sb *strings.Builder) {
	sb.WriteString(string([]byte{byte(c.tag + 64), 255}))
	if c.tag == 3 {
		panic("branch render sentinel")
	}
}

func (c *branchTestChild) Copy() Node {
	panic("BranchNode.Copy must not copy children")
}

func branchTestPipe(tag int) *PipeNode {
	switch tag {
	case 0:
		return nil
	case 1:
		return &PipeNode{}
	default:
		return &PipeNode{Cmds: []*CommandNode{{Args: []Node{&branchTestChild{tag: tag}}}}}
	}
}

func branchTestList(tag int) *ListNode {
	switch tag {
	case 0:
		return nil
	case 1:
		return &ListNode{}
	default:
		return &ListNode{Nodes: []Node{&branchTestChild{tag: tag}}}
	}
}

func branchObserve[T any](call func() T) (value T, panicked bool) {
	defer func() { panicked = recover() != nil }()
	return call(), false
}

func branchByteWire(text string) string {
	var result strings.Builder
	for i := range len(text) {
		if i != 0 {
			result.WriteByte(',')
		}
		fmt.Fprint(&result, text[i])
	}
	return result.String()
}

func TestGoLeanBranchNode(t *testing.T) {
	file, err := os.Create(os.Getenv("GOLEAN_TEMPLATE_PARSE_BRANCH_NODE"))
	if err != nil {
		t.Fatal(err)
	}
	out := bufio.NewWriter(file)
	emit := func(present, hasBuilder, kind, pos, line, tree, pipe, body, elseBody int, initial, left, right string) {
		t.Helper()
		var node *BranchNode
		if present != 0 {
			var treePointer *Tree
			if tree != 0 {
				treePointer = &Tree{leftDelim: left, rightDelim: right}
			}
			node = &BranchNode{NodeType: NodeType(kind), Pos: Pos(pos), Line: line, tr: treePointer,
				Pipe: branchTestPipe(pipe), List: branchTestList(body), ElseList: branchTestList(elseBody)}
		}
		var builder *strings.Builder
		if hasBuilder != 0 {
			builder = &strings.Builder{}
			builder.WriteString(initial)
		}
		_, writePanic := branchObserve(func() struct{} {
			node.writeTo(builder)
			return struct{}{}
		})
		text, stringPanic := branchObserve(node.String)
		foundTree, treePanic := branchObserve(node.tree)
		copy, copyPanic := branchObserve(node.Copy)

		fmt.Fprintf(out, "%d %d %d %d %d %d %d %d %d %d %d %d", present, hasBuilder, kind, pos, line, tree,
			pipe, body, elseBody, len(initial), len(left), len(right))
		for _, raw := range []string{initial, left, right} {
			for i := range len(raw) {
				fmt.Fprintf(out, " %d", raw[i])
			}
		}
		if writePanic {
			fmt.Fprint(out, "@panic:")
		} else {
			fmt.Fprint(out, "@ok:")
		}
		if builder == nil {
			fmt.Fprint(out, "nil")
		} else {
			fmt.Fprint(out, branchByteWire(builder.String()))
		}
		if stringPanic {
			fmt.Fprint(out, "~panic")
		} else {
			fmt.Fprint(out, "~", branchByteWire(text))
		}
		if treePanic {
			fmt.Fprint(out, "~panic")
		} else {
			if foundTree != node.tr {
				t.Fatal("tree returned a different pointer")
			}
			fmt.Fprintf(out, "~%d", tree)
		}
		if copyPanic {
			fmt.Fprintln(out, "~panic")
		} else {
			var embedded *BranchNode
			var dynamic NodeType
			switch concrete := copy.(type) {
			case *IfNode:
				embedded, dynamic = &concrete.BranchNode, NodeIf
			case *RangeNode:
				embedded, dynamic = &concrete.BranchNode, NodeRange
			case *WithNode:
				embedded, dynamic = &concrete.BranchNode, NodeWith
			default:
				t.Fatalf("unexpected copy type %T", copy)
			}
			if embedded.tr != node.tr || embedded.Pipe != node.Pipe || embedded.List != node.List ||
				embedded.ElseList != node.ElseList {
				t.Fatal("branch copy changed a tree or child pointer")
			}
			fmt.Fprintf(out, "~%d,%d,%d,%d,%d,%d,%d,%d,%t\n", dynamic, embedded.NodeType, embedded.Pos,
				embedded.Line, tree, pipe, body, elseBody, embedded != node)
		}
	}

	kinds := []int{int(NodeIf), int(NodeRange), int(NodeWith), int(NodeAction), -1}
	children := [][3]int{{0, 0, 0}, {1, 1, 0}, {2, 1, 2}, {2, 2, 1}, {3, 2, 2}, {2, 3, 2}, {2, 2, 3}, {2, 0, 2}}
	for present := range 2 {
		for builder := range 2 {
			for _, kind := range kinds {
				for tree := range 2 {
					for _, child := range children {
						emit(present, builder, kind, math.MaxInt, math.MinInt, tree,
							child[0], child[1], child[2], "pre\x00", "{{", "}}")
					}
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		raw := func() string {
			data := make([]byte, random.IntN(13))
			for i := range data {
				data[i] = byte(random.Uint32())
			}
			return string(data)
		}
		for range 17_000 {
			emit(random.IntN(2), random.IntN(2), kinds[random.IntN(len(kinds))], int(random.Uint64()), int(random.Uint64()),
				random.IntN(2), random.IntN(4), random.IntN(4), random.IntN(4), raw(), raw(), raw())
		}
	}
	if err := out.Flush(); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
}
