package reflect_test

import (
	"fmt"
	"os"
	"reflect"
	"slices"
	"sort"
	"strconv"
	"strings"
	"testing"
)

type fieldNameLeaf struct {
	X      int `json:"x"`
	hidden string
	Left   int
}
type fieldNameOther struct {
	X      int
	hidden string
	Right  string
}
type fieldNameHopA struct{ fieldNameLeaf }
type fieldNameHopB struct {
	*fieldNameLeaf
	B int
}
type fieldNameCycleA struct {
	*fieldNameCycleB
	AX int
}
type fieldNameCycleB struct {
	*fieldNameCycleA
	BY int
}
type fieldNameLoop struct {
	*fieldNameLoop
	K int
}
type fieldNameRootStruct struct {
	fieldNameHopA
	fieldNameHopB
	fieldNameOther
	Solid fieldNameLeaf
}
type fieldNameNumber int
type fieldNameRootMixed struct {
	fieldNameNumber
	fieldNameCycleA
	X string
}

type fieldNameTable[K comparable] map[K]int

func (m fieldNameTable[K]) id(key K) int {
	if id, ok := m[key]; ok {
		return id
	}
	id := len(m)
	m[key] = id
	return id
}

type fieldNameMetadata struct {
	name, descriptor, tag, pkg, offset int
	anonymous                          bool
}

type fieldNameFieldGraph struct {
	types                 []reflect.Type
	names, tags, packages fieldNameTable[string]
	descriptors           fieldNameTable[reflect.Type]
	nodes                 fieldNameTable[reflect.Type]
}

func (g *fieldNameFieldGraph) collect(t reflect.Type) int {
	if n, ok := g.nodes[t]; ok {
		return n
	}
	id := g.nodes.id(t)
	g.types = append(g.types, t)
	for field := range t.Fields() {
		if child := namedFieldEmbedded(field); child != nil {
			g.collect(child)
		}
	}
	return id
}

func namedFieldEmbedded(field reflect.StructField) reflect.Type {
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

func (g *fieldNameFieldGraph) meta(field reflect.StructField) fieldNameMetadata {
	return fieldNameMetadata{g.names.id(field.Name), g.descriptors.id(field.Type), g.tags.id(string(field.Tag)),
		g.packages.id(field.PkgPath), int(field.Offset), field.Anonymous}
}

func (g *fieldNameFieldGraph) encode(root reflect.Type) string {
	g.collect(root)
	var input strings.Builder
	fmt.Fprintf(&input, "%d", len(g.types))
	for _, typ := range g.types {
		fmt.Fprintf(&input, " %d", typ.NumField())
		for field := range typ.Fields() {
			m := g.meta(field)
			child, anonymous := -1, 0
			if next := namedFieldEmbedded(field); next != nil {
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

// reference ranks all acyclic paths by length. A direct match uses the
// declaration's first index, including repeated legal blank fields.
func namedFieldReference(typ reflect.Type, name string) (reflect.StructField, bool) {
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
			if child := namedFieldEmbedded(field); child != nil {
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

func renderNamedField(g *fieldNameFieldGraph, field reflect.StructField) string {
	m := g.meta(field)
	path := make([]string, len(field.Index))
	for i, index := range field.Index {
		path[i] = strconv.Itoa(index)
	}
	return fmt.Sprintf("%d:%d:%d:%d:%d:%t:%s", m.name, m.descriptor, m.tag, m.pkg, m.offset, m.anonymous, strings.Join(path, "."))
}

type fieldNameBlanks struct {
	_ byte
	_ string
}
type fieldNameOuterBlank struct{ fieldNameBlanks }
type fieldNameUniqueBlank struct{ _ int }
type fieldNameDeepUniqueBlank struct{ fieldNameUniqueBlank }

func TestGoLeanStructFieldByName(t *testing.T) {
	var rows strings.Builder
	fixtures := []reflect.Type{
		reflect.TypeFor[struct{}](), reflect.TypeFor[fieldNameLeaf](), reflect.TypeFor[fieldNameCycleA](),
		reflect.TypeFor[fieldNameCycleB](), reflect.TypeFor[fieldNameLoop](), reflect.TypeFor[fieldNameRootStruct](),
		reflect.TypeFor[fieldNameRootMixed](), reflect.TypeFor[fieldNameBlanks](), reflect.TypeFor[fieldNameOuterBlank](),
		reflect.TypeFor[fieldNameDeepUniqueBlank](),
		reflect.TypeFor[struct {
			fieldNameLeaf
			fieldNameOther
		}](),
		reflect.TypeFor[struct {
			fieldNameLeaf
			fieldNameOther
			X string
		}](),
		reflect.TypeFor[struct {
			fieldNameHopA
			fieldNameHopB
		}](),
		reflect.TypeFor[struct {
			fieldNameHopA
			fieldNameHopB
			fieldNameLeaf
		}](),
	}
	for _, typ := range fixtures {
		g := fieldNameFieldGraph{names: fieldNameTable[string]{"": 0}, tags: fieldNameTable[string]{}, packages: fieldNameTable[string]{},
			descriptors: fieldNameTable[reflect.Type]{}, nodes: fieldNameTable[reflect.Type]{}}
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
			want, present := namedFieldReference(typ, name)
			got, found := reflect.GoLeanStructFieldByName(typ, name)
			if found != present || !reflect.DeepEqual(got, want) {
				t.Fatalf("%v.FieldByName(%q) = %+v, %t; want %+v, %t", typ, name, got, found, want, present)
			}
			fmt.Fprintf(&rows, "%d %s", g.names.id(name), encoded)
			if found {
				fmt.Fprintf(&rows, "|%s\n", renderNamedField(&g, got))
			} else {
				fmt.Fprintln(&rows, "|false")
			}
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_REFLECT_STRUCT_FIELD_BY_NAME"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
