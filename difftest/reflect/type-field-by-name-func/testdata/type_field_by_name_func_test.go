package reflect_test

import (
	"fmt"
	"os"
	"reflect"
	"runtime"
	"sort"
	"strings"
	"testing"
)

func TestGoLeanRtypeFieldByNameFunc(t *testing.T) {
	var rows strings.Builder
	extract := func(typ reflect.Type, predicate func(string) bool) (field reflect.StructField, found bool, raised any) {
		defer func() { raised = recover() }()
		field, found = reflect.GoLeanRtypeFieldByNameFunc(typ, predicate)
		return
	}
	for _, typ := range []reflect.Type{
		reflect.TypeFor[int](), reflect.TypeFor[*fieldNameLeaf](), reflect.TypeFor[[]int](),
		reflect.TypeFor[map[string]int](), reflect.TypeFor[interface{ String() string }](),
		reflect.TypeFor[func()](),
	} {
		for _, nilCallback := range []bool{false, true} {
			var predicate func(string) bool
			called := false
			if !nilCallback {
				predicate = func(string) bool { called = true; return true }
			}
			_, _, raised := extract(typ, predicate)
			want := "reflect: FieldByNameFunc of non-struct type " + typ.String()
			if called || raised != want {
				t.Fatalf("%v: called=%t, panic %v, want %q", typ, called, raised, want)
			}
			flag := 0
			if nilCallback {
				flag = 1
			}
			fmt.Fprintf(&rows, "0 %d", flag)
			for _, point := range typ.String() {
				fmt.Fprintf(&rows, " %d", point)
			}
			fmt.Fprintf(&rows, "|!%s\n", want)
		}
	}
	for _, typ := range []reflect.Type{
		reflect.TypeFor[struct{}](), reflect.TypeFor[fieldNameLeaf](), reflect.TypeFor[fieldNameCycleA](),
		reflect.TypeFor[fieldNameRootMixed](), reflect.TypeFor[fieldNameBlanks](),
		reflect.TypeFor[struct {
			fieldNameHopA
			fieldNameHopB
		}](),
	} {
		g := fieldNameFieldGraph{names: fieldNameTable[string]{"": 0}, tags: fieldNameTable[string]{}, packages: fieldNameTable[string]{},
			descriptors: fieldNameTable[reflect.Type]{}, nodes: fieldNameTable[reflect.Type]{}}
		encoded := g.encode(typ)
		got, found, raised := extract(typ, nil)
		if typ.NumField() == 0 {
			if raised != nil || found || !reflect.DeepEqual(got, reflect.StructField{}) {
				t.Fatalf("%v nil predicate: expected zero field and no panic", typ)
			}
			fmt.Fprintf(&rows, "1 %s|false\n", encoded)
		} else {
			if _, ok := raised.(runtime.Error); !ok {
				t.Fatalf("%v nil predicate: panic=%T %v, want runtime.Error", typ, raised, raised)
			}
			fmt.Fprintf(&rows, "1 %s|!nil callback panic\n", encoded)
		}
		names := make([]string, 0, len(g.names))
		for name := range g.names {
			if name != "" {
				names = append(names, name)
			}
		}
		sort.Strings(names)
		predicates := []func(string) bool{
			func(string) bool { return false },
			func(string) bool { return true },
			func(name string) bool { return strings.HasPrefix(name, "fieldName") },
			func(name string) bool { return name == "_" || name == "X" },
		}
		for _, name := range names {
			predicates = append(predicates, func(actual string) bool { return actual == name })
		}
		for i, predicate := range predicates {
			want, present := predicateFieldReference(typ, predicate)
			got, found, raised := extract(typ, predicate)
			if raised != nil || found != present || !reflect.DeepEqual(got, want) {
				t.Fatalf("%v predicate %d: got %+v, %t with panic %v; want %+v,%t", typ, i, got, found, raised, want, present)
			}
			var matching []int
			for _, name := range names {
				if predicate(name) {
					matching = append(matching, g.names[name])
				}
			}
			fmt.Fprintf(&rows, "2 %d", len(matching))
			for _, id := range matching {
				fmt.Fprintf(&rows, " %d", id)
			}
			fmt.Fprintf(&rows, " %s", encoded)
			if found {
				fmt.Fprintf(&rows, "|%s\n", renderNamedField(&g, got))
			} else {
				fmt.Fprintln(&rows, "|false")
			}
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_REFLECT_TYPE_FIELD_BY_NAME_FUNC"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
