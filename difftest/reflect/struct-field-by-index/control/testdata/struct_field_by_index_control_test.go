package reflect_test

import (
	"reflect"
	"slices"
	"testing"
	"unsafe"
)

type independentIndexLeaf struct {
	Lead   byte
	hidden uint16 `item:"one"`
}
type independentIndexPointer *independentIndexLeaf
type independentIndexMiddle struct {
	Flag   bool
	Branch independentIndexPointer
	Double **independentIndexLeaf
	Count  int
}
type independentIndexRoot struct {
	Head byte
	Next *independentIndexMiddle
}

func TestGoLeanStructFieldByIndexControl(t *testing.T) {
	var root independentIndexRoot
	var middle independentIndexMiddle
	var leaf independentIndexLeaf
	typ := reflect.TypeFor[independentIndexRoot]()
	const bounds = "reflect: Field index out of bounds"
	fixtures := []struct {
		path     []int
		expected reflect.StructField
		fault    string
	}{
		{nil, reflect.StructField{Type: typ}, ""},
		{[]int{}, reflect.StructField{Type: typ}, ""},
		{[]int{1}, reflect.StructField{Name: "Next", Type: reflect.TypeFor[*independentIndexMiddle](),
			Offset: unsafe.Offsetof(root.Next), Index: []int{1}}, ""},
		{[]int{1, 1}, reflect.StructField{Name: "Branch", Type: reflect.TypeFor[independentIndexPointer](),
			Offset: unsafe.Offsetof(middle.Branch), Index: []int{1}}, ""},
		{[]int{1, 1, 1}, reflect.StructField{Name: "hidden", Type: reflect.TypeFor[uint16](),
			Offset: unsafe.Offsetof(leaf.hidden), Index: []int{1}, PkgPath: typ.PkgPath(), Tag: `item:"one"`}, ""},
		{[]int{1, 1, 0}, reflect.StructField{Name: "Lead", Type: reflect.TypeFor[byte](),
			Offset: unsafe.Offsetof(leaf.Lead), Index: []int{0}}, ""},
		{[]int{1, 2, 0}, reflect.StructField{}, "reflect: Field of non-struct type " + reflect.TypeFor[**independentIndexLeaf]().String()},
		{[]int{1, 3, -1}, reflect.StructField{}, "reflect: Field of non-struct type int"},
		{[]int{-1, 0}, reflect.StructField{}, bounds},
		{[]int{1, 4, 0}, reflect.StructField{}, bounds},
		{[]int{1, 1, 2}, reflect.StructField{}, bounds},
	}
	probe := func(mode int, path []int) (result reflect.StructField, panicValue any) {
		defer func() { panicValue = recover() }()
		if mode == 1 && len(path) > 1 {
			return reflect.GoLeanStructFieldByIndex(typ, path[:1]), nil
		}
		result = reflect.GoLeanStructFieldByIndex(typ, path)
		if len(path) > 1 {
			switch mode {
			case 2:
				result.Offset += unsafe.Offsetof(root.Next)
			case 3:
				result.Index = slices.Clone(path)
			}
		}
		if mode == 4 && len(path) == 0 {
			result.Name = "unexpected"
		}
		return result, nil
	}
	for mode, want := range []int{0, 7, 3, 3, 2} {
		failures := 0
		for _, fixture := range fixtures {
			got, raised := probe(mode, fixture.path)
			ok := raised == nil && reflect.DeepEqual(got, fixture.expected)
			if fixture.fault != "" {
				ok = raised == fixture.fault
			}
			if !ok {
				failures++
				if mode == 0 {
					t.Logf("%v: got %+v and %v, want %+v and %q", fixture.path, got, raised, fixture.expected, fixture.fault)
				}
			}
		}
		if failures != want {
			t.Errorf("mode %d: got %d failures, want %d", mode, failures, want)
		}
	}
}
