package reflect_test

import (
	"reflect"
	"runtime"
	"strings"
	"testing"
	"unsafe"
)

type independentWrapperLeaf struct {
	Pad    byte
	Needle uint16 `scope:"probe"`
}
type independentWrapperOuter struct{ *independentWrapperLeaf }

func TestGoLeanRtypeFieldByNameFuncControl(t *testing.T) {
	var leaf independentWrapperLeaf
	outer := reflect.TypeFor[independentWrapperOuter]()
	empty := reflect.TypeFor[struct{}]()
	opaque := reflect.TypeFor[struct{ _ uint16 }]()
	poison := func(string) bool { panic("callback should not run") }
	prefix := func(name string) bool { return strings.HasPrefix(name, "Need") }
	always := func(string) bool { return true }
	kindPanic := func(t reflect.Type) string { return "reflect: FieldByNameFunc of non-struct type " + t.String() }
	scalar := reflect.TypeFor[int]()
	pointer := reflect.TypeFor[*independentWrapperOuter]()
	array := reflect.TypeFor[[2]int]()
	fixtures := []struct {
		typ       reflect.Type
		predicate func(string) bool
		expected  *reflect.StructField
		fault     string
	}{
		{scalar, nil, nil, kindPanic(scalar)},
		{pointer, poison, nil, kindPanic(pointer)},
		{array, always, nil, kindPanic(array)},
		{empty, nil, nil, ""},
		{empty, always, nil, ""},
		{opaque, nil, nil, "nil callback"},
		{outer, nil, nil, "nil callback"},
		{outer, prefix, &reflect.StructField{
			Name: "Needle", Type: reflect.TypeFor[uint16](), Tag: `scope:"probe"`,
			Offset: unsafe.Offsetof(leaf.Needle), Index: []int{0, 1},
		}, ""},
	}
	lookup := func(mode int, typ reflect.Type, predicate func(string) bool) (result reflect.StructField, found bool, raised any) {
		defer func() { raised = recover() }()
		switch mode {
		case 1:
			if predicate == nil {
				predicate("early")
			}
		case 2:
			if typ.Kind() != reflect.Struct {
				return reflect.StructField{}, false, nil
			}
		case 3:
			if typ.Kind() != reflect.Struct && predicate != nil {
				predicate("early")
			}
		case 4:
			if typ.Kind() == reflect.Struct && predicate == nil {
				return reflect.StructField{}, false, nil
			}
		}
		result, found = reflect.GoLeanRtypeFieldByNameFunc(typ, predicate)
		return
	}
	for mode, want := range []int{0, 2, 3, 2, 2} {
		failures := 0
		for _, w := range fixtures {
			predicate := w.predicate
			calls := 0
			if predicate != nil {
				predicate = func(name string) bool { calls++; return w.predicate(name) }
			}
			field, found, raised := lookup(mode, w.typ, predicate)
			matched := false
			switch {
			case w.fault == "nil callback":
				_, matched = raised.(runtime.Error)
			case w.fault != "":
				matched = raised == w.fault && calls == 0
			case w.expected == nil:
				matched = raised == nil && !found && reflect.DeepEqual(field, reflect.StructField{})
			default:
				matched = raised == nil && found && reflect.DeepEqual(field, *w.expected)
			}
			if !matched {
				failures++
				if mode == 0 {
					t.Logf("%v: got %+v %t panic %v, calls %d; expected %+v fault %q", w.typ, field, found, raised, calls, w.expected, w.fault)
				}
			}
		}
		if failures != want {
			t.Errorf("mode %d: %d failures, want %d", mode, failures, want)
		}
	}
}
