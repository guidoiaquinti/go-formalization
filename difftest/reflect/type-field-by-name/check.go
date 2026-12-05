package main

import (
	"fmt"
	"log"
	"reflect"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type Leaf struct {
	X      int `json:"x"`
	hidden string
	Left   int
}
type Other struct {
	X      int
	hidden string
	Right  string
}
type HopA struct{ Leaf }
type HopB struct {
	*Leaf
	B int
}
type CycleA struct {
	*CycleB
	AX int
}
type CycleB struct {
	*CycleA
	BY int
}
type Loop struct {
	*Loop
	K int
}
type RootStruct struct {
	HopA
	HopB
	Other
	Solid Leaf
}
type Number int
type RootMixed struct {
	Number
	CycleA
	X string
}

type table[K comparable] map[K]int

func (m table[K]) id(key K) int {
	if id, ok := m[key]; ok {
		return id
	}
	id := len(m)
	m[key] = id
	return id
}

type metadata struct {
	name, descriptor, tag, pkg, offset int
	anonymous                          bool
}

type fieldGraph struct {
	types                 []reflect.Type
	names, tags, packages table[string]
	descriptors           table[reflect.Type]
	nodes                 table[reflect.Type]
}

func (g *fieldGraph) collect(t reflect.Type) int {
	if n, ok := g.nodes[t]; ok {
		return n
	}
	id := g.nodes.id(t)
	g.types = append(g.types, t)
	for field := range t.Fields() {
		if child := embedded(field); child != nil {
			g.collect(child)
		}
	}
	return id
}

func embedded(field reflect.StructField) reflect.Type {
	if !field.Anonymous {
		return nil
	}
	t := field.Type
	if t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	if t.Kind() != reflect.Struct {
		return nil
	}
	return t
}

func (g *fieldGraph) meta(field reflect.StructField) metadata {
	return metadata{g.names.id(field.Name), g.descriptors.id(field.Type), g.tags.id(string(field.Tag)),
		g.packages.id(field.PkgPath), int(field.Offset), field.Anonymous}
}

func (g *fieldGraph) encode(root reflect.Type) string {
	g.collect(root)
	var input strings.Builder
	fmt.Fprintf(&input, "%d", len(g.types))
	for _, typ := range g.types {
		fmt.Fprintf(&input, " %d", typ.NumField())
		for field := range typ.Fields() {
			m := g.meta(field)
			child, anonymous := -1, 0
			if next := embedded(field); next != nil {
				child = g.nodes[next]
			}
			if m.anonymous {
				anonymous = 1
			}
			fmt.Fprintf(&input, " %d %d %d %d %d %d %d", m.name, m.descriptor, m.tag, m.pkg, m.offset, anonymous, child)
		}
	}
	return input.String()
}

func observe(typ reflect.Type, name string) (field reflect.StructField, present bool, raised any) {
	defer func() { raised = recover() }()
	field, present = typ.FieldByName(name)
	return
}

// reference ranks all acyclic paths by length. A direct match uses the
// declaration's first index, including repeated legal blank fields.
func reference(typ reflect.Type, name string) (reflect.StructField, bool) {
	if name == "" {
		return reflect.StructField{}, false
	}
	var matches []reflect.StructField
	var visit func(reflect.Type, []int, []reflect.Type)
	visit = func(t reflect.Type, path []int, ancestors []reflect.Type) {
		if slices.Contains(ancestors, t) {
			return
		}
		ancestors = append(ancestors, t)
		for i := range t.NumField() {
			field := t.Field(i)
			next := append(slices.Clone(path), i)
			if field.Name == name {
				field.Index = next
				matches = append(matches, field)
			}
			if child := embedded(field); child != nil {
				visit(child, next, ancestors)
			}
		}
	}
	visit(typ, nil, nil)
	sort.SliceStable(matches, func(i, j int) bool { return len(matches[i].Index) < len(matches[j].Index) })
	if len(matches) == 0 || len(matches[0].Index) > 1 && len(matches) > 1 && len(matches[0].Index) == len(matches[1].Index) {
		return reflect.StructField{}, false
	}
	return matches[0], true
}

func render(g *fieldGraph, field reflect.StructField) string {
	m := g.meta(field)
	path := make([]string, len(field.Index))
	for i, index := range field.Index {
		path[i] = strconv.Itoa(index)
	}
	return fmt.Sprintf("%d:%d:%d:%d:%d:%t:%s", m.name, m.descriptor, m.tag, m.pkg, m.offset, m.anonymous, strings.Join(path, "."))
}

type Blanks struct {
	_ byte
	_ string
}
type OuterBlank struct{ Blanks }
type UniqueBlank struct{ _ int }
type DeepUniqueBlank struct{ UniqueBlank }

func run() error {
	var input strings.Builder
	var rows []string
	for _, typ := range []reflect.Type{reflect.TypeFor[int](), reflect.TypeFor[*Leaf](), reflect.TypeFor[[]int](), reflect.TypeFor[map[string]int]()} {
		for i, name := range []string{"", "_", "X", "Missing"} {
			want := "reflect: FieldByName of non-struct type " + typ.String()
			_, _, got := observe(typ, name)
			if got != want {
				return fmt.Errorf("%v.FieldByName(%q) panic %T %v, want %q", typ, name, got, got, want)
			}
			fmt.Fprintf(&input, "0 %d", i)
			for _, point := range typ.String() {
				fmt.Fprintf(&input, " %d", point)
			}
			input.WriteByte('\n')
			rows = append(rows, "!"+want)
		}
	}
	types := []reflect.Type{
		reflect.TypeFor[struct{}](), reflect.TypeFor[Leaf](), reflect.TypeFor[CycleA](),
		reflect.TypeFor[CycleB](), reflect.TypeFor[Loop](), reflect.TypeFor[RootStruct](),
		reflect.TypeFor[RootMixed](), reflect.TypeFor[struct {
			Leaf
			Other
		}](),
		reflect.TypeFor[struct {
			Leaf
			Other
			X string
		}](), reflect.TypeFor[struct {
			X string
			Leaf
			Other
		}](),
		reflect.TypeFor[struct {
			HopA
			HopB
		}](), reflect.TypeFor[struct {
			HopA
			HopB
			Leaf
		}](),
		reflect.TypeFor[struct {
			HopA
			Leaf
			HopB
		}](), reflect.TypeFor[struct {
			Leaf
			HopA
			HopB
		}](),
	}
	embedTypes := []reflect.Type{reflect.TypeFor[Leaf](), reflect.TypeFor[Other](), reflect.TypeFor[HopA](), reflect.TypeFor[HopB](), reflect.TypeFor[Loop]()}
	for i, one := range embedTypes {
		for j, two := range embedTypes {
			if i == j {
				continue
			}
			for _, pointerMask := range []int{0, 1, 2, 3} {
				a, b := one, two
				if pointerMask&1 != 0 {
					a = reflect.PointerTo(a)
				}
				if pointerMask&2 != 0 {
					b = reflect.PointerTo(b)
				}
				first := reflect.StructField{Name: one.Name(), Type: a, Anonymous: true}
				second := reflect.StructField{Name: two.Name(), Type: b, Anonymous: true}
				shallow := reflect.StructField{Name: "X", Type: reflect.TypeFor[string](), Tag: `reflect:"direct"`}
				for _, fields := range [][]reflect.StructField{{first, second}, {shallow, first, second}, {first, shallow, second}, {first, second, shallow}} {
					types = append(types, reflect.StructOf(fields))
				}
			}
		}
	}
	types = append(types, reflect.TypeFor[Blanks](), reflect.TypeFor[OuterBlank](), reflect.TypeFor[DeepUniqueBlank](),
		reflect.TypeFor[struct {
			OuterBlank
			DeepUniqueBlank
		}](), reflect.TypeFor[struct {
			Leaf
			Only struct{ Z int }
		}](),
		reflect.TypeFor[struct {
			名前 int
			Z  int
		}]())
	for _, typ := range types {
		g := fieldGraph{names: table[string]{"": 0}, tags: table[string]{}, packages: table[string]{}, descriptors: table[reflect.Type]{}, nodes: table[reflect.Type]{}}
		encoded := g.encode(typ)
		queries := make([]string, 0, len(g.names)+8)
		for name := range g.names {
			queries = append(queries, name)
		}
		sort.Strings(queries)
		for _, name := range []string{"_", "X", "x", "hidden", "名前", "Z", "Missing", "\x00", "\xff"} {
			if !slices.Contains(queries, name) {
				queries = append(queries, name)
			}
		}
		for _, name := range queries {
			want, present := reference(typ, name)
			actual, found, raised := observe(typ, name)
			if raised != nil || found != present || !reflect.DeepEqual(actual, want) {
				return fmt.Errorf("%v.FieldByName(%q): %+v %v, panic %v, want %+v %v", typ, name, actual, found, raised, want, present)
			}
			fmt.Fprintf(&input, "1 %d %s\n", g.names.id(name), encoded)
			if present {
				rows = append(rows, render(&g, want))
			} else {
				rows = append(rows, "false")
			}
		}
	}
	for i, got := range check.LeanRows("godiff-reflect-type-field-by-name", len(rows), strings.NewReader(input.String())) {
		if got != rows[i] {
			return fmt.Errorf("case %d: Lean returned %q, want %q", i, got, rows[i])
		}
	}
	fmt.Printf("Go and Lean agree on %d reflect.rtype.FieldByName profiles.\n", len(rows))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
