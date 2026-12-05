package token

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"testing"
)

func TestGoLeanTreeNodeState(t *testing.T) {
	input, err := os.Open(os.Getenv("GOLEAN_TREE_NODE_STATE"))
	if err != nil {
		t.Fatal(err)
	}
	defer input.Close()
	file := bufio.NewReader(input)
	for row := 0; ; row++ {
		var hasLeft, hasRight, hasChild int
		var left, right, wantLeft, wantRight, wantHeight, wantBalance int32
		var leftChild, leftRight, leftParent, rightLeft, rightChild, rightParent int
		n, err := fmt.Fscan(file, &hasLeft, &left, &hasRight, &right, &hasChild,
			&wantLeft, &wantRight, &wantHeight, &wantBalance,
			&leftChild, &leftRight, &leftParent, &rightLeft, &rightChild, &rightParent)
		if n == 0 && err == io.EOF && row > 0 {
			return
		}
		if err != nil {
			t.Fatalf("row %d: %v", row, err)
		}

		root, priorParent := new(node), new(node)
		nodes := [10]*node{1: root, 9: priorParent}
		if hasLeft == 1 {
			nodes[2] = &node{parent: root, height: left}
			root.left = nodes[2]
		}
		if hasRight == 1 {
			nodes[3] = &node{parent: root, height: right}
			root.right = nodes[3]
		}
		if hasChild == 1 {
			nodes[4] = &node{parent: priorParent}
		}
		if gotL, gotR := root.left.safeHeight(), root.right.safeHeight(); gotL != wantLeft || gotR != wantRight {
			t.Fatalf("row %d: safeHeight returned (%d, %d), want (%d, %d)", row, gotL, gotR, wantLeft, wantRight)
		}
		root.update()
		if root.height != wantHeight || root.balance != wantBalance {
			t.Fatalf("row %d: update returned (%d, %d), want (%d, %d)", row, root.height, root.balance, wantHeight, wantBalance)
		}
		child := nodes[4]
		checkLinks := func(side string, l, r, parent int) {
			t.Helper()
			if root.left != nodes[l] || root.right != nodes[r] ||
				child != nil && child.parent != nodes[parent] ||
				nodes[2] != nil && nodes[2].parent != root ||
				nodes[3] != nil && nodes[3].parent != root ||
				root.height != wantHeight || root.balance != wantBalance {
				t.Fatalf("row %d: %s changed an unexpected link or cached height", row, side)
			}
		}
		root.setLeft(child)
		checkLinks("setLeft", leftChild, leftRight, leftParent)
		root.left, root.right = nodes[2], nodes[3]
		if child != nil {
			child.parent = priorParent
		}
		root.setRight(child)
		checkLinks("setRight", rightLeft, rightChild, rightParent)
	}
}
