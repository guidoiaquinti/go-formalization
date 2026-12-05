package reflect_test

import (
	"fmt"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"
)

type methodLocal interface {
	Alpha(int) string
	hidden(string)
	Zeta()
}
type methodGeneric[T any] interface {
	Take(T)
	take() T
}
type methodForeign interface {
	reflect.Type
	own()
}

func TestGoLeanInterfaceMethod(t *testing.T) {
	var rows strings.Builder
	fixtures := []struct {
		descriptor reflect.Type
		names      []string
	}{
		{reflect.TypeFor[any](), nil},
		{reflect.TypeFor[methodLocal](), []string{"Alpha", "Zeta", "hidden"}},
		{reflect.TypeFor[methodGeneric[uint16]](), []string{"Take", "take"}},
		{reflect.TypeFor[methodForeign](), nil},
	}
	sawExplicit, sawFallback := false, false
	for _, c := range fixtures {
		owner, entries := reflect.GoLeanInterfaceMethodTable(c.descriptor)
		names := make([]string, len(entries))
		for i, e := range entries {
			names[i] = e.Name
		}
		if c.names != nil && !slices.Equal(names, c.names) {
			t.Fatalf("%v: method table names = %v, want %v", c.descriptor, names, c.names)
		}
		indices := []int{-922, -1, len(entries), len(entries) + 1}
		for i := range entries {
			indices = append(indices, i)
		}
		for _, index := range indices {
			values := map[any]int{}
			id := func(value any) int {
				if value == nil || value == "" {
					return 0
				}
				if prior, ok := values[value]; ok {
					return prior
				}
				contents := len(values) + 1
				values[value] = contents
				return contents
			}
			fmt.Fprintf(&rows, "%d %d", index, id(owner))
			for _, e := range entries {
				flag := 0
				if e.Exported {
					flag = 1
				}
				fmt.Fprintf(&rows, " %d %d %d %d", id(e.Name), flag, id(e.ExplicitPath), id(e.Type))
			}
			got := reflect.GoLeanInterfaceMethod(c.descriptor, index)
			if index < 0 || index >= len(entries) {
				if got != (reflect.Method{}) {
					t.Fatalf("%v.Method(%d) = %+v, want zero Method", c.descriptor, index, got)
				}
				fmt.Fprintln(&rows, "|zero")
				continue
			}
			e := entries[index]
			if got.Name != e.Name || got.Type != e.Type || got.Index != index || got.Func.IsValid() {
				t.Fatalf("%v.Method(%d) = %+v, table entry %+v", c.descriptor, index, got, e)
			}
			wantPath := ""
			if !e.Exported {
				wantPath = "reflect_test"
				if e.Name == "common" || e.Name == "uncommon" {
					wantPath = "reflect"
				}
				sawExplicit = sawExplicit || e.ExplicitPath != ""
				sawFallback = sawFallback || e.ExplicitPath == ""
			}
			if got.PkgPath != wantPath {
				t.Fatalf("%v.Method(%d): package = %q, want %q", c.descriptor, index, got.PkgPath, wantPath)
			}
			switch got.Name {
			case "Alpha":
				if c.descriptor == reflect.TypeFor[methodLocal]() && got.Type != reflect.TypeFor[func(int) string]() {
					t.Fatalf("Alpha signature: %v", got.Type)
				}
			case "Take":
				if got.Type != reflect.TypeFor[func(uint16)]() {
					t.Fatalf("Take signature: %v", got.Type)
				}
			case "take":
				if got.Type != reflect.TypeFor[func() uint16]() {
					t.Fatalf("take signature: %v", got.Type)
				}
			}
			fmt.Fprintf(&rows, "|%d,%d,%d,%d\n", id(got.Name), id(got.PkgPath), id(got.Type), got.Index)
		}
	}
	if !sawExplicit || !sawFallback {
		t.Fatal("missing explicit and fallback unexported package paths")
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_REFLECT_INTERFACE_METHOD"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
