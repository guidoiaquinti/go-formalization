package main

import (
	"fmt"
	"log"
	"reflect"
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
	fmt.Fprintf(&input, "2 %d", len(g.types))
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

func panicText(typ reflect.Type) (out string) {
	defer func() {
		if caught := recover(); caught != nil {
			out = fmt.Sprint(caught)
		}
	}()
	_ = reflect.VisibleFields(typ)
	return "returned"
}

func capture(typ reflect.Type, graph *fieldGraph) (string, error) {
	var rendered []string
	for _, f := range reflect.VisibleFields(typ) {
		byName, ok := typ.FieldByName(f.Name)
		if !ok || !reflect.DeepEqual(f, byName) || typ.FieldByIndex(f.Index).Type != f.Type {
			return "", fmt.Errorf("%v returned wrong metadata for visible field %s: %+v", typ, f.Name, f)
		}
		m := graph.meta(f)
		path := make([]string, len(f.Index))
		for i, index := range f.Index {
			path[i] = strconv.Itoa(index)
		}
		rendered = append(rendered, fmt.Sprintf("%d:%d:%d:%d:%d:%t:%s", m.name, m.descriptor, m.tag, m.pkg, m.offset, m.anonymous, strings.Join(path, ".")))
	}
	return "|" + strings.Join(rendered, "|"), nil
}

func run() error {
	var input strings.Builder
	var rows []string
	for _, c := range []struct {
		typ  reflect.Type
		want string
	}{
		{nil, "reflect: VisibleFields(nil)"}, {reflect.TypeFor[int](), "reflect.VisibleFields of non-struct type"},
		{reflect.TypeFor[*Leaf](), "reflect.VisibleFields of non-struct type"},
	} {
		if got := panicText(c.typ); got != c.want {
			return fmt.Errorf("VisibleFields(%v): got %q, want %q", c.typ, got, c.want)
		}
		if c.typ == nil {
			input.WriteString("0\n")
		} else {
			input.WriteString("1\n")
		}
		rows = append(rows, "!"+c.want)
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
	for _, typ := range types {
		graph := fieldGraph{names: table[string]{}, tags: table[string]{}, packages: table[string]{},
			descriptors: table[reflect.Type]{}, nodes: table[reflect.Type]{}}
		input.WriteString(graph.encode(typ) + "\n")
		out, err := capture(typ, &graph)
		if err != nil {
			return err
		}
		rows = append(rows, out)
	}
	for i, got := range check.LeanRows("godiff-reflect-visible-fields", len(rows), strings.NewReader(input.String())) {
		if got != rows[i] {
			return fmt.Errorf("case %d: Lean returned %q, want %q", i, got, rows[i])
		}
	}
	fmt.Printf("Go and Lean agree on %d reflect.VisibleFields profiles.\n", len(rows))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
