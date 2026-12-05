package reflect_test

import (
	"reflect"
	"testing"
)

type independentToTypeLeft int
type independentToTypeRight int

func TestGoLeanToTypeControl(t *testing.T) {
	integer := reflect.TypeFor[int]()
	left := reflect.TypeFor[independentToTypeLeft]()
	right := reflect.TypeFor[independentToTypeRight]()
	tagged := func(tag string) reflect.Type {
		return reflect.StructOf([]reflect.StructField{{Name: "N", Type: integer, Tag: reflect.StructTag(tag)}})
	}
	one, two := tagged(`probe:"one"`), tagged(`probe:"two"`)
	if left == right || one == two || integer == left || tagged(`probe:"one"`) != one {
		t.Fatal("independent descriptor fixture identities invalid")
	}
	types := []reflect.Type{nil, integer, left, right, one, two, reflect.ArrayOf(0, left), reflect.ArrayOf(1, left), integer}
	for mode, want := range []int{0, 1, 6, 8} {
		failures := 0
		for _, input := range types {
			got, retained := reflect.GoLeanToType(input)
			switch mode {
			case 1:
				if input == nil {
					got = reflect.GoLeanControlTypedNilType()
				}
			case 2:
				if input != nil {
					got = integer
				}
			case 3:
				if input != nil {
					got = nil
				}
			}
			match := retained && input == got
			if input != nil && got != nil {
				kind := reflect.TypeOf(got)
				match = match && kind.Kind() == reflect.Pointer && kind.Elem().Name() == "rtype" && kind.Elem().PkgPath() == "reflect"
			}
			if !match {
				failures++
				if mode == 0 {
					t.Logf("descriptor %v: identity match=%t, retained=%t", input, input == got, retained)
				}
			}
		}
		if failures != want {
			t.Errorf("mode %d: %d failures, want %d", mode, failures, want)
		}
	}
}
