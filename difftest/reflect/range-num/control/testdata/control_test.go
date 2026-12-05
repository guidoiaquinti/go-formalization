package reflect_test

import (
	"iter"
	"reflect"
	"slices"
	"testing"
)

type reviewerInt8 int8

type sample struct {
	bound  int64
	target reflect.Type
	budget int
	want   []int64
	kind   reflect.Type
}

func TestGoLeanRangeNumControl(t *testing.T) {
	builtin := reflect.TypeFor[int8]()
	named := reflect.TypeFor[reviewerInt8]()
	other := reflect.TypeFor[int16]()
	fixtures := []sample{
		{-255, builtin, 2, []int64{0}, builtin},
		{-129, named, 1, []int64{0, 1}, named},
		{128, builtin, 2, nil, builtin},
		{256, builtin, 2, nil, builtin},
		{257, other, 2, []int64{0}, builtin},
		{3, builtin, 3, []int64{0, 1, 2}, builtin},
		{3, named, 0, []int64{0}, named},
	}
	type factory func(int64, reflect.Type) iter.Seq[reflect.Value]
	broken := func(mutation string) factory {
		return func(n int64, target reflect.Type) iter.Seq[reflect.Value] {
			return func(yield func(reflect.Value) bool) {
				bound := int64(int8(n))
				if mutation == "skip narrowing" {
					bound = n
				}
				for i := int64(0); i < bound; i++ {
					v := reflect.ValueOf(int8(i))
					if (target.PkgPath() != "" && mutation != "omit conversion") ||
						mutation == "always convert" {
						v = v.Convert(target)
					}
					if !yield(v) {
						if mutation == "yield again after false" && i+1 < bound {
							yield(v)
						}
						return
					}
				}
			}
		}
	}
	for _, control := range []struct {
		name       string
		run        factory
		mismatches int
	}{
		{"pinned helper", reflect.GoLeanRangeNum[int8, int64], 0},
		{"skip narrowing", broken("skip narrowing"), 5},
		{"omit conversion", broken("omit conversion"), 2},
		{"always convert", broken("always convert"), 1},
		{"yield again after false", broken("yield again after false"), 2},
	} {
		t.Run(control.name, func(t *testing.T) {
			mismatches := 0
			for _, fixture := range fixtures {
				var seen []int64
				typeMatches := true
				control.run(fixture.bound, fixture.target)(func(v reflect.Value) bool {
					typeMatches = typeMatches && v.Type() == fixture.kind
					seen = append(seen, v.Int())
					return len(seen) <= fixture.budget
				})
				if !typeMatches || !slices.Equal(seen, fixture.want) {
					mismatches++
				}
			}
			if mismatches != control.mismatches {
				t.Fatalf("mismatches = %d, want %d", mismatches, control.mismatches)
			}
		})
	}
}
