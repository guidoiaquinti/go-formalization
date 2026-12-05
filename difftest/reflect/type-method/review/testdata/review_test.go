package reflect_test

import (
	"reflect"
	"testing"
)

type typeMethodReviewValue int

func (v *typeMethodReviewValue) Read(label string, values ...int) (string, int) {
	sum := int(*v)
	for _, x := range values {
		sum += x
	}
	return label, sum
}

type typeMethodReviewPromoted struct{ *typeMethodReviewValue }
type typeMethodReviewInterface interface {
	Read(string, ...int) (string, int)
}

func TestGoLeanReviewTypeMethod(t *testing.T) {
	value := typeMethodReviewValue(13)
	receiver := typeMethodReviewPromoted{&value}
	concrete := reflect.TypeFor[typeMethodReviewPromoted]()
	iface := reflect.TypeFor[typeMethodReviewInterface]()
	got := reflect.GoLeanRtypeMethod(concrete, 0)
	wantType := reflect.TypeFor[func(typeMethodReviewPromoted, string, ...int) (string, int)]()
	if got.Name != "Read" || got.Index != 0 || got.PkgPath != "" || got.Type != wantType ||
		!got.Func.IsValid() || got.Func.Type() != wantType {
		t.Fatalf("concrete method: %+v", got)
	}
	f := got.Func.Interface().(func(typeMethodReviewPromoted, string, ...int) (string, int))
	if label, total := f(receiver, "case", 1, 4); label != "case" || total != 18 {
		t.Fatalf("call result: %q, %d", label, total)
	}
	delegated := reflect.GoLeanRtypeMethod(iface, 0)
	if delegated.Type != reflect.TypeFor[func(string, ...int) (string, int)]() ||
		delegated.Func.IsValid() || delegated.Name != "Read" || delegated.Index != 0 || delegated.PkgPath != "" {
		t.Fatalf("interface method: %+v", delegated)
	}
	for _, i := range []int{-1, 1} {
		if got := reflect.GoLeanRtypeMethod(iface, i); got != (reflect.Method{}) {
			t.Fatalf("interface index %d: %+v", i, got)
		}
		func() {
			defer func() {
				if raised := recover(); raised != "reflect: Method index out of range" {
					t.Fatalf("concrete index %d: panic %v", i, raised)
				}
			}()
			reflect.GoLeanRtypeMethod(concrete, i)
		}()
	}
	if wantType == reflect.TypeFor[func(string, ...int) (string, int)]() ||
		wantType == reflect.TypeFor[func(typeMethodReviewPromoted, string, []int) (string, int)]() ||
		wantType == reflect.TypeFor[func(typeMethodReviewPromoted, string, ...int) (int, string)]() {
		t.Fatal("mutation unexpectedly preserved the signature")
	}
	t.Log("6 lookups passed; concrete signature rejects omitted receiver, fixed arity, and reversed results")
}
