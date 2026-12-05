package reflect_test

import (
	"fmt"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"
)

type nameMethodEmpty int
type nameMethodHidden int

func (nameMethodHidden) hidden() {}

type nameMethodConcrete int

func (nameMethodConcrete) Alpha()    {}
func (nameMethodConcrete) Alpine()   {}
func (nameMethodConcrete) Zebra()    {}
func (nameMethodConcrete) Éclair()   {}
func (nameMethodConcrete) Ωmega()    {}
func (nameMethodConcrete) hidden()   {}
func (*nameMethodConcrete) Pointer() {}

type nameMethodPromoted struct{ nameMethodConcrete }
type nameMethodShadow struct {
	nameMethodConcrete
	Alpha int
}
type nameMethodInterface interface {
	Alpha()
	hidden(int)
	Ωmega()
}
type nameMethodGeneric[T any] interface {
	Take(...T)
	take() T
}

func TestGoLeanRtypeMethodByName(t *testing.T) {
	fixtures := []struct {
		descriptor reflect.Type
		names      []string
	}{
		{reflect.TypeFor[int](), nil},
		{reflect.TypeFor[[]int](), nil},
		{reflect.TypeFor[nameMethodEmpty](), nil},
		{reflect.TypeFor[nameMethodHidden](), nil},
		{reflect.TypeFor[nameMethodConcrete](), []string{"Alpha", "Alpine", "Zebra", "Éclair", "Ωmega"}},
		{reflect.TypeFor[*nameMethodConcrete](), []string{"Alpha", "Alpine", "Pointer", "Zebra", "Éclair", "Ωmega"}},
		{reflect.TypeFor[nameMethodPromoted](), []string{"Alpha", "Alpine", "Zebra", "Éclair", "Ωmega"}},
		{reflect.TypeFor[nameMethodShadow](), []string{"Alpine", "Zebra", "Éclair", "Ωmega"}},
		{reflect.TypeFor[any](), nil},
		{reflect.TypeFor[nameMethodInterface](), []string{"Alpha", "Ωmega", "hidden"}},
		{reflect.TypeFor[nameMethodGeneric[uint16]](), []string{"Take", "take"}},
	}
	var rows strings.Builder
	encode := func(value string) {
		fmt.Fprint(&rows, " -1")
		for i := range len(value) {
			fmt.Fprintf(&rows, " %d", value[i])
		}
	}
	sawAbsent, sawEmpty := false, false
	for _, fixture := range fixtures {
		iface := fixture.descriptor.Kind() == reflect.Interface
		hasTable := false
		names := fixture.names
		if !iface {
			var nativeNames []string
			hasTable, nativeNames = reflect.GoLeanRtypeMethodByNameTable(fixture.descriptor)
			if !slices.Equal(nativeNames, names) || !slices.IsSorted(nativeNames) {
				t.Fatalf("%v: exported table names = %v, want sorted %v", fixture.descriptor, nativeNames, names)
			}
			sawAbsent = sawAbsent || !hasTable
			sawEmpty = sawEmpty || (hasTable && len(names) == 0)
		}
		queries := []string{"", "A", "Alph", "Alpha\x00", "Alphb", "Alpin", "alpha", "hidden", "Z", "Zzz", "É", "Ê", "Ω", "Ωmegb", "Ωz", "\xff"}
		for _, name := range names {
			if !slices.Contains(queries, name) {
				queries = append(queries, name)
			}
		}
		for _, query := range queries {
			index := slices.Index(names, query)
			got, ok := reflect.GoLeanRtypeMethodByName(fixture.descriptor, query)
			if index < 0 {
				if ok || got != (reflect.Method{}) {
					t.Fatalf("%v(%q): got %+v, %t; want zero Method, false", fixture.descriptor, query, got, ok)
				}
			} else {
				want := fixture.descriptor.Method(index)
				if !ok || got.Name != query || got.Index != index || got.Type != want.Type || got.PkgPath != want.PkgPath ||
					got.Func.IsValid() != want.Func.IsValid() || (got.Func.IsValid() && got.Func.Pointer() != want.Func.Pointer()) {
					t.Fatalf("%v(%q): got %+v, %t; want %+v", fixture.descriptor, query, got, ok, want)
				}
			}
			switch {
			case iface:
				fmt.Fprintf(&rows, "1 %d", index+1)
				encode(query)
			case hasTable:
				fmt.Fprint(&rows, "2")
				encode(query)
				for _, name := range names {
					encode(name)
				}
			default:
				fmt.Fprint(&rows, "0")
				encode(query)
			}
			if !ok {
				fmt.Fprintln(&rows, "|miss")
			} else {
				fmt.Fprintf(&rows, "|%d\n", got.Index+1)
			}
		}
	}
	if !sawAbsent || !sawEmpty {
		t.Fatal("missing absent and empty uncommon method tables")
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_REFLECT_TYPE_METHOD_BY_NAME"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
