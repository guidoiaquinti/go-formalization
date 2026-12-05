package gob

import (
	"reflect"
	"testing"
)

type leanReviewLookupInt int

func TestGoLeanLookupTypeInfoReview(t *testing.T) {
	savedInit, savedPublished := typeInfoMapInit, typeInfoMap.Load()
	t.Cleanup(func() {
		typeInfoMapInit = savedInit
		typeInfoMap.Store(savedPublished)
	})
	named, underlying := reflect.TypeFor[leanReviewLookupInt](), reflect.TypeFor[int]()
	first, second := &typeInfo{id: 7}, &typeInfo{id: 7}
	published := map[reflect.Type]*typeInfo{named: first, underlying: second, nil: first}
	check := func(key reflect.Type, want *typeInfo) {
		t.Helper()
		if got := lookupTypeInfo(key); got != want {
			t.Fatalf("lookupTypeInfo(%v) returned %p, want %p", key, got, want)
		}
	}
	typeInfoMap.Store(published)
	typeInfoMapInit = map[reflect.Type]*typeInfo{}
	check(named, nil)
	check(nil, nil)
	typeInfoMapInit = map[reflect.Type]*typeInfo{named: second, underlying: nil, nil: second}
	check(named, second)
	check(underlying, nil)
	check(nil, second)
	typeInfoMapInit = nil
	check(named, first)
	check(underlying, second)
	check(nil, first)
	typeInfoMap.Store(map[reflect.Type]*typeInfo{named: second})
	check(named, second)
	check(underlying, nil)
	typeInfoMap.Store(map[reflect.Type]*typeInfo(nil))
	check(named, nil)
	check(nil, nil)
	t.Log("12 independent map precedence, key identity and snapshot comparisons passed")
}
