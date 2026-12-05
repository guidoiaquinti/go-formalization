package gob

import (
	"reflect"
	"testing"
)

type leanReviewAllocRecord struct {
	Number int
	Bytes  [2]byte
}
type leanReviewAllocMarker interface{ marker() }
type leanReviewAllocZero [0]uint64
type leanReviewAllocValue struct{}

func (*leanReviewAllocValue) marker() {}

func TestGoLeanAllocValueReview(t *testing.T) {
	check := func(typ reflect.Type) reflect.Value {
		t.Helper()
		value := allocValue(typ)
		if value.Type() != typ || !value.IsZero() || !value.CanAddr() ||
			!value.CanSet() || !value.CanInterface() {
			t.Fatalf("allocation for %v has invalid type, zero value or permissions", typ)
		}
		return value
	}
	record := reflect.TypeFor[leanReviewAllocRecord]()
	first := check(record)
	second := check(record)
	first.Field(0).SetInt(71)
	third := check(record)
	second.Field(1).Index(0).SetUint(0xa5)
	if first.Addr().Interface() == second.Addr().Interface() || first.Addr().Interface() == third.Addr().Interface() ||
		second.Addr().Interface() == third.Addr().Interface() ||
		first.Interface() != (leanReviewAllocRecord{Number: 71}) ||
		second.Interface() != (leanReviewAllocRecord{Bytes: [2]byte{0xa5, 0}}) || !third.IsZero() {
		t.Fatal("live composite allocations reused storage or leaked writes")
	}

	iface := reflect.TypeFor[leanReviewAllocMarker]()
	slot := check(iface)
	other := check(iface)
	slot.Set(reflect.ValueOf((*leanReviewAllocValue)(nil)))
	if slot.IsNil() || !other.IsNil() || slot.Addr().Interface() == other.Addr().Interface() {
		t.Fatal("named interface allocation lost typed nil or shared storage")
	}

	zeroSize := reflect.TypeFor[leanReviewAllocZero]()
	check(zeroSize).Set(reflect.ValueOf(leanReviewAllocZero{}))

	var recovered any
	func() {
		defer func() { recovered = recover() }()
		allocValue(nil)
	}()
	if recovered == nil {
		t.Fatal("nil type returned normally")
	}
	t.Log("seven independent allocation, storage, and panic cases passed")
}
