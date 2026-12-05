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

func observeChainTree(node *ChainNode) (tree *Tree, panicked bool) {
	defer func() { panicked = recover() != nil }()
	return node.tree(), false
}

func observeChainCopy(node *ChainNode) (copy *ChainNode, panicked bool) {
	defer func() { panicked = recover() != nil }()
	return node.Copy().(*ChainNode), false
}

func TestGoLeanChainCopy(t *testing.T) {
	file, err := os.Create(os.Getenv("GOLEAN_TEMPLATE_PARSE_CHAIN_COPY"))
	if err != nil {
		t.Fatal(err)
	}
	out := bufio.NewWriter(file)
	trees := []*Tree{nil, {Name: "first"}, {Name: "second"}}
	children := []Node{nil, (*BoolNode)(nil), &BoolNode{True: true}, &PipeNode{}}
	emit := func(present, kind, pos, tree, child int, fields []string) {
		t.Helper()
		var node *ChainNode
		if present != 0 {
			node = &ChainNode{NodeType: NodeType(kind), Pos: Pos(pos), tr: trees[tree], Node: children[child], Field: fields}
		}

		observedTree, treePanic := observeChainTree(node)
		copy, copyPanic := observeChainCopy(node)
		if treePanic != (node == nil) || copyPanic != (node == nil) {
			t.Fatalf("receiver present=%d: tree panic=%t, copy panic=%t", present, treePanic, copyPanic)
		}
		fmt.Fprintf(out, "%d %d %d %d %d %d", present, kind, pos, tree, child, bitChainCopy(fields != nil))
		for _, field := range fields {
			fmt.Fprintf(out, " %d", len(field))
			for j := range len(field) {
				fmt.Fprintf(out, " %d", field[j])
			}
		}
		if node == nil {
			fmt.Fprintln(out, "@panic~panic")
			return
		}
		if observedTree != trees[tree] || copy == nil || copy.tr != trees[tree] || copy.Node != children[child] {
			t.Fatalf("identity changed with tree tag %d and child tag %d", tree, child)
		}
		fresh := copy != node
		separate := len(fields) == 0 || (len(copy.Field) == len(fields) && &copy.Field[0] != &node.Field[0])
		nonNil := copy.Field != nil
		if !fresh || !separate || !nonNil || copy.NodeType != NodeChain || copy.Pos != Pos(pos) ||
			len(copy.Field) != len(fields) {
			t.Fatalf("copy properties mismatch on tag %d, position %d: copy=%#v", kind, pos, copy)
		}
		for i, field := range copy.Field {
			if field != fields[i] {
				t.Fatalf("field %d changed from %q to %q", i, fields[i], field)
			}
		}
		fmt.Fprintf(out, "@%d~%d,%d,%d,%d,%t,%t,%t", tree, copy.NodeType, copy.Pos, tree, child, nonNil, fresh, separate)
		for _, field := range copy.Field {
			fmt.Fprintf(out, "|%d:", len(field))
			for j := range len(field) {
				if j != 0 {
					fmt.Fprint(out, ",")
				}
				fmt.Fprint(out, field[j])
			}
		}
		fmt.Fprintln(out)
		if len(copy.Field) > 0 {
			original := node.Field[0]
			copy.Field[0] = "changed:" + original
			if node.Field[0] != original {
				t.Fatal("writing a copy field changed the original field")
			}
		}
	}

	for tree := range trees {
		for child := range children {
			for _, fields := range [][]string{nil, {}, {""}, {"old", "\x00\xff", "old"}} {
				for _, pos := range []int{math.MinInt, 0, math.MaxInt} {
					emit(1, -1, pos, tree, child, fields)
				}
			}
		}
	}
	emit(0, 0, 0, 0, 0, nil)
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 17_000 {
			var fields []string
			if random.IntN(3) != 0 {
				fields = make([]string, random.IntN(5), 7)
				for i := range fields {
					var raw strings.Builder
					for range random.IntN(20) {
						raw.WriteByte(byte(random.Uint32()))
					}
					fields[i] = raw.String()
				}
			}
			emit(bitChainCopy(random.IntN(8) != 0), int(random.Uint64()), int(random.Uint64()),
				random.IntN(len(trees)), random.IntN(len(children)), fields)
		}
	}
	if err := out.Flush(); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
}

func bitChainCopy(value bool) int {
	if value {
		return 1
	}
	return 0
}
