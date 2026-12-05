package reflect_test

import (
	"reflect"
	"testing"
)

func TestGoLeanCanRangeFuncReview(t *testing.T) {
	type callback func(int, string) bool
	type definedBool bool
	cases := []struct {
		typ   reflect.Type
		yield uint16
		want  bool
	}{
		{reflect.TypeFor[func(callback)](), 2, true},
		{reflect.TypeFor[func(callback)](), 1, false},
		{reflect.TypeFor[func(func(int, string) definedBool)](), 2, false},
		{reflect.TypeFor[func(func(int, ...string) bool)](), 2, false},
		{reflect.TypeFor[func(...callback)](), 1, false},
		{reflect.TypeFor[func(callback) int](), 2, false},
		{reflect.TypeFor[func(func() bool)](), 0, true},
		{reflect.TypeFor[func(bool)](), 0, false},
		{reflect.TypeFor[int](), 0, false},
	}
	for _, c := range cases {
		if got := reflect.GoLeanCanRangeFunc(c.typ, c.yield); got != c.want {
			t.Fatalf("canRangeFunc(%v, %d) = %t, want %t", c.typ, c.yield, got, c.want)
		}
	}
	t.Log("Nine callback signature controls distinguish named callbacks, exact bool and variadic rejection.")
}
