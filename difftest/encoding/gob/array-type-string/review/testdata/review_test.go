package gob

import "testing"

func TestGoLeanReviewArrayCycle(t *testing.T) {
	// Register both IDs before filling either link so the formatter receives
	// a resolved descriptor graph.
	outer := newArrayType("reviewGobArrayOuter")
	inner := newArrayType("reviewGobArrayInner")
	typeLock.Lock()
	setTypeId(outer)
	setTypeId(inner)
	outer.init(inner, 2)
	inner.init(outer, 3)
	typeLock.Unlock()
	if outer.Id == inner.Id || outer.Elem.gobType() != inner || inner.Elem.gobType() != outer {
		t.Fatal("expected a cycle through two distinct array descriptors")
	}
	for range 2 {
		if got, want := outer.string(), "[2][3]reviewGobArrayOuter"; got != want {
			t.Fatalf("arrayType.string() = %q, want %q", got, want)
		}
	}
}
