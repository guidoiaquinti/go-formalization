package reflect_test

import (
	"reflect"
	"testing"
	"unsafe"
)

type independentNamedLeaf struct {
	Pad    byte
	Goal   int `lookup:"goal"`
	hidden string
}
type independentNamedHop struct{ independentNamedLeaf }
type independentNamedLong struct{ *independentNamedHop }
type independentNamedRoot struct {
	Prefix byte
	independentNamedLong
}
type independentNamedDirect struct {
	independentNamedLong
	Goal bool
}
type independentNamedLeft struct{ independentNamedLeaf }
type independentNamedRight struct{ *independentNamedLeaf }
type independentNamedDiamond struct {
	independentNamedLeft
	independentNamedRight
	independentNamedRoot
}
type independentNamedBlank struct {
	_ byte
	_ uint16
}

func TestGoLeanStructFieldByNameControl(t *testing.T) {
	var leaf independentNamedLeaf
	var direct independentNamedDirect
	plain := reflect.TypeFor[independentNamedRoot]()
	diamond := reflect.TypeFor[independentNamedDiamond]()
	pkg := plain.PkgPath()
	promoted := reflect.StructField{Name: "Goal", Type: reflect.TypeFor[int](), Tag: `lookup:"goal"`,
		Offset: unsafe.Offsetof(leaf.Goal), Index: []int{1, 0, 0, 1}}
	hidden := reflect.StructField{Name: "hidden", Type: reflect.TypeFor[string](), PkgPath: pkg,
		Offset: unsafe.Offsetof(leaf.hidden), Index: []int{1, 0, 0, 2}}
	fixtures := []struct {
		typ      reflect.Type
		query    string
		expected *reflect.StructField
	}{
		{plain, "Goal", &promoted},
		{plain, "hidden", &hidden},
		{plain, "", nil},
		{plain, "Go", nil},
		{plain, "goal", nil},
		{diamond, "Goal", nil},
		{diamond, "hidden", nil},
		{reflect.TypeFor[independentNamedDirect](), "Goal", &reflect.StructField{
			Name: "Goal", Type: reflect.TypeFor[bool](), Offset: unsafe.Offsetof(direct.Goal), Index: []int{1}}},
		{reflect.TypeFor[independentNamedBlank](), "_", &reflect.StructField{
			Name: "_", PkgPath: pkg, Type: reflect.TypeFor[byte](), Index: []int{0}}},
	}
	probe := func(typ reflect.Type, name string, mode int) (reflect.StructField, bool) {
		field, ok := reflect.GoLeanStructFieldByName(typ, name)
		if ok && len(field.Index) > 1 {
			if mode == 1 {
				return reflect.StructField{}, false
			}
			if mode == 2 {
				field.Index = []int{field.Index[len(field.Index)-1]}
			}
		}
		if mode == 3 && typ == diamond && name == "Goal" {
			field = typ.FieldByIndex([]int{0, 0, 1})
			field.Index = []int{0, 0, 1}
			return field, true
		}
		return field, ok
	}
	for mode, want := range []int{0, 2, 2, 1} {
		failures := 0
		for _, w := range fixtures {
			got, ok := probe(w.typ, w.query, mode)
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
					t.Logf("%v query %q: got %+v %t, want %+v", w.typ, w.query, got, ok, w.expected)
				}
			}
		}
		if failures != want {
			t.Errorf("mode %d: %d failures, want %d", mode, failures, want)
		}
	}
}
