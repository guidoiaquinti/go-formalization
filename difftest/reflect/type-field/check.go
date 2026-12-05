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

type 名前 int
type Other int
type Leaf struct{ Data int }
type hiddenBase int
type Mixed struct {
	Tag  byte `json:"tag"`
	Text 名前
	*Leaf
	hiddenBase
	private string `private:"x"`
}
type Generic[T any] struct {
	Value T
	Ref   *T
}
type Blanks struct {
	_       int
	_       [0]uint64
	Visible string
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

func observe(t reflect.Type, i int) (out reflect.StructField, raised any) {
	defer func() { raised = recover() }()
	return t.Field(i), nil
}

func layout(fields []reflect.StructField) []reflect.StructField {
	result := append([]reflect.StructField(nil), fields...)
	var next uintptr
	for i, field := range result {
		a := uintptr(field.Type.FieldAlign())
		at := (next + a - 1) / a * a
		result[i].Offset = at
		next = at + field.Type.Size()
	}
	return result
}

func flag(ok bool) int {
	if ok {
		return 1
	}
	return 0
}

func run() error {
	var input strings.Builder
	var rows []string
	names, paths, tags := table[string]{}, table[string]{}, table[reflect.StructTag]{}
	types := table[reflect.Type]{}
	pathID := func(path string) int {
		if path == "" {
			return 0
		}
		return paths.id(path)
	}
	render := func(field reflect.StructField) string {
		path := make([]string, len(field.Index))
		for i, step := range field.Index {
			path[i] = strconv.Itoa(step)
		}
		return fmt.Sprintf("%d:%d:%d:%d:%d:%s:%t", names.id(field.Name), types.id(field.Type),
			tags.id(field.Tag), field.Offset, pathID(field.PkgPath), strings.Join(path, "."), field.Anonymous)
	}
	add := func(typ reflect.Type, expected []reflect.StructField, owner string, selected []int) error {
		indices := []int{math.MinInt, -1, len(expected), len(expected) + 1, math.MaxInt}
		if selected == nil {
			for i := range expected {
				indices = append(indices, i)
			}
		} else {
			indices = append(indices, selected...)
		}
		for _, index := range indices {
			got, raised := observe(typ, index)
			if index < 0 || index >= len(expected) {
				if raised != "reflect: Field index out of bounds" {
					return fmt.Errorf("%v.Field(%d): panic %T %v, want bounds message", typ, index, raised, raised)
				}
				rows = append(rows, "!"+raised.(string))
			} else {
				want := expected[index]
				want.Index = []int{index}
				if raised != nil || !reflect.DeepEqual(got, want) {
					return fmt.Errorf("%v.Field(%d): %+v panic %v, want %+v", typ, index, got, raised, want)
				}
				rows = append(rows, render(got))
			}
			fmt.Fprintf(&input, "1 %d", index)
			for _, field := range expected {
				fmt.Fprintf(&input, " %d %d %d %d %d %d %d", names.id(field.Name), types.id(field.Type),
					tags.id(field.Tag), field.Offset, pathID(owner), flag(field.PkgPath == ""), flag(field.Anonymous))
			}
			input.WriteByte('\n')
		}
		return nil
	}

	var mixed Mixed
	if err := add(reflect.TypeFor[Mixed](), []reflect.StructField{
		{Name: "Tag", Type: reflect.TypeFor[byte](), Offset: unsafe.Offsetof(mixed.Tag), Tag: `json:"tag"`},
		{Name: "Text", Type: reflect.TypeFor[名前](), Offset: unsafe.Offsetof(mixed.Text)},
		{Name: "Leaf", Type: reflect.TypeFor[*Leaf](), Offset: unsafe.Offsetof(mixed.Leaf), Anonymous: true},
		{Name: "hiddenBase", Type: reflect.TypeFor[hiddenBase](), Offset: unsafe.Offsetof(mixed.hiddenBase), Anonymous: true, PkgPath: "main"},
		{Name: "private", Type: reflect.TypeFor[string](), Offset: unsafe.Offsetof(mixed.private), Tag: `private:"x"`, PkgPath: "main"},
	}, "main", nil); err != nil {
		return err
	}
	var generic Generic[Other]
	if err := add(reflect.TypeFor[Generic[Other]](), []reflect.StructField{
		{Name: "Value", Type: reflect.TypeFor[Other](), Offset: unsafe.Offsetof(generic.Value)},
		{Name: "Ref", Type: reflect.TypeFor[*Other](), Offset: unsafe.Offsetof(generic.Ref)},
	}, "main", nil); err != nil {
		return err
	}
	if err := add(reflect.TypeFor[Blanks](), layout([]reflect.StructField{
		{Name: "_", Type: reflect.TypeFor[int](), PkgPath: "main"},
		{Name: "_", Type: reflect.TypeFor[[0]uint64](), PkgPath: "main"},
		{Name: "Visible", Type: reflect.TypeFor[string]()},
	}), "main", nil); err != nil {
		return err
	}
	if err := add(reflect.TypeFor[struct{}](), nil, "", nil); err != nil {
		return err
	}

	first := []reflect.StructField{
		{Name: "Élément", Type: reflect.TypeFor[名前](), Tag: `label:"東京"`},
		{Name: "Leaf", Type: reflect.TypeFor[*Leaf](), Anonymous: true},
		{Name: "hidden", Type: reflect.TypeFor[[0]uint64](), PkgPath: "example.org/fixture"},
	}
	second := []reflect.StructField{
		{Name: "Tail", Type: reflect.TypeFor[[]byte](), Tag: reflect.StructTag("raw:\"\xff\"")},
		{Name: "Count", Type: reflect.TypeFor[Other]()},
		{Name: "sealed", Type: reflect.TypeFor[bool](), PkgPath: "example.org/fixture"},
	}
	for _, a := range first {
		for _, b := range second {
			shape := []reflect.StructField{a, b}
			for range 2 {
				if err := add(reflect.StructOf(shape), layout(shape), "example.org/fixture", nil); err != nil {
					return err
				}
				shape[0], shape[1] = shape[1], shape[0]
			}
		}
	}
	wide := make([]reflect.StructField, 260)
	for i := range wide {
		wide[i] = reflect.StructField{Name: "F" + strconv.Itoa(i), Type: reflect.TypeFor[byte]()}
	}
	if err := add(reflect.StructOf(wide), layout(wide), "", []int{0, 1, 127, 254, 255, 256, 257, 259}); err != nil {
		return err
	}
	for _, typ := range []reflect.Type{
		reflect.TypeFor[int](), reflect.TypeFor[名前](), reflect.TypeFor[*Mixed](),
		reflect.TypeFor[[]Mixed](), reflect.TypeFor[[1]Mixed](), reflect.TypeFor[map[int]Mixed](),
		reflect.TypeFor[chan Mixed](), reflect.TypeFor[func() Mixed](), reflect.TypeFor[any](),
	} {
		want := "reflect: Field of non-struct type " + typ.String()
		for _, index := range []int{math.MinInt, -1, 0, math.MaxInt} {
			_, raised := observe(typ, index)
			if raised != want {
				return fmt.Errorf("%v.Field(%d): panic %v, want %q", typ, index, raised, want)
			}
			fmt.Fprintf(&input, "0 %d", index)
			for _, point := range typ.String() {
				fmt.Fprintf(&input, " %d", point)
			}
			input.WriteByte('\n')
			rows = append(rows, "!"+want)
		}
	}

	for i, got := range check.LeanRows("godiff-reflect-type-field", len(rows), strings.NewReader(input.String())) {
		if got != rows[i] {
			return fmt.Errorf("case %d: Lean returned %q, want %q", i, got, rows[i])
		}
	}
	fmt.Printf("Go and Lean agree on %d reflect.rtype.Field profiles.\n", len(rows))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
