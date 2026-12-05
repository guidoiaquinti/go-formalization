package gob

import (
	"maps"
	"reflect"
	"testing"
)

type reviewSafeSliceInner []int16
type reviewSafeSliceOuter []reviewSafeSliceInner

func TestGoLeanReviewSliceSeen(t *testing.T) {
	descriptor := func(rt reflect.Type) *sliceType {
		t.Helper()
		info, err := getTypeInfo(userType(rt))
		if err != nil {
			t.Fatal(err)
		}
		desc, ok := info.id.gobType().(*sliceType)
		if !ok {
			t.Fatalf("%v has no slice descriptor", rt)
		}
		return desc
	}
	inner := descriptor(reflect.TypeFor[reviewSafeSliceInner]())
	outer := descriptor(reflect.TypeFor[reviewSafeSliceOuter]())
	if outer.Elem != inner.Id {
		t.Fatal("outer slice does not reference the registered inner descriptor")
	}
	seen := map[typeId]bool{outer.Id: false, inner.Id: true, tInt: false, -1: false}
	want := maps.Clone(seen)
	want[outer.Id] = true
	if got := outer.safeString(seen); got != "[]reviewSafeSliceInner" || !maps.Equal(seen, want) {
		t.Fatalf("first call = %q and %v, want the inner display and %v", got, seen, want)
	}
	if got := outer.safeString(seen); got != "reviewSafeSliceOuter" || !maps.Equal(seen, want) {
		t.Fatalf("second call = %q and %v, want the outer display and %v", got, seen, want)
	}
}
