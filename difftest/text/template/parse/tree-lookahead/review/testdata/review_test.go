package parse

import "testing"

func TestGoLeanTreeLookaheadReview(t *testing.T) {
	first := item{pos: 17, val: "first"}
	second := item{pos: 31, val: "second"}
	buffered := func() Tree {
		return Tree{token: [3]item{second, first, {}}, peekCount: 2}
	}
	checkPeek := func(call func(*Tree) item) bool {
		tree := buffered()
		return call(&tree) == first && tree.peekCount == 2 && tree.next() == first
	}
	checkNext := func(call func(*Tree) item) bool {
		tree := buffered()
		return call(&tree) == first && tree.peekCount == 1 && tree.peek() == second
	}
	if !checkPeek((*Tree).peek) || checkPeek((*Tree).next) {
		t.Fatal("buffered peek consumed a token")
	}
	if !checkNext((*Tree).next) || checkNext((*Tree).peek) {
		t.Fatal("buffered next did not consume a token")
	}

	observe := func(call func(*Tree) item) (count int, panicked bool) {
		tree := &Tree{}
		defer func() { count, panicked = tree.peekCount, recover() != nil }()
		call(tree)
		return
	}
	if count, panicked := observe((*Tree).peek); !panicked || count != 1 {
		t.Fatalf("peek with missing lexer: count=%d panic=%t", count, panicked)
	}
	if count, panicked := observe((*Tree).next); !panicked || count != 0 {
		t.Fatalf("next with missing lexer: count=%d panic=%t", count, panicked)
	}
}
