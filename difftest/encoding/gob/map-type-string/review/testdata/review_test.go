package gob

import "testing"

func TestGoLeanReviewMapTypeString(t *testing.T) {
	typeLock.Lock()
	defer typeLock.Unlock()

	original := idToTypeSlice
	defer func() {
		clear(idToTypeSlice[len(original):])
		idToTypeSlice = original
	}()

	root, child := newMapType("Root"), newMapType("Child")
	child.init(tInt.gobType(), tString.gobType())
	root.init(child, child)
	const shared = "map[map[int]string]Child"
	for range 2 {
		if got := root.string(); got != shared {
			t.Fatalf("shared child = %q, want %q", got, shared)
		}
	}

	root.init(tString.gobType(), child)
	child.init(tInt.gobType(), root)
	const mutual = "map[string]map[int]Root"
	if got := root.string(); got != mutual {
		t.Fatalf("mutual cycle = %q, want %q", got, mutual)
	}
}
