package main

import (
	"fmt"
	"log"
	"reflect"
	"strings"
	"unsafe"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type Leaf struct {
	Pad byte
	Tag int `json:"value"`
}

type Branch struct {
	P      *Leaf
	Double **Leaf
}

type Outer struct {
	Pad    byte
	Branch *Branch
	Value  Branch
}

func actual(typ reflect.Type, path []int) (field reflect.StructField, raised any) {
	defer func() { raised = recover() }()
	return typ.FieldByIndex(path), nil
}

func main() {
	root := reflect.TypeFor[Outer]()
	var outer Outer
	var branch Branch
	var leaf Leaf
	branchOffset := unsafe.Offsetof(outer.Branch)
	valueOffset := unsafe.Offsetof(outer.Value)
	doubleOffset := unsafe.Offsetof(branch.Double)
	leafOffset := unsafe.Offsetof(leaf.Tag)
	witnesses := []struct {
		typ  reflect.Type
		path []int
		id   int
		want reflect.StructField
		text string
	}{
		{root, nil, 0, reflect.StructField{Type: root}, "0:0:0:0:0::false"},
		{root, []int{1, 0, 1}, 0, reflect.StructField{
			Name: "Tag", Type: reflect.TypeFor[int](), Tag: `json:"value"`, Offset: leafOffset, Index: []int{1},
		}, fmt.Sprintf("6:7:1:%d:0:1:false", leafOffset)},
		{root, []int{2, 0, 1}, 0, reflect.StructField{
			Name: "Tag", Type: reflect.TypeFor[int](), Tag: `json:"value"`, Offset: leafOffset, Index: []int{1},
		}, fmt.Sprintf("6:7:1:%d:0:1:false", leafOffset)},
		{root, []int{1, 0, -1}, 0, reflect.StructField{}, "!reflect: Field index out of bounds"},
		{root, []int{1, 1, -1}, 0, reflect.StructField{}, "!reflect: Field of non-struct type **main.Leaf"},
		{root, []int{0, -1}, 0, reflect.StructField{}, "!reflect: Field of non-struct type uint8"},
		{reflect.TypeFor[*Branch](), nil, 3, reflect.StructField{}, "!reflect: FieldByIndex of non-struct type *main.Branch"},
		{reflect.TypeFor[*Branch](), []int{-1}, 3, reflect.StructField{}, "!reflect: FieldByIndex of non-struct type *main.Branch"},
	}
	var graph strings.Builder
	graph.WriteString(" 8")
	fmt.Fprintf(&graph, " 1 21 1 6 0 0 0 1 0 2 3 0 %d 0 1 0 7 1 0 %d 0 1 0", branchOffset, valueOffset)
	fmt.Fprintf(&graph, " 1 14 3 4 0 0 0 1 0 4 5 0 %d 0 1 0", doubleOffset)
	fmt.Fprintf(&graph, " 1 14 5 6 0 0 0 1 0 6 7 1 %d 0 1 0", leafOffset)
	for _, t := range []struct {
		typ     reflect.Type
		element int
	}{
		{reflect.TypeFor[*Branch](), 1}, {reflect.TypeFor[*Leaf](), 2},
		{reflect.TypeFor[**Leaf](), 4}, {reflect.TypeFor[byte](), -1}, {reflect.TypeFor[int](), -1},
	} {
		points := []rune(t.typ.String())
		fmt.Fprintf(&graph, " 0 %d %d", len(points)+1, t.element)
		for _, point := range points {
			fmt.Fprintf(&graph, " %d", point)
		}
	}
	var input strings.Builder
	for _, w := range witnesses {
		got, raised := actual(w.typ, w.path)
		if strings.HasPrefix(w.text, "!") {
			if message, ok := raised.(string); !ok || "!"+message != w.text {
				log.Fatalf("Go FieldByIndex(%v, %v) panic = %v, want %q", w.typ, w.path, raised, w.text)
			}
		} else if raised != nil || !reflect.DeepEqual(got, w.want) {
			log.Fatalf("Go FieldByIndex(%v, %v) = %+v, panic %v, want %+v", w.typ, w.path, got, raised, w.want)
		}
		fmt.Fprintf(&input, "%d %d", w.id, len(w.path))
		for _, index := range w.path {
			fmt.Fprintf(&input, " %d", index)
		}
		fmt.Fprintln(&input, graph.String())
	}
	for i, got := range check.LeanRows("godiff-reflect-type-field-by-index", len(witnesses), strings.NewReader(input.String())) {
		if want := witnesses[i].text; got != want {
			log.Fatalf("Lean field path row %d = %q, want %q", i+1, got, want)
		}
	}
	fmt.Printf("Go and Lean passed %d field path controls.\n", len(witnesses))
}
