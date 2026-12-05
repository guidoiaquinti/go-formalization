package parse

import (
	"bufio"
	"fmt"
	"math/rand/v2"
	"os"
	"reflect"
	"strings"
	"testing"
)

func newTreeByteWire(text string) string {
	var result strings.Builder
	for i := range len(text) {
		if i != 0 {
			result.WriteByte(',')
		}
		fmt.Fprint(&result, text[i])
	}
	return result.String()
}

func newTreeBit(value bool) int {
	if value {
		return 1
	}
	return 0
}

func TestGoLeanNewTree(t *testing.T) {
	file, err := os.Create(os.Getenv("GOLEAN_TEMPLATE_PARSE_NEW_TREE"))
	if err != nil {
		t.Fatal(err)
	}
	out := bufio.NewWriter(file)
	pool := []map[string]any{nil, {}, {}, {"x": func() string { return "ordinary" }}}
	identities := make(map[uintptr]int, len(pool))
	for id, entry := range pool {
		identities[reflect.ValueOf(entry).Pointer()] = id
	}
	emit := func(name string, tags []int, capacity int) {
		t.Helper()
		var funcs []map[string]any
		if tags != nil {
			funcs = make([]map[string]any, len(tags), capacity)
			for index, id := range tags {
				funcs[index] = pool[id]
			}
		}
		first := New(name, funcs...)
		second := New(name, funcs...)
		if funcs == nil {
			second = New(name)
		}
		if first == nil || second == nil || first.Name != name || second.Name != name {
			t.Fatalf("constructor name or allocation mismatch for %q", name)
		}
		zero := func(tree *Tree) bool {
			scrubbed := *tree
			scrubbed.Name = ""
			scrubbed.funcs = nil
			return reflect.DeepEqual(scrubbed, Tree{})
		}
		zeroFields := zero(first) && zero(second)
		if !zeroFields {
			t.Fatalf("fields outside Name and funcs were initialized for %q", name)
		}
		aliases := func(tree *Tree) bool {
			if cap(tree.funcs) == 0 || cap(funcs) == 0 {
				return false
			}
			return &tree.funcs[:1][0] == &funcs[:1][0]
		}
		for _, tree := range []*Tree{first, second} {
			if (tree.funcs == nil) != (funcs == nil) || len(tree.funcs) != len(funcs) ||
				cap(tree.funcs) != cap(funcs) || aliases(tree) != (cap(funcs) > 0) {
				t.Fatalf("function-slice header mismatch for %q", name)
			}
			for index, entry := range tree.funcs {
				if reflect.ValueOf(entry).Pointer() != reflect.ValueOf(funcs[index]).Pointer() {
					t.Fatalf("function-map identity mismatch for %q at %d", name, index)
				}
			}
		}

		fmt.Fprintf(out, "%d %d %d", newTreeBit(tags != nil), capacity, len(tags))
		for _, id := range tags {
			fmt.Fprintf(out, " %d", id)
		}
		for i := range len(name) {
			fmt.Fprintf(out, " %d", name[i])
		}
		fmt.Fprintf(out, "@%s~%t,%d,%t:", newTreeByteWire(first.Name), first.funcs != nil, cap(first.funcs), aliases(first))
		for index, entry := range first.funcs {
			if index != 0 {
				fmt.Fprint(out, ",")
			}
			fmt.Fprint(out, identities[reflect.ValueOf(entry).Pointer()])
		}
		fmt.Fprintf(out, "~%t~%t\n", zeroFields, first != second)
		first.Name = "changed:" + name
		if second.Name != name {
			t.Fatal("changing the first tree modified the second")
		}
	}
	for _, name := range []string{"", "t", "nested name", "é🙂", "\x00", "\xff"} {
		emit(name, nil, 0)
		emit(name, []int{}, 0)
		emit(name, []int{}, 4)
		emit(name, []int{0}, 1)
		emit(name, []int{1, 2, 1}, 3)
		emit(name, []int{0, 3, 0, 2}, 8)
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 17_000 {
			name := make([]byte, random.IntN(21))
			for i := range name {
				name[i] = byte(random.Uint32())
			}
			var tags []int
			capacity := 0
			if random.IntN(3) != 0 {
				tags = make([]int, random.IntN(8))
				capacity = len(tags) + random.IntN(6)
				for i := range tags {
					tags[i] = random.IntN(len(pool))
				}
			}
			emit(string(name), tags, capacity)
		}
	}
	if err := out.Flush(); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
}
