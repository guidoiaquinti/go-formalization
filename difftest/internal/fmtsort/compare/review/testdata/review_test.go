package fmtsort_test

import (
	"internal/fmtsort"
	"reflect"
	"testing"
)

func TestGoLeanNilCompareReview(t *testing.T) {
	var emptyInterface any
	var typedNilInterface any = (*int)(nil)
	a, b := reflect.ValueOf(&emptyInterface).Elem(), reflect.ValueOf(&typedNilInterface).Elem()
	type compareNil func(reflect.Value, reflect.Value) (int, bool)
	check := func(call compareNil) bool {
		for _, trial := range []struct {
			left, right reflect.Value
			order       int
			handled     bool
		}{{a, b, -1, true}, {b, a, 1, true}, {a, a, 0, true}, {b, b, 0, false}} {
			order, handled := call(trial.left, trial.right)
			if order != trial.order || handled != trial.handled {
				return false
			}
		}
		return true
	}
	if !check(fmtsort.GoLeanNilCompare) {
		t.Fatal("nilCompare lost nil ordering or handled a pair of nonnil values")
	}
	if check(func(a, b reflect.Value) (int, bool) {
		return fmtsort.GoLeanNilCompare(b, a)
	}) {
		t.Fatal("control accepted reversed ordering")
	}
}
