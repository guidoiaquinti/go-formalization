package parse

import "testing"

func TestGoLeanTreeNonSpaceReview(t *testing.T) {
	space := item{typ: itemSpace, val: " "}
	literal := item{typ: itemText, val: " "}
	tail := item{typ: itemEOF}
	buffered := func() Tree {
		return Tree{token: [3]item{tail, literal, space}, peekCount: 3}
	}
	checkNext := func(call func(*Tree) item) bool {
		tree := buffered()
		return call(&tree) == literal && tree.peekCount == 1 && tree.next() == tail
	}
	checkPeek := func(call func(*Tree) item) bool {
		tree := buffered()
		return call(&tree) == literal && tree.peekCount == 2 &&
			tree.next() == literal && tree.next() == tail
	}
	if !checkNext((*Tree).nextNonSpace) || checkNext((*Tree).next) {
		t.Fatal("nextNonSpace control failed to distinguish skipping the space token")
	}
	if !checkPeek((*Tree).peekNonSpace) || checkPeek((*Tree).nextNonSpace) {
		t.Fatal("peekNonSpace control failed to distinguish restoring the non-space token")
	}
	tree := &Tree{token: [3]item{space}, peekCount: 1}
	panicked := func() (panicked bool) {
		defer func() { panicked = recover() != nil }()
		tree.peekNonSpace()
		return false
	}()
	if !panicked || tree.peekCount != 0 {
		t.Fatal("peekNonSpace restored lookahead after a failed fetch")
	}
}
