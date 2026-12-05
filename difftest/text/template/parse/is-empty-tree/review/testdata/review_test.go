package parse

import "testing"

func TestGoLeanEmptyTreeReview(t *testing.T) {
	var invalid *TextNode
	forward := &ListNode{Nodes: []Node{&ActionNode{}, invalid}}
	reverse := &ListNode{Nodes: []Node{invalid, &ActionNode{}}}
	observe := func(call func() bool) (empty, panicked bool) {
		defer func() { panicked = recover() != nil }()
		return call(), false
	}
	if empty, panicked := observe(func() bool { return IsEmptyTree(forward) }); empty || panicked {
		t.Fatal("a nonempty child must stop traversal before a later panic")
	}
	if _, panicked := observe(func() bool { return IsEmptyTree(reverse) }); !panicked {
		t.Fatal("an earlier panic must propagate before visiting a nonempty child")
	}
	if _, panicked := observe(func() bool {
		empty := true
		for _, child := range forward.Nodes {
			empty = IsEmptyTree(child) && empty
		}
		return empty
	}); !panicked {
		t.Fatal("control failed to distinguish evaluating every child")
	}
	if !IsEmptyTree(&TextNode{Text: []byte("\u00a0\t")}) ||
		IsEmptyTree(&TextNode{Text: []byte("\xff")}) {
		t.Fatal("text classification differs for Unicode whitespace or malformed UTF-8")
	}
}
