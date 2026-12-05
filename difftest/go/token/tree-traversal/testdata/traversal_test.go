package token

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanTreeTraversal(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_TREE_TRAVERSAL"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		row, expected, _ := strings.Cut(scanner.Text(), "|")
		var mask, current, located, parent, left, kind, stop int
		if _, err := fmt.Sscan(row, &mask, &current, &located, &parent, &left, &kind, &stop); err != nil {
			t.Fatal(err)
		}
		if got := observeTraversal(mask, current, located, parent, left, kind, stop); got != expected {
			t.Fatalf("case [%s]: got %q, want %q", row, got, expected)
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
}

func observeTraversal(mask, current, located, parent, left, kind, stop int) string {
	nodes := [8]*node{}
	for i := 1; i < len(nodes); i++ {
		nodes[i] = &node{file: &File{base: i}}
	}
	set := func(parent, child int, left bool) {
		nodes[child].parent = nodes[parent]
		if left {
			nodes[parent].left = nodes[child]
		} else {
			nodes[parent].right = nodes[child]
		}
	}
	set(4, 2, true)
	set(4, 6, false)
	for i, child := range []int{1, 3, 5, 7} {
		if mask&(1<<i) != 0 {
			p := 2
			if i >= 2 {
				p = 6
			}
			set(p, child, i%2 == 0)
		}
	}
	var tree tree
	if kind != 1 {
		tree.root = nodes[4]
	}
	id := func(node *node) int {
		if node == nil {
			return 0
		}
		return node.file.base
	}
	next := 0
	if current != 0 {
		next = id(nodes[current].next())
	}
	var link **node
	ancestor := nodes[parent]
	switch {
	case parent == 0:
		link = &tree.root
	case left == 1:
		link = &ancestor.left
	default:
		link = &ancestor.right
	}
	if *link != nodes[located] {
		return "invalid test link"
	}
	after := id(tree.nextAfter(link, ancestor))
	return fmt.Sprintf("%d %d %s", next, after, collectTraversal(&tree, kind, stop))
}

func collectTraversal(t *tree, kind, stop int) string {
	if kind == 2 {
		t = nil
	}
	var visited []string
	t.all()(func(file *File) bool {
		visited = append(visited, strconv.Itoa(file.base))
		return len(visited)-1 != stop
	})
	return "[" + strings.Join(visited, ",") + "]"
}
