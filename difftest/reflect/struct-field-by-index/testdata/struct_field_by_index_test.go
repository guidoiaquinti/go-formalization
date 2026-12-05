package reflect_test

import (
	"fmt"
	"math"
	"os"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"unsafe"
)

type fieldIndexLeaf struct {
	Pad    byte
	名      string `probe:"value"`
	hidden bool
}
type fieldIndexBranch struct {
	*fieldIndexLeaf
	Ptr     *fieldIndexLeaf
	Doubled **fieldIndexLeaf
	Scalar  *int
}
type fieldIndexRoot struct {
	Prefix byte
	fieldIndexBranch
	Again *fieldIndexBranch
	Empty struct{}
}

type table[K comparable] map[K]int

func (m table[K]) id(key K) int {
	if id, ok := m[key]; ok {
		return id
	}
	id := len(m) + 1
	m[key] = id
	return id
}

func observeStructFieldByIndex(t reflect.Type, path []int) (field reflect.StructField, panicValue any) {
	defer func() { panicValue = recover() }()
	return reflect.GoLeanStructFieldByIndex(t, path), nil
}

func fieldIndexFlag(value bool) int {
	if value {
		return 1
	}
	return 0
}

func TestGoLeanStructFieldByIndex(t *testing.T) {
	var root fieldIndexRoot
	var branch fieldIndexBranch
	var leaf fieldIndexLeaf
	rt, bt, lt := reflect.TypeFor[fieldIndexRoot](), reflect.TypeFor[fieldIndexBranch](), reflect.TypeFor[fieldIndexLeaf]()
	rootFields := []reflect.StructField{
		{Name: "Prefix", Type: reflect.TypeFor[byte](), Offset: unsafe.Offsetof(root.Prefix), Index: []int{0}},
		{Name: "fieldIndexBranch", PkgPath: "reflect_test", Type: bt, Offset: unsafe.Offsetof(root.fieldIndexBranch), Index: []int{1}, Anonymous: true},
		{Name: "Again", Type: reflect.TypeFor[*fieldIndexBranch](), Offset: unsafe.Offsetof(root.Again), Index: []int{2}},
		{Name: "Empty", Type: reflect.TypeFor[struct{}](), Offset: unsafe.Offsetof(root.Empty), Index: []int{3}},
	}
	branchFields := []reflect.StructField{
		{Name: "fieldIndexLeaf", PkgPath: "reflect_test", Type: reflect.TypeFor[*fieldIndexLeaf](), Offset: unsafe.Offsetof(branch.fieldIndexLeaf), Index: []int{0}, Anonymous: true},
		{Name: "Ptr", Type: reflect.TypeFor[*fieldIndexLeaf](), Offset: unsafe.Offsetof(branch.Ptr), Index: []int{1}},
		{Name: "Doubled", Type: reflect.TypeFor[**fieldIndexLeaf](), Offset: unsafe.Offsetof(branch.Doubled), Index: []int{2}},
		{Name: "Scalar", Type: reflect.TypeFor[*int](), Offset: unsafe.Offsetof(branch.Scalar), Index: []int{3}},
	}
	leafFields := []reflect.StructField{
		{Name: "Pad", Type: reflect.TypeFor[byte](), Offset: unsafe.Offsetof(leaf.Pad), Index: []int{0}},
		{Name: "名", PkgPath: "reflect_test", Type: reflect.TypeFor[string](), Offset: unsafe.Offsetof(leaf.名), Index: []int{1}, Tag: `probe:"value"`},
		{Name: "hidden", Type: reflect.TypeFor[bool](), Offset: unsafe.Offsetof(leaf.hidden), Index: []int{2}, PkgPath: "reflect_test"},
	}
	structFields := map[reflect.Type][]reflect.StructField{
		rt: rootFields, bt: branchFields, lt: leafFields, reflect.TypeFor[struct{}](): nil,
	}
	descriptors := []reflect.Type{nil, rt, bt, lt, reflect.TypeFor[struct{}](), reflect.TypeFor[byte](),
		reflect.TypeFor[*fieldIndexBranch](), reflect.TypeFor[*fieldIndexLeaf](), reflect.TypeFor[**fieldIndexLeaf](),
		reflect.TypeFor[*int](), reflect.TypeFor[int](), reflect.TypeFor[string](), reflect.TypeFor[bool]()}
	types := make(map[reflect.Type]int, len(descriptors))
	for id, typ := range descriptors {
		types[typ] = id
	}
	names, tags, packages := table[string]{}, table[string]{}, table[string]{}
	metadataID := func(m table[string], raw string) int {
		if raw == "" {
			return 0
		}
		return m.id(raw)
	}
	var graph strings.Builder
	fmt.Fprintf(&graph, " %d", len(descriptors))
	for _, typ := range descriptors {
		if fields, found := structFields[typ]; found {
			fmt.Fprintf(&graph, " 1 %d", 7*len(fields))
			for _, f := range fields {
				fmt.Fprintf(&graph, " %d %d %d %d %d %d %d", metadataID(names, f.Name), types[f.Type],
					metadataID(tags, string(f.Tag)), f.Offset, metadataID(packages, f.PkgPath), fieldIndexFlag(f.PkgPath == ""), fieldIndexFlag(f.Anonymous))
			}
			continue
		}
		name, element := "<none>", -1
		if typ != nil {
			name = typ.String()
			if typ.Kind() == reflect.Pointer {
				element = types[typ.Elem()]
			}
		}
		chars := []rune(name)
		fmt.Fprintf(&graph, " 0 %d %d", len(chars)+1, element)
		for _, c := range chars {
			fmt.Fprintf(&graph, " %d", c)
		}
	}
	var rows strings.Builder
	add := func(typ reflect.Type, path []int, want reflect.StructField, panicText string) {
		got, raised := observeStructFieldByIndex(typ, path)
		fmt.Fprintf(&rows, "%d %d", types[typ], len(path))
		for _, n := range path {
			fmt.Fprintf(&rows, " %d", n)
		}
		rows.WriteString(graph.String())
		if panicText != "" {
			if raised != panicText {
				t.Fatalf("%v.FieldByIndex(%v) panic %T %v, want %q", typ, path, raised, raised, panicText)
			}
			fmt.Fprintf(&rows, "|!%s\n", panicText)
		} else {
			if raised != nil || !reflect.DeepEqual(got, want) {
				t.Fatalf("%v.FieldByIndex(%v) = %+v (panic %v), want %+v", typ, path, got, raised, want)
			}
			index := make([]string, len(got.Index))
			for i, n := range got.Index {
				index[i] = strconv.Itoa(n)
			}
			fmt.Fprintf(&rows, "|%d:%d:%d:%d:%d:%s:%t\n", metadataID(names, got.Name), types[got.Type],
				metadataID(tags, string(got.Tag)), got.Offset, metadataID(packages, got.PkgPath), strings.Join(index, "."), got.Anonymous)
		}
	}
	const bounds = "reflect: Field index out of bounds"
	for _, typ := range []reflect.Type{rt, bt, lt, reflect.TypeFor[struct{}]()} {
		add(typ, nil, reflect.StructField{Type: typ}, "")
		add(typ, []int{}, reflect.StructField{Type: typ}, "")
		for i, field := range structFields[typ] {
			add(typ, []int{i}, field, "")
		}
		for _, invalid := range []int{math.MinInt, -1, len(structFields[typ]), math.MaxInt} {
			add(typ, []int{invalid, 0}, reflect.StructField{}, bounds)
		}
	}
	for _, branchIndex := range []int{1, 2} {
		for i, field := range branchFields {
			add(rt, []int{branchIndex, i}, field, "")
		}
		for _, leafIndex := range []int{0, 1} {
			for i, field := range leafFields {
				add(rt, []int{branchIndex, leafIndex, i}, field, "")
			}
			for _, i := range []int{math.MinInt, -1, 3, math.MaxInt} {
				add(rt, []int{branchIndex, leafIndex, i, 0}, reflect.StructField{}, bounds)
			}
			add(rt, []int{branchIndex, leafIndex, 1, -1}, reflect.StructField{}, "reflect: Field of non-struct type string")
		}
		for _, n := range []int{-1, 0, math.MaxInt} {
			add(rt, []int{branchIndex, 2, n}, reflect.StructField{}, "reflect: Field of non-struct type **reflect_test.fieldIndexLeaf")
			add(rt, []int{branchIndex, 3, n}, reflect.StructField{}, "reflect: Field of non-struct type *int")
		}
		add(rt, []int{branchIndex, 4, 0}, reflect.StructField{}, bounds)
	}
	add(rt, []int{3, 0}, reflect.StructField{}, bounds)
	add(rt, []int{0, 0}, reflect.StructField{}, "reflect: Field of non-struct type uint8")
	if err := os.WriteFile(os.Getenv("GOLEAN_REFLECT_STRUCT_FIELD_BY_INDEX"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
