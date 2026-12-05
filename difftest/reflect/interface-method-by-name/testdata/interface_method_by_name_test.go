package reflect_test

import (
	"fmt"
	"os"
	"reflect"
	"strings"
	"testing"
)

type methodByNameLocal interface {
	Alpha(int) string
	Δelta()
	hidden(string)
}

type methodByNameCollision interface {
	reflect.Type
	common()
	Other()
}

type methodByNameGeneric[T any] interface {
	Take(T)
	take() T
}

func TestGoLeanInterfaceMethodByName(t *testing.T) {
	var rows strings.Builder
	fixtures := []reflect.Type{
		nil, reflect.TypeFor[any](), reflect.TypeFor[methodByNameLocal](),
		reflect.TypeFor[methodByNameCollision](), reflect.TypeFor[methodByNameGeneric[uint16]](),
	}
	sawCollision := false
	for _, descriptor := range fixtures {
		var owner string
		var entries []reflect.GoLeanInterfaceMethodEntry
		if descriptor != nil {
			owner, entries = reflect.GoLeanInterfaceMethodTable(descriptor)
		}
		queries := []string{"", "al", "alpha", "Δ", "hidden\x00", "missing"}
		seen := map[string]int{}
		for _, e := range entries {
			seen[e.Name]++
			if seen[e.Name] == 1 {
				queries = append(queries, e.Name)
			}
		}
		if seen["common"] > 1 {
			sawCollision = true
		}
		for _, query := range queries {
			ids := map[any]int{}
			id := func(value any) int {
				if value == nil || value == "" {
					return 0
				}
				if prior, ok := ids[value]; ok {
					return prior
				}
				next := len(ids) + 1
				ids[value] = next
				return next
			}
			first := -1
			flag := 0
			if descriptor != nil {
				flag = 1
			}
			fmt.Fprintf(&rows, "%d %d %d", flag, id(query), id(owner))
			for index, e := range entries {
				if first < 0 && e.Name == query {
					first = index
				}
				exported := 0
				if e.Exported {
					exported = 1
				}
				fmt.Fprintf(&rows, " %d %d %d %d", id(e.Name), exported, id(e.ExplicitPath), id(e.Type))
			}
			got, ok := reflect.GoLeanInterfaceMethodByName(descriptor, query)
			if first < 0 {
				if ok || got != (reflect.Method{}) {
					t.Fatalf("%v.MethodByName(%q) = %+v, %t; want zero, false", descriptor, query, got, ok)
				}
				fmt.Fprintln(&rows, "|miss")
				continue
			}
			want := reflect.GoLeanInterfaceMethod(descriptor, first)
			if !ok || got != want || got.Func.IsValid() {
				t.Fatalf("%v.MethodByName(%q) = %+v, %t; want first match %+v", descriptor, query, got, ok, want)
			}
			fmt.Fprintf(&rows, "|%d,%d,%d,%d\n", id(got.Name), id(got.PkgPath), id(got.Type), got.Index)
		}
	}
	if !sawCollision {
		t.Fatal("missing same-spelled methods with different package identities")
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_REFLECT_INTERFACE_METHOD_BY_NAME"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
