package token

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"testing"
)

func TestGoLeanTreeRotations(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_TREE_ROTATIONS"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		row, expected, _ := strings.Cut(scanner.Text(), "|")
		var op, side, mask, variant int
		if _, err := fmt.Sscan(row, &op, &side, &mask, &variant); err != nil {
			t.Fatal(err)
		}
		if got := rotation(op, side, mask, variant); got != expected {
			t.Fatalf("case [%s]: got %q, want %q", row, got, expected)
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
}

func rotation(op, side, mask, variant int) (output string) {
	defer func() {
		if p := recover(); p != nil {
			output = fmt.Sprint(p)
		}
	}()
	nodes := [8]*node{1: {}, 2: {}, 3: {}, 4: {}, 5: {}, 6: {}, 7: {}}
	x, y, parent, fresh := nodes[1], nodes[2], nodes[6], nodes[7]
	fresh.parent = parent
	var a, b, c *node
	if mask&1 != 0 {
		a = nodes[3]
	}
	if mask&2 != 0 {
		b = nodes[4]
	}
	if mask&4 != 0 {
		c = nodes[5]
	}
	tree := tree{root: x}
	if side == 1 {
		tree.root, parent.left, x.parent = parent, x, parent
	} else if side == 2 {
		tree.root, parent.right, x.parent = parent, x, parent
	}
	if op != 3 {
		x.left, x.right = a, y
		y.left, y.right = b, c
	} else {
		x.left, x.right = y, c
		y.left, y.right = a, b
	}
	y.parent = x
	if a != nil {
		if op == 3 {
			a.parent = y
		} else {
			a.parent = x
		}
	}
	if b != nil {
		b.parent = y
	}
	if c != nil {
		if op == 3 {
			c.parent = x
		} else {
			c.parent = y
		}
	}
	// Populate a coherent height/balance fixture independently of node.update.
	setHeight := func(n *node) {
		l, r := int32(-1), int32(-1)
		if n.left != nil {
			l = n.left.height
		}
		if n.right != nil {
			r = n.right.height
		}
		n.height, n.balance = 1+max(l, r), r-l
	}
	setHeight(y)
	setHeight(x)
	if variant == 1 {
		fresh = nil
	}
	id := func(value *node) int {
		for i, candidate := range nodes {
			if candidate == value {
				return i
			}
		}
		return -1
	}
	parentID := func(value *node) int {
		if value == nil {
			return 0
		}
		return id(value.parent)
	}
	before := x.parent
	switch op {
	case 0:
		tree.setRoot(fresh)
		return fmt.Sprintf("%d %d", id(tree.root), parentID(fresh))
	case 1:
		old := x
		if variant == 2 {
			old = nodes[7]
		}
		tree.replaceChild(before, old, fresh)
		return fmt.Sprintf("%d %d %d %d", id(tree.root), id(parent.left), id(parent.right), parentID(fresh))
	}
	var returned *node
	if op == 2 {
		returned = tree.rotateLeft(x)
	} else {
		returned = tree.rotateRight(x)
	}
	if a != nil && a.parent != x && op == 2 || a != nil && a.parent != y && op == 3 ||
		c != nil && c.parent != y && op == 2 || c != nil && c.parent != x && op == 3 {
		return "outer subtree parent changed"
	}
	middleParent := 2
	if b != nil {
		middleParent = id(b.parent)
	}
	return fmt.Sprintf("%d %d %d %d %d %d %d %d %d %d %d %d %d %d %d",
		id(returned), id(tree.root), id(parent.left), id(parent.right),
		id(x.parent), id(x.left), id(x.right), x.height, x.balance,
		id(y.parent), id(y.left), id(y.right), y.height, y.balance, middleParent)
}
