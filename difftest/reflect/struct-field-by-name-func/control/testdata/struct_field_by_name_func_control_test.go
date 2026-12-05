package reflect_test

import (
	"reflect"
	"slices"
	"testing"
	"unsafe"
)

type independentPredicateLeaf struct {
	Pad    byte
	X      int `lookup:"x"`
	Y      bool
	hidden string
}
type independentPredicateHop struct{ independentPredicateLeaf }
type independentPredicateDeep struct {
	Head byte
	*independentPredicateHop
}
type independentPredicateShallow struct {
	independentPredicateDeep
	Y string
}
type independentPredicateOther struct{ *independentPredicateLeaf }
type independentPredicateDiamond struct {
	independentPredicateHop
	independentPredicateOther
	independentPredicateDeep
}
type independentPredicateBlank struct {
	_ byte
	_ int
}

func TestGoLeanStructFieldByNameFuncControl(t *testing.T) {
	var leaf independentPredicateLeaf
	var shallow independentPredicateShallow
	direct := reflect.TypeFor[independentPredicateLeaf]()
	deep := reflect.TypeFor[independentPredicateDeep]()
	diamond := reflect.TypeFor[independentPredicateDiamond]()
	pkg := direct.PkgPath()
	xField := reflect.StructField{Name: "X", Type: reflect.TypeFor[int](), Tag: `lookup:"x"`,
		Offset: unsafe.Offsetof(leaf.X), Index: []int{1, 0, 1}}
	hiddenField := reflect.StructField{Name: "hidden", Type: reflect.TypeFor[string](), PkgPath: pkg,
		Offset: unsafe.Offsetof(leaf.hidden), Index: []int{1, 0, 3}}
	shallowField := reflect.StructField{Name: "Y", Type: reflect.TypeFor[string](),
		Offset: unsafe.Offsetof(shallow.Y), Index: []int{1}}
	fixtures := []struct {
		typ        reflect.Type
		names      []string
		expected   *reflect.StructField
		suppressed []int
	}{
		{deep, []string{"X"}, &xField, nil},
		{deep, []string{"hidden"}, &hiddenField, nil},
		{deep, []string{"X", "Y"}, nil, []int{1, 0, 1}},
		{direct, []string{"X", "Y"}, nil, []int{1}},
		{reflect.TypeFor[independentPredicateShallow](), []string{"X", "Y"}, &shallowField, nil},
		{diamond, []string{"X"}, nil, []int{0, 0, 1}},
		{reflect.TypeFor[independentPredicateBlank](), []string{"_"}, nil, []int{0}},
		{deep, nil, nil, nil},
		{reflect.TypeFor[struct{}](), []string{"X"}, nil, nil},
	}
	for mode, want := range []int{0, 2, 2, 4} {
		failures := 0
		for _, w := range fixtures {
			predicate := func(name string) bool { return slices.Contains(w.names, name) }
			got, ok := reflect.GoLeanStructFieldByNameFunc(w.typ, predicate)
			if ok && len(got.Index) > 1 {
				if mode == 1 {
					got, ok = reflect.StructField{}, false
				}
				if mode == 2 {
					got.Index = []int{got.Index[len(got.Index)-1]}
				}
			}
			if mode == 3 && !ok && w.suppressed != nil {
				got = w.typ.FieldByIndex(w.suppressed)
				got.Index = slices.Clone(w.suppressed)
				ok = true
			}
			match := false
			if w.expected == nil {
				match = !ok && reflect.DeepEqual(got, reflect.StructField{})
			}
			if w.expected != nil {
				match = ok && reflect.DeepEqual(got, *w.expected)
			}
			if !match {
				failures++
				if mode == 0 {
					t.Logf("%v predicate %v: got %+v %t, want %+v", w.typ, w.names, got, ok, w.expected)
				}
			}
		}
		if failures != want {
			t.Errorf("mode %d: %d failures, want %d", mode, failures, want)
		}
	}
}
