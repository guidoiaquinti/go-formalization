package reflect_test

import (
	"fmt"
	"os"
	"reflect"
	"slices"
	"sort"
	"strings"
	"testing"
)

// predicateFieldReference enumerates acyclic paths and picks a candidate
// only when it is the sole match among the shallowest matches.
func predicateFieldReference(root reflect.Type, predicate func(string) bool) (reflect.StructField, bool) {
	var matches []reflect.StructField
	var visit func(reflect.Type, []int, []reflect.Type)
	visit = func(typ reflect.Type, path []int, ancestors []reflect.Type) {
		if slices.Contains(ancestors, typ) {
			return
		}
		ancestors = append(ancestors, typ)
		for i := range typ.NumField() {
			field := typ.Field(i)
			next := append(slices.Clone(path), i)
			if predicate(field.Name) {
				field.Index = next
				matches = append(matches, field)
			}
			if child := namedFieldEmbedded(field); child != nil {
				visit(child, next, ancestors)
			}
		}
	}
	visit(root, nil, nil)
	sort.SliceStable(matches, func(i, j int) bool { return len(matches[i].Index) < len(matches[j].Index) })
	if len(matches) == 0 || len(matches) > 1 && len(matches[0].Index) == len(matches[1].Index) {
		return reflect.StructField{}, false
	}
	return matches[0], true
}

func TestGoLeanStructFieldByNameFunc(t *testing.T) {
	var rows strings.Builder
	fixtures := []reflect.Type{
		reflect.TypeFor[struct{}](), reflect.TypeFor[fieldNameLeaf](), reflect.TypeFor[fieldNameCycleA](),
		reflect.TypeFor[fieldNameCycleB](), reflect.TypeFor[fieldNameLoop](), reflect.TypeFor[fieldNameRootStruct](),
		reflect.TypeFor[fieldNameRootMixed](), reflect.TypeFor[fieldNameBlanks](), reflect.TypeFor[fieldNameOuterBlank](),
		reflect.TypeFor[fieldNameDeepUniqueBlank](),
		reflect.TypeFor[struct {
			fieldNameLeaf
			fieldNameOther
		}](),
		reflect.TypeFor[struct {
			fieldNameLeaf
			fieldNameOther
			X string
		}](),
		reflect.TypeFor[struct {
			fieldNameHopA
			fieldNameHopB
		}](),
		reflect.TypeFor[struct {
			fieldNameHopA
			fieldNameHopB
			fieldNameLeaf
		}](),
	}
	for _, typ := range fixtures {
		g := fieldNameFieldGraph{names: fieldNameTable[string]{"": 0}, tags: fieldNameTable[string]{}, packages: fieldNameTable[string]{},
			descriptors: fieldNameTable[reflect.Type]{}, nodes: fieldNameTable[reflect.Type]{}}
		encoded := g.encode(typ)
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
			func(name string) bool { return name == "_" },
			func(name string) bool { return len(name) == 1 },
		}
		for i, first := range names {
			predicates = append(predicates, func(name string) bool { return name == first })
			for _, second := range names[i+1:] {
				predicates = append(predicates, func(name string) bool { return name == first || name == second })
			}
		}
		for i, predicate := range predicates {
			want, present := predicateFieldReference(typ, predicate)
			got, found := reflect.GoLeanStructFieldByNameFunc(typ, predicate)
			if found != present || !reflect.DeepEqual(got, want) {
				t.Fatalf("%v predicate %d: got %+v, %t; want %+v, %t", typ, i, got, found, want, present)
			}
			var matching []int
			for _, name := range names {
				if predicate(name) {
					matching = append(matching, g.names[name])
				}
			}
			fmt.Fprint(&rows, len(matching))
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
	if err := os.WriteFile(os.Getenv("GOLEAN_REFLECT_STRUCT_FIELD_BY_NAME_FUNC"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
