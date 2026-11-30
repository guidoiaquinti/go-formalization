package json

import (
	"reflect"
	"testing"
)

type goLeanReviewHasM interface{ M() }
type goLeanReviewHasN interface{ N() }
type goLeanReviewByPointer int

func (*goLeanReviewByPointer) M() {}

type goLeanReviewByValue int

func (goLeanReviewByValue) M() {}

type goLeanReviewNamedPointer *goLeanReviewByPointer

func TestGoLeanCastMetadataIndependent(t *testing.T) {
	pointer := reflect.TypeFor[goLeanReviewByPointer]()
	value := reflect.TypeFor[goLeanReviewByValue]()
	iface := reflect.TypeFor[goLeanReviewHasM]()
	other := reflect.TypeFor[goLeanReviewHasN]()
	namedPointer := reflect.TypeFor[goLeanReviewNamedPointer]()
	if !castableTo(pointer, iface) || castableTo(value, other) ||
		castableTo(reflect.PointerTo(value), iface) || castableTo(pointer, namedPointer) {
		t.Fatal("castability failed pointer method-set or pointer identity witness")
	}
	if need, ok := implements(pointer, iface); !need || !ok {
		t.Fatalf("pointer-only implementation = (%t,%t)", need, ok)
	}
	if need, ok := implements(value, iface); need || !ok {
		t.Fatalf("value implementation = (%t,%t)", need, ok)
	}
	if implementsAny(pointer) || implementsAny(pointer, other) || !implementsAny(pointer, other, iface) {
		t.Fatal("incorrect empty, nonmatching or matching interface search")
	}
	if !castableToFromAny(reflect.TypeFor[*any]()) || !castableToFromAny(reflect.TypeFor[*[]any]()) ||
		castableToFromAny(reflect.TypeFor[*int]()) || castableToFromAny(namedPointer) {
		t.Fatal("incorrect arbitrary-JSON source catalog")
	}
	assertCastableTo(iface, false)
	assertCastableTo(reflect.PointerTo(pointer), false)
	assertCastableTo(pointer, true)
	requirePanic := func(f func(), want string) {
		t.Helper()
		defer func() {
			if got := recover(); got != want {
				t.Fatalf("panic %q, want %q", got, want)
			}
		}()
		f()
	}
	requirePanic(func() { assertCastableTo(pointer, false) },
		"input type json.goLeanReviewByPointer must be an interface type or an unnamed pointer type")
	requirePanic(func() { assertCastableTo(namedPointer, true) },
		"input type json.goLeanReviewNamedPointer must be an interface type, an unnamed pointer type, or a non-pointer type")
	for _, ty := range []reflect.Type{pointer, reflect.TypeFor[[]byte](), iface} {
		v := newAddressableValue(ty)
		if v.Type() != ty || !v.forcedAddr || !v.CanAddr() || !v.IsZero() {
			t.Fatalf("unexpected addressable zero value for %v", ty)
		}
	}
	v := newAddressableValue(pointer)
	for i, target := range []reflect.Type{pointer, reflect.PointerTo(pointer), iface} {
		cast := v.castTo(target)
		if cast.Type() != target {
			t.Fatalf("cast type %v, want %v", cast.Type(), target)
		}
		var data reflect.Value
		switch i {
		case 0:
			data = cast
		case 1:
			data = cast.Elem()
		case 2:
			data = cast.Elem().Elem()
		}
		value := int64(i + 11)
		data.SetInt(value)
		if v.Int() != value {
			t.Fatalf("mutating cast %v did not mutate source", target)
		}
	}
}
