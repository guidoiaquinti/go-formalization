package reflect_test

import (
	"fmt"
	"os"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
)

type exportedTableNone int
type exportedTableHidden int

func (exportedTableHidden) hidden() {}

type exportedTableMixed int

func (exportedTableMixed) Zebra()          {}
func (exportedTableMixed) Alpha()          {}
func (exportedTableMixed) hidden()         {}
func (*exportedTableMixed) Pointer()       {}
func (*exportedTableMixed) pointerHidden() {}

type exportedTableEmbed struct{ exportedTableMixed }
type exportedTableShadow struct {
	exportedTableMixed
	Alpha int
}
type exportedTableGeneric[T any] struct{ value T }

func (exportedTableGeneric[T]) Value() {}

type exportedTableInterface interface {
	Alpha()
	hidden()
}

func TestGoLeanRtypeExportedMethods(t *testing.T) {
	var rows strings.Builder
	fixtures := []struct {
		descriptor reflect.Type
		want       []string
	}{
		{reflect.TypeFor[int](), nil},
		{reflect.TypeFor[[]int](), nil},
		{reflect.TypeFor[exportedTableNone](), nil},
		{reflect.TypeFor[exportedTableHidden](), nil},
		{reflect.TypeFor[*exportedTableHidden](), nil},
		{reflect.TypeFor[exportedTableMixed](), []string{"Alpha", "Zebra"}},
		{reflect.TypeFor[*exportedTableMixed](), []string{"Alpha", "Pointer", "Zebra"}},
		{reflect.TypeFor[**exportedTableMixed](), nil},
		{reflect.TypeFor[exportedTableEmbed](), []string{"Alpha", "Zebra"}},
		{reflect.TypeFor[exportedTableShadow](), []string{"Zebra"}},
		{reflect.TypeFor[exportedTableGeneric[int]](), []string{"Value"}},
		{reflect.TypeFor[exportedTableInterface](), nil},
		{reflect.TypeFor[any](), nil},
	}
	for _, c := range fixtures {
		uncommon, absent, aliases, capacity, table, names, positions := reflect.GoLeanRtypeExportedMethods(c.descriptor)
		wantCount := len(c.want)
		if !slices.Equal(names, c.want) || capacity != wantCount || absent != (wantCount == 0) || aliases != (wantCount != 0) {
			t.Fatalf("%v: names=%v, cap=%d, nil=%t, aliases=%t; want names=%v", c.descriptor, names, capacity, absent, aliases, c.want)
		}
		for i, position := range positions {
			if position != i+1 {
				t.Fatalf("%v: method %d is not table entry %d", c.descriptor, i, i)
			}
		}
		present := 0
		if uncommon {
			present = 1
		}
		fmt.Fprintf(&rows, "%d %d", present, wantCount)
		for i := range table {
			fmt.Fprintf(&rows, " %d", i+1)
		}
		if absent {
			fmt.Fprintln(&rows, "|nil")
		} else {
			ids := make([]string, len(positions))
			for i, position := range positions {
				ids[i] = strconv.Itoa(position)
			}
			fmt.Fprintf(&rows, "|%d:%s\n", capacity, strings.Join(ids, ","))
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_REFLECT_TYPE_EXPORTED_METHODS"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
