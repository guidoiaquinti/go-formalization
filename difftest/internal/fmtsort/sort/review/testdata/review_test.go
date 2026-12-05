package fmtsort_test

import (
	"internal/fmtsort"
	"math"
	"reflect"
	"testing"
)

func TestGoLeanSortReview(t *testing.T) {
	nan := math.Float64frombits(0xfff8000000000037)
	input := reflect.ValueOf(map[float64]string{nan: "nan", -2: "negative", 8: "positive"})
	check := func(call func(reflect.Value) fmtsort.SortedMap) bool {
		got := call(input)
		if len(got) != 3 {
			return false
		}
		for i, want := range []struct {
			key   float64
			value string
		}{{nan, "nan"}, {-2, "negative"}, {8, "positive"}} {
			if math.Float64bits(got[i].Key.Float()) != math.Float64bits(want.key) ||
				got[i].Value.String() != want.value {
				return false
			}
		}
		return call(reflect.ValueOf(42)) == nil && call(reflect.ValueOf(map[float64]string(nil))) != nil
	}
	if !check(fmtsort.Sort) {
		t.Fatal("Sort did not preserve ordered key/value associations or empty-map result")
	}
	if check(func(input reflect.Value) fmtsort.SortedMap {
		result := fmtsort.Sort(input)
		if len(result) > 1 {
			result[0].Value, result[1].Value = result[1].Value, result[0].Value
		}
		return result
	}) {
		t.Fatal("control accepted sorting keys without preserving the associated values")
	}
}
