package reflect_test

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"unsafe"
)

type deepNode struct {
	Next   *deepNode
	Number int
}

type deepNested struct {
	Data [2]any
	Tail []int
}

func makeDeepPair(mode, x, y int) (a, b any, equal bool) {
	switch mode {
	case 0:
		return nil, nil, true
	case 1:
		return nil, (*int)(nil), false
	case 2:
		return x, uint(x), false
	case 3:
		return []byte(nil), []byte{}, false
	case 4:
		return []byte{1, byte(x)}, []byte{1, byte(y)}, x == y
	case 5:
		return deepNested{[2]any{x, []int{x}}, []int{1}}, deepNested{[2]any{y, []int{y}}, []int{1}}, x == y
	case 6:
		return math.NaN(), math.NaN(), false
	case 7:
		s := []float64{math.NaN(), float64(x)}
		return s, s, true
	case 8:
		return []float64{math.NaN()}, []float64{math.NaN()}, false
	case 9:
		f := math.NaN()
		return &f, &f, true
	case 10:
		m := map[string]float64{"a": math.NaN()}
		return m, m, true
	case 11:
		return map[string]int{"x": x}, map[string]int{"x": y}, x == y
	case 12:
		return map[string]int{"x": x}, map[string]int{"y": x}, false
	case 13:
		p, q := &deepNode{Number: x}, &deepNode{Number: y}
		p.Next, q.Next = p, q
		return p, q, x == y
	case 14:
		p, q := &deepNode{Number: x}, &deepNode{Number: y}
		p.Next, q.Next = &deepNode{Number: x, Next: p}, &deepNode{Number: y, Next: q}
		return p, q, x == y
	case 15:
		return (func())(nil), (func())(nil), true
	case 16:
		f := func() {}
		return f, f, false
	case 17:
		return math.Copysign(0, -1), 0.0, true
	case 18:
		return map[string]int(nil), map[string]int{}, false
	default:
		s := []int{1, x, y}
		return s[:1], s[:2], false
	}
}

type equalityNode struct {
	typ, kind, id int
	scalar        uint64
	children      []int
	entries       [][2]int
}

type refKey struct {
	typ    reflect.Type
	ptr    unsafe.Pointer
	length int
}

type equalityGraph struct {
	types   map[reflect.Type]int
	refs    map[refKey]int
	strings map[string]uint64
	nodes   []equalityNode
}

func (g *equalityGraph) token(s string) uint64 {
	if g.strings[s] == 0 {
		g.strings[s] = uint64(len(g.strings)) + 1
	}
	return g.strings[s]
}

func (g *equalityGraph) node(v reflect.Value) int {
	if !v.IsValid() {
		return 0
	}
	typ := v.Type()
	if g.types[typ] == 0 {
		g.types[typ] = len(g.types) + 1
	}
	n := equalityNode{typ: g.types[typ]}
	var ref refKey
	switch v.Kind() {
	case reflect.Pointer, reflect.Slice, reflect.Map:
		ref = refKey{typ: typ, ptr: v.UnsafePointer()}
		if v.Kind() == reflect.Slice {
			ref.length = v.Len()
		}
		if ref.ptr != nil {
			if prior, ok := g.refs[ref]; ok {
				return prior
			}
			n.id = len(g.nodes)
			// Different slices starting at the same backing address can
			// share identity but require distinct length/child nodes.
			if v.Kind() == reflect.Slice {
				for key, prior := range g.refs {
					if key.typ == typ && key.ptr == ref.ptr {
						n.id = g.nodes[prior].id
						break
					}
				}
			}
			g.refs[ref] = len(g.nodes)
		}
	}
	index := len(g.nodes)
	g.nodes = append(g.nodes, n)
	switch v.Kind() {
	case reflect.Pointer:
		n.kind = 1
		if !v.IsNil() {
			n.children = []int{g.node(v.Elem())}
		}
	case reflect.Slice:
		n.kind = 2
		for i := 0; i < v.Len(); i++ {
			n.children = append(n.children, g.node(v.Index(i)))
		}
	case reflect.Map:
		n.kind = 3
		iter := v.MapRange()
		for iter.Next() {
			n.entries = append(n.entries, [2]int{int(g.token(iter.Key().String())), g.node(iter.Value())})
		}
	case reflect.Interface, reflect.Array, reflect.Struct:
		n.kind = 4
		switch v.Kind() {
		case reflect.Interface:
			if !v.IsNil() {
				n.children = []int{g.node(v.Elem())}
			}
		case reflect.Array:
			for i := 0; i < v.Len(); i++ {
				n.children = append(n.children, g.node(v.Index(i)))
			}
		case reflect.Struct:
			for i := 0; i < v.NumField(); i++ {
				n.children = append(n.children, g.node(v.Field(i)))
			}
		}
	case reflect.Func:
		n.kind = 5
		if !v.IsNil() {
			n.id = 1
		}
	case reflect.Float64:
		n.kind = 6
		f := v.Float()
		if !math.IsNaN(f) {
			if f == 0 {
				f = 0
			}
			n.scalar = math.Float64bits(f) + 1
		}
	case reflect.Int:
		n.scalar = uint64(v.Int())
	case reflect.Uint, reflect.Uint8:
		n.scalar = v.Uint()
	default:
		panic("fixture kind omitted from model encoder: " + v.Kind().String())
	}
	g.nodes[index] = n
	return index
}

func TestGoLeanReflectDeepEqual(t *testing.T) {
	dir := os.Getenv("GOLEAN_REFLECT_DEEP_EQUAL_DIR")
	input, err := os.ReadFile(filepath.Join(dir, "input"))
	if err != nil {
		t.Fatal(err)
	}
	var output, programs strings.Builder
	for i, row := range strings.Split(strings.TrimSpace(string(input)), "\n") {
		var mode, x, y int
		if _, err := fmt.Sscanf(row, "%d %d %d", &mode, &x, &y); err != nil {
			t.Fatalf("row %d: %v", i, err)
		}
		a, b, expected := makeDeepPair(mode, x, y)
		v, w := reflect.ValueOf(a), reflect.ValueOf(b)
		public := reflect.DeepEqual(a, b)
		direct := reflect.GoLeanDeepValueEqual(v, w)
		if public != expected || direct != expected {
			t.Fatalf("row %d (%s): public %t, direct %t, want %t", i, row, public, direct, expected)
		}
		fmt.Fprintf(&output, "%s %s\n", boolWord(public), boolWord(direct))
		g := equalityGraph{make(map[reflect.Type]int), make(map[refKey]int), make(map[string]uint64), []equalityNode{{}}}
		left, right := g.node(v), g.node(w)
		fmt.Fprintf(&programs, "%d %d", left, right)
		for _, n := range g.nodes {
			fmt.Fprintf(&programs, " %d %d %d %d %d %d", n.typ, n.kind, n.id, n.scalar, len(n.children), len(n.entries))
			for _, child := range n.children {
				fmt.Fprintf(&programs, " %d", child)
			}
			for _, entry := range n.entries {
				fmt.Fprintf(&programs, " %d %d", entry[0], entry[1])
			}
		}
		fmt.Fprintln(&programs)
	}
	for name, data := range map[string]string{"programs": programs.String(), "output": output.String()} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
}

func boolWord(b bool) string {
	if b {
		return "1"
	}
	return "0"
}
