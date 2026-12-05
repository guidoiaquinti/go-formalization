package reflect_test

import (
	"reflect"
	"sort"
	"strings"
	"testing"
)

type independentNameProbe int

func (independentNameProbe) Alpha() int         { return 1 }
func (independentNameProbe) Alpine(string)      {}
func (independentNameProbe) Éclair(bool) string { return "" }
func (independentNameProbe) hidden()            {}

type independentNameIface interface {
	hidden(int)
	Alpha()
}

func TestGoLeanRtypeMethodByNameControl(t *testing.T) {
	type metadata struct {
		name, path string
		typ        reflect.Type
		index      int
		address    uintptr
	}
	concrete := reflect.TypeFor[independentNameProbe]()
	iface := reflect.TypeFor[independentNameIface]()
	literal := func(name string, i int, method any) *metadata {
		value := reflect.ValueOf(method)
		return &metadata{name, "", value.Type(), i, value.Pointer()}
	}
	fixtures := []struct {
		descriptor reflect.Type
		query      string
		expected   *metadata
	}{
		{concrete, "Alpha", literal("Alpha", 0, independentNameProbe.Alpha)},
		{concrete, "Alpine", literal("Alpine", 1, independentNameProbe.Alpine)},
		{concrete, "Éclair", literal("Éclair", 2, independentNameProbe.Éclair)},
		{iface, "Alpha", &metadata{"Alpha", "", reflect.TypeFor[func()](), 0, 0}},
		{iface, "hidden", &metadata{"hidden", concrete.PkgPath(), reflect.TypeFor[func(int)](), 1, 0}},
		{iface, "Hidden", nil},
		{reflect.TypeFor[int](), "Alpha", nil},
	}
	for _, name := range []string{"", "Alph", "Alphb", "Alpha\x00", "alpha", "hidden", "É", "E\u0301clair", "\xff"} {
		fixtures = append(fixtures, struct {
			descriptor reflect.Type
			query      string
			expected   *metadata
		}{concrete, name, nil})
	}
	mutants := []struct {
		name     string
		query    func(reflect.Type, string) (reflect.Method, bool)
		failures int
	}{
		{"pinned", reflect.GoLeanRtypeMethodByName, 0},
		{"lower bound without equality", func(t reflect.Type, name string) (reflect.Method, bool) {
			if t.Kind() == reflect.Interface {
				return reflect.GoLeanRtypeMethodByName(t, name)
			}
			_, names := reflect.GoLeanRtypeMethodByNameTable(t)
			i := sort.SearchStrings(names, name)
			if i < len(names) {
				return t.Method(i), true
			}
			return reflect.Method{}, false
		}, 8},
		{"case-folded lookup", func(t reflect.Type, name string) (reflect.Method, bool) {
			for i := range t.NumMethod() {
				method := t.Method(i)
				if strings.EqualFold(name, method.Name) {
					return method, true
				}
			}
			return reflect.Method{}, false
		}, 2},
		{"discard unexported interface methods", func(t reflect.Type, name string) (reflect.Method, bool) {
			method, ok := reflect.GoLeanRtypeMethodByName(t, name)
			if method.PkgPath != "" {
				return reflect.Method{}, false
			}
			return method, ok
		}, 1},
		{"return method at index zero", func(t reflect.Type, name string) (reflect.Method, bool) {
			method, ok := reflect.GoLeanRtypeMethodByName(t, name)
			if ok {
				method = t.Method(0)
			}
			return method, ok
		}, 3},
	}
	for _, mutant := range mutants {
		failures := 0
		for _, w := range fixtures {
			got, ok := mutant.query(w.descriptor, w.query)
			match := false
			if w.expected == nil {
				match = !ok && got == (reflect.Method{})
			} else if ok {
				var address uintptr
				if got.Func.IsValid() {
					address = got.Func.Pointer()
				}
				actual := metadata{got.Name, got.PkgPath, got.Type, got.Index, address}
				match = actual == *w.expected
			}
			if !match {
				failures++
				if mutant.name == "pinned" {
					t.Logf("%v query %q: got %+v %t, want %+v", w.descriptor, w.query, got, ok, w.expected)
				}
			}
		}
		if failures != mutant.failures {
			t.Errorf("%s: %d failures, want %d", mutant.name, failures, mutant.failures)
		}
	}
}
