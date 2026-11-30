package json

import (
	"encoding/json/internal"
	"reflect"
	"testing"
)

type goLeanReviewPointerSlice []int
type goLeanReviewPointerSliceAlias = []int

func TestGoLeanPointerTrackingIndependent(t *testing.T) {
	backing := make([]int, 5)
	short := reflect.ValueOf(backing[:2:3])
	alias := reflect.ValueOf(goLeanReviewPointerSliceAlias(backing[:2:5]))
	long := reflect.ValueOf(backing[:3])
	named := reflect.ValueOf(goLeanReviewPointerSlice(backing[:2]))
	zero := reflect.ValueOf(backing[:0])
	nilSlice := reflect.ValueOf([]int(nil))
	nilMap := reflect.ValueOf(map[int]int(nil))
	nilPointer := reflect.ValueOf((*int)(nil))
	address := short.UnsafePointer()
	sliceType := reflect.TypeFor[[]int]()
	shortKey := typedPointer{sliceType, address, 2}
	longKey := typedPointer{sliceType, address, 3}
	namedKey := typedPointer{reflect.TypeFor[goLeanReviewPointerSlice](), address, 2}
	zeroKey := typedPointer{sliceType, address, 0}
	nilKey := typedPointer{sliceType, nilSlice.UnsafePointer(), 0}
	mapKey := typedPointer{reflect.TypeFor[map[int]int](), nilMap.UnsafePointer(), 0}
	pointerKey := typedPointer{reflect.TypeFor[*int](), nilPointer.UnsafePointer(), 0}

	var seen seenPointers
	assertKeys := func(state seenPointers, want ...typedPointer) {
		t.Helper()
		if len(state) != len(want) {
			t.Fatalf("got %d keys, want %d", len(state), len(want))
		}
		for _, key := range want {
			if _, ok := state[key]; !ok {
				t.Fatalf("missing key %#v", key)
			}
		}
	}
	visit := func(v reflect.Value, want error) {
		t.Helper()
		if got := visitPointer(&seen, v); got != want {
			t.Fatalf("visit %v got %v, want %v", v.Type(), got, want)
		}
	}
	leavePointer(&seen, short)
	if seen != nil {
		t.Fatal("leaving a nil map initialized it")
	}
	visit(short, nil)
	sameMap := seen
	visit(alias, internal.ErrCycle)
	assertKeys(sameMap, shortKey)
	visit(long, nil)
	visit(named, nil)
	visit(zero, nil)
	visit(nilSlice, nil)
	visit(nilMap, nil)
	visit(nilPointer, nil)
	assertKeys(sameMap, shortKey, longKey, namedKey, zeroKey, nilKey, mapKey, pointerKey)
	leavePointer(&seen, alias)
	leavePointer(&seen, alias)
	assertKeys(sameMap, longKey, namedKey, zeroKey, nilKey, mapKey, pointerKey)
	visit(short, nil)
	assertKeys(sameMap, shortKey, longKey, namedKey, zeroKey, nilKey, mapKey, pointerKey)
	for _, value := range []reflect.Value{alias, long, named, zero, nilSlice, nilMap, nilPointer} {
		leavePointer(&seen, value)
	}
	assertKeys(sameMap)
	if seen == nil {
		t.Fatal("final deletion made the allocated map nil")
	}
}
