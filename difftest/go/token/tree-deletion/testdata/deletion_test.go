package token

import (
	"fmt"
	"os"
	"strings"
	"testing"
)

type deletionShape struct {
	left, right *deletionShape
	height      int
}

func deletionShapes(limit int) [][]*deletionShape {
	bySize := make([][]*deletionShape, limit+1)
	bySize[0] = []*deletionShape{nil}
	height := func(s *deletionShape) int {
		if s == nil {
			return -1
		}
		return s.height
	}
	for size := 1; size <= limit; size++ {
		for leftSize := range size {
			for _, left := range bySize[leftSize] {
				for _, right := range bySize[size-1-leftSize] {
					l, r := height(left), height(right)
					if l-r >= -1 && l-r <= 1 {
						bySize[size] = append(bySize[size], &deletionShape{left, right, max(l, r) + 1})
					}
				}
			}
		}
	}
	return bySize
}

func deletionSetup(s *deletionShape) (tree, []*node, map[*node]int) {
	nodes := []*node{nil}
	ids := map[*node]int{nil: 0}
	var place func(*deletionShape, *node) *node
	place = func(s *deletionShape, parent *node) *node {
		if s == nil {
			return nil
		}
		n := &node{parent: parent}
		n.left = place(s.left, n)
		id := len(nodes)
		n.file = &File{base: id * 3}
		n.key = n.file.key()
		nodes = append(nodes, n)
		ids[n] = id
		n.right = place(s.right, n)
		n.update()
		return n
	}
	return tree{root: place(s, nil)}, nodes, ids
}

func TestGoLeanTreeDeletion(t *testing.T) {
	var rows strings.Builder
	var counts [3]int
	for _, shapes := range deletionShapes(7) {
		for _, shape := range shapes {
			_, original, _ := deletionSetup(shape)
			for id := range original {
				for op := range 3 {
					if id == 0 && op != 0 || op == 2 && (original[id].left == nil || original[id].right == nil) {
						continue
					}
					fmt.Fprintln(&rows, deletionProfile(t, shape, op, id))
					counts[op]++
				}
			}
		}
	}
	t.Logf("delete=%d deleteMin=%d deleteSwap=%d", counts[0], counts[1], counts[2])
	if err := os.WriteFile(os.Getenv("GOLEAN_TREE_DELETION"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}

func deletionProfile(t *testing.T, shape *deletionShape, op, id int) (row string) {
	tr, nodes, ids := deletionSetup(shape)
	var input strings.Builder
	fmt.Fprintf(&input, "%d %d %d", op, id, ids[tr.root])
	for _, n := range nodes[1:] {
		fmt.Fprintf(&input, " %d %d %d %d %d", ids[n.left], ids[n.right], ids[n.parent], n.height, n.balance)
	}
	if id == 0 {
		defer func() {
			if p := recover(); fmt.Sprint(p) != "unreachable according to current FileSet requirements" {
				t.Fatalf("delete nil link panic = %v", p)
			}
			row = input.String() + "|missing"
		}()
		pos, _ := tr.locate((&File{base: 0}).key())
		tr.delete(pos)
		return ""
	}
	x := nodes[id]
	pos, _ := tr.locate(x.key)
	if *pos != x {
		t.Fatal("invalid fixture link")
	}
	removed, result := id, 0
	switch op {
	case 0:
		tr.delete(pos)
		if x.parent != nil || x.left != nil || x.right != nil || x.height != -1 || x.balance != -100 {
			t.Fatal("delete did not clear the removed node")
		}
	case 1:
		leftmost := x
		for leftmost.left != nil {
			leftmost = leftmost.left
		}
		if got := tr.deleteMin(pos); got != leftmost {
			t.Fatal("deleteMin returned the wrong identity")
		}
		result = ids[leftmost]
		removed = result
	case 2:
		tr.deleteSwap(pos)
	}
	checkDeletionOrder(t, tr.root, ids, removed, len(nodes)-1, op != 1)
	records := make([]string, 0, len(nodes)-1)
	for _, n := range nodes[1:] {
		records = append(records, fmt.Sprintf("%d,%d,%d,%d,%d", ids[n.left], ids[n.right], ids[n.parent], n.height, n.balance))
	}
	return fmt.Sprintf("%s|%d %d %s", input.String(), result, ids[tr.root], strings.Join(records, ";"))
}

func checkDeletionOrder(t *testing.T, root *node, ids map[*node]int, removed, size int, balanced bool) {
	next := 1
	var visit func(*node, *node) int
	visit = func(n, parent *node) int {
		if n == nil {
			return -1
		}
		if n.parent != parent {
			t.Fatal("incorrect parent after deletion")
		}
		left := visit(n.left, n)
		if next == removed {
			next++
		}
		if ids[n] != next {
			t.Fatalf("after deleting %d: encountered node %d, want %d", removed, ids[n], next)
		}
		next++
		right := visit(n.right, n)
		height, balance := max(left, right)+1, right-left
		if balanced && (int(n.height) != height || int(n.balance) != balance || balance < -1 || balance > 1) {
			t.Fatalf("node %d height/balance = %d/%d, expected AVL metadata %d/%d", ids[n], n.height, n.balance, height, balance)
		}
		return height
	}
	visit(root, nil)
	if next == removed {
		next++
	}
	if next != size+1 {
		t.Fatal("incorrect size after deletion")
	}
}
