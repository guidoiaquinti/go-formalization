package gob

import (
	"maps"
	"testing"
)

func TestGoLeanReviewMapTypeSafeString(t *testing.T) {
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
	seen := map[typeId]bool{root.Id: false, child.Id: false, tInt: true, -1: false}
	want := maps.Clone(seen)
	want[root.Id], want[child.Id] = true, true

	if got := root.safeString(seen); got != "map[map[int]string]Child" || !maps.Equal(seen, want) {
		t.Fatalf("first display = %q with seen map %v, want shared-child display and %v", got, seen, want)
	}
	if got := root.safeString(seen); got != "Root" || !maps.Equal(seen, want) {
		t.Fatalf("second display = %q with seen map %v, want root name and %v", got, seen, want)
	}
	defer func() {
		if recover() == nil {
			t.Fatal("assignment to a nil seen map did not panic")
		}
	}()
	root.safeString(nil)
}
