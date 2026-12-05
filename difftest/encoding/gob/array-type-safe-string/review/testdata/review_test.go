package gob

import (
	"maps"
	"testing"
)

func TestGoLeanReviewArraySeen(t *testing.T) {
	outer := newArrayType("reviewGobSeenOuter")
	inner := newArrayType("reviewGobSeenInner")
	typeLock.Lock()
	setTypeId(outer)
	setTypeId(inner)
	outer.init(inner, 3)
	inner.init(outer, 2)
	typeLock.Unlock()

	seen := map[typeId]bool{outer.Id: false, tInt: false, -1: true}
	wantMap := map[typeId]bool{outer.Id: true, inner.Id: true, tInt: false, -1: true}
	if got, want := outer.safeString(seen), "[3][2]reviewGobSeenOuter"; got != want || !maps.Equal(seen, wantMap) {
		t.Fatalf("first render got %q and %v, want %q and %v", got, seen, want, wantMap)
	}
	if got := outer.safeString(seen); got != outer.Name || !maps.Equal(seen, wantMap) {
		t.Fatalf("second render got %q and %v, want %q and %v", got, seen, outer.Name, wantMap)
	}
}
