package main

import (
	"fmt"
	"log"
	"math"
	"reflect"
	"strconv"
	"strings"
	"unsafe"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type Leaf struct {
	Pad    byte
	名      string `json:"value"`
	hidden bool
}
type Branch struct {
	*Leaf
	Ptr     *Leaf
	Doubled **Leaf
	Scalar  *int
}
type Root struct {
	Prefix byte
	Branch
	Again *Branch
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

func observe(t reflect.Type, path []int) (field reflect.StructField, panicValue any) {
	defer func() { panicValue = recover() }()
	return t.FieldByIndex(path), nil
}

func flag(value bool) int {
	if value {
		return 1
	}
	return 0
}

func run() error {
	var root Root
	var branch Branch
	var leaf Leaf
	rt, bt, lt := reflect.TypeFor[Root](), reflect.TypeFor[Branch](), reflect.TypeFor[Leaf]()
	rootFields := []reflect.StructField{
		{Name: "Prefix", Type: reflect.TypeFor[byte](), Offset: unsafe.Offsetof(root.Prefix), Index: []int{0}},
		{Name: "Branch", Type: bt, Offset: unsafe.Offsetof(root.Branch), Index: []int{1}, Anonymous: true},
		{Name: "Again", Type: reflect.TypeFor[*Branch](), Offset: unsafe.Offsetof(root.Again), Index: []int{2}},
		{Name: "Empty", Type: reflect.TypeFor[struct{}](), Offset: unsafe.Offsetof(root.Empty), Index: []int{3}},
	}
	branchFields := []reflect.StructField{
		{Name: "Leaf", Type: reflect.TypeFor[*Leaf](), Offset: unsafe.Offsetof(branch.Leaf), Index: []int{0}, Anonymous: true},
		{Name: "Ptr", Type: reflect.TypeFor[*Leaf](), Offset: unsafe.Offsetof(branch.Ptr), Index: []int{1}},
		{Name: "Doubled", Type: reflect.TypeFor[**Leaf](), Offset: unsafe.Offsetof(branch.Doubled), Index: []int{2}},
		{Name: "Scalar", Type: reflect.TypeFor[*int](), Offset: unsafe.Offsetof(branch.Scalar), Index: []int{3}},
	}
	leafFields := []reflect.StructField{
		{Name: "Pad", Type: reflect.TypeFor[byte](), Offset: unsafe.Offsetof(leaf.Pad), Index: []int{0}},
		{Name: "名", PkgPath: "main", Type: reflect.TypeFor[string](), Offset: unsafe.Offsetof(leaf.名), Index: []int{1}, Tag: `json:"value"`},
		{Name: "hidden", Type: reflect.TypeFor[bool](), Offset: unsafe.Offsetof(leaf.hidden), Index: []int{2}, PkgPath: "main"},
	}
	structFields := map[reflect.Type][]reflect.StructField{
		rt: rootFields, bt: branchFields, lt: leafFields, reflect.TypeFor[struct{}](): nil,
	}
	descriptors := []reflect.Type{nil, rt, bt, lt, reflect.TypeFor[struct{}](), reflect.TypeFor[byte](),
		reflect.TypeFor[*Branch](), reflect.TypeFor[*Leaf](), reflect.TypeFor[**Leaf](),
		reflect.TypeFor[*int](), reflect.TypeFor[int](), reflect.TypeFor[string](), reflect.TypeFor[bool](),
		reflect.TypeFor[[]int](), reflect.TypeFor[map[string]int](), reflect.TypeFor[interface{ String() string }]()}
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
					metadataID(tags, string(f.Tag)), f.Offset, metadataID(packages, f.PkgPath), flag(f.PkgPath == ""), flag(f.Anonymous))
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
	var input strings.Builder
	var rows []string
	var observationError error
	add := func(typ reflect.Type, path []int, want reflect.StructField, panicText string) {
		got, raised := observe(typ, path)
		if panicText != "" {
			if raised != panicText && observationError == nil {
				observationError = fmt.Errorf("%v.FieldByIndex(%v) panic %T %v, want %q", typ, path, raised, raised, panicText)
			}
			rows = append(rows, "!"+panicText)
		} else {
			if (raised != nil || !reflect.DeepEqual(got, want)) && observationError == nil {
				observationError = fmt.Errorf("%v.FieldByIndex(%v) = %+v (panic %v), want %+v", typ, path, got, raised, want)
			}
			index := make([]string, len(want.Index))
			for i, n := range want.Index {
				index[i] = strconv.Itoa(n)
			}
			rows = append(rows, fmt.Sprintf("%d:%d:%d:%d:%d:%s:%t", metadataID(names, want.Name), types[want.Type],
				metadataID(tags, string(want.Tag)), want.Offset, metadataID(packages, want.PkgPath), strings.Join(index, "."), want.Anonymous))
		}
		fmt.Fprintf(&input, "%d %d", types[typ], len(path))
		for _, n := range path {
			fmt.Fprintf(&input, " %d", n)
		}
		input.WriteString(graph.String())
		input.WriteByte('\n')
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
			add(rt, []int{branchIndex, 2, n}, reflect.StructField{}, "reflect: Field of non-struct type **main.Leaf")
			add(rt, []int{branchIndex, 3, n}, reflect.StructField{}, "reflect: Field of non-struct type *int")
		}
		add(rt, []int{branchIndex, 4, 0}, reflect.StructField{}, bounds)
	}
	add(rt, []int{3, 0}, reflect.StructField{}, bounds)
	add(rt, []int{0, 0}, reflect.StructField{}, "reflect: Field of non-struct type uint8")
	for _, typ := range descriptors[5:] {
		for _, path := range [][]int{nil, {}, {math.MinInt}, {0}, {0, 0}, {math.MaxInt, 0}} {
			add(typ, path, reflect.StructField{}, "reflect: FieldByIndex of non-struct type "+typ.String())
		}
	}
	if observationError != nil {
		return observationError
	}
	for i, got := range check.LeanRows("godiff-reflect-type-field-by-index", len(rows), strings.NewReader(input.String())) {
		if got != rows[i] {
			return fmt.Errorf("case %d: Lean returned %q, want %q", i, got, rows[i])
		}
	}
	fmt.Printf("Go and Lean agree on %d reflect.rtype.FieldByIndex profiles.\n", len(rows))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
