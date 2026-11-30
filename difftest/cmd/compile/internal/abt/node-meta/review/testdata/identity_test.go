package abt

import "testing"

func TestGoLeanABTNodeCopies(t *testing.T) {
	left, first := makeNode(1), makeNode(2)
	right, second := makeNode(3), makeNode(2)
	if first == second || first.height_ != 1 || first.data != nil || first.left != nil || first.right != nil {
		t.Fatal("makeNode did not create a fresh, empty leaf")
	}
	payload := 7
	first.left, first.right, first.height_, first.data = left, right, 2, &payload
	copied := first.copy()
	if copied == first || copied.left != left || copied.right != right || copied.data != &payload {
		t.Fatal("copy did not create a distinct outer node retaining the child and payload references")
	}
	copied.data = nil
	if first.data != &payload {
		t.Fatal("copy changed original node metadata")
	}
}
