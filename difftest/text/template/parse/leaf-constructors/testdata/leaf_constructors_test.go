package parse

import (
	"bufio"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"testing"
)

func TestGoLeanLeafConstructors(t *testing.T) {
	file, err := os.Create(os.Getenv("GOLEAN_TEMPLATE_PARSE_LEAF_CONSTRUCTORS"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	out := bufio.NewWriter(file)
	trees := []*Tree{nil, {Name: "same contents"}, {Name: "same contents"}}
	token := func(tree *Tree) int {
		for i, candidate := range trees {
			if tree == candidate {
				return i
			}
		}
		return -1
	}
	boolInt := func(value bool) int {
		if value {
			return 1
		}
		return 0
	}
	type result struct {
		tree    *Tree
		tag     NodeType
		pos     Pos
		payload int
		fresh   bool
	}
	emit := func(receiver int, pos Pos, line int, value bool) {
		t.Helper()
		tree := trees[receiver]
		boolean, otherBool := tree.newBool(pos, value), tree.newBool(pos, value)
		breakNode, otherBreak := tree.newBreak(pos, line), tree.newBreak(pos, line)
		continueNode, otherContinue := tree.newContinue(pos, line), tree.newContinue(pos, line)
		dot, otherDot := tree.newDot(pos), tree.newDot(pos)
		end, otherEnd := tree.newEnd(pos), tree.newEnd(pos)
		actual := []result{
			{boolean.tr, boolean.NodeType, boolean.Pos, boolInt(boolean.True), boolean != otherBool && otherBool != nil},
			{breakNode.tr, breakNode.NodeType, breakNode.Pos, breakNode.Line, breakNode != otherBreak && otherBreak != nil},
			{continueNode.tr, continueNode.NodeType, continueNode.Pos, continueNode.Line, continueNode != otherContinue && otherContinue != nil},
			{dot.tr, dot.NodeType, dot.Pos, 0, dot != otherDot && otherDot != nil},
			{end.tr, end.NodeType, end.Pos, 0, end != otherEnd && otherEnd != nil},
		}
		expected := []result{
			{tree, NodeBool, pos, boolInt(value), true},
			{tree, NodeBreak, pos, line, true},
			{tree, NodeContinue, pos, line, true},
			{tree, NodeDot, pos, 0, true},
			{tree, nodeEnd, pos, 0, true},
		}
		for kind, got := range actual {
			want := expected[kind]
			if got != want {
				t.Fatalf("constructor=%d receiver=%d pos=%d line=%d value=%t: got %+v, want %+v",
					kind, receiver, pos, line, value, got, want)
			}
			fmt.Fprintf(out, "%d %d %d %d %d@%d,%d,%d,%d,%t\n",
				kind, receiver, pos, line, boolInt(value), token(want.tree), want.tag, want.pos, want.payload, want.fresh)
		}
	}
	boundaries := []int{math.MinInt, math.MinInt + 1, -1, 0, 1, math.MaxInt - 1, math.MaxInt}
	for receiver := range trees {
		for _, pos := range boundaries {
			for _, line := range boundaries {
				emit(receiver, Pos(pos), line, false)
				emit(receiver, Pos(pos), line, true)
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 17_000 {
			emit(random.IntN(len(trees)), Pos(int(random.Uint64())), int(random.Uint64()), random.IntN(2) == 1)
		}
	}
	if err := out.Flush(); err != nil {
		t.Fatal(err)
	}
}
