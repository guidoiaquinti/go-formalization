package parse

import (
	"bufio"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"strings"
	"testing"
)

func observeTreeFunctionLookup(tree *Tree, name string) (found, panicked bool) {
	defer func() { panicked = recover() != nil }()
	return tree.hasFunction(name), false
}

func treeFunctionWire(text string) string {
	var result strings.Builder
	for i := range len(text) {
		if i != 0 {
			result.WriteByte(',')
		}
		fmt.Fprint(&result, text[i])
	}
	return result.String()
}

func TestGoLeanTreeFunctionsTemplate(t *testing.T) {
	file, err := os.Create(os.Getenv("GOLEAN_TEMPLATE_PARSE_TREE_FUNCTIONS_TEMPLATE"))
	if err != nil {
		t.Fatal(err)
	}
	out := bufio.NewWriter(file)
	var typedNilFunc func()
	values := []any{nil, nil, typedNilFunc, func() string { return "ordinary" }, 42}
	pipes := []*PipeNode{nil, {}, {IsAssign: true}}
	emit := func(receiver, pos, line, pipe int, name string, tags []int) {
		t.Helper()
		var maps []map[string]any
		if tags != nil {
			maps = make([]map[string]any, len(tags))
			for i, tag := range tags {
				if tag == 0 {
					continue
				}
				m := make(map[string]any)
				if exact := (tag - 1) / 5; exact != 0 {
					m[name] = values[exact]
				}
				if alternate := (tag - 1) % 5; alternate != 0 {
					m[name+"\x00"] = values[alternate]
				}
				maps[i] = m
			}
		}
		var tree *Tree
		if receiver != 0 {
			tree = &Tree{Name: "source", ParseName: "parent", funcs: maps, leftDelim: "{{", rightDelim: "}}"}
		}
		found, panicked := observeTreeFunctionLookup(tree, name)
		first := tree.newTemplate(Pos(pos), line, name, pipes[pipe])
		second := tree.newTemplate(Pos(pos), line, name, pipes[pipe])
		if first == nil || second == nil || first.tr != tree || second.tr != tree ||
			first.Pipe != pipes[pipe] || second.Pipe != pipes[pipe] {
			t.Fatal("newTemplate changed an input identity")
		}
		fmt.Fprintf(out, "%d %d %d %d %d", receiver, pos, line, pipe, len(name))
		for i := range len(name) {
			fmt.Fprintf(out, " %d", name[i])
		}
		for _, tag := range tags {
			fmt.Fprintf(out, " %d", tag)
		}
		if panicked {
			fmt.Fprint(out, "@panic")
		} else {
			fmt.Fprintf(out, "@%t", found)
		}
		fmt.Fprintf(out, "~%d,%d,%d,%d,%d,%t:%s\n", first.NodeType, first.Pos, first.Line,
			receiver, pipe, first != second, treeFunctionWire(first.Name))
		first.Name = "changed:" + name
		if second.Name != name {
			t.Fatal("changing the first template changed the second")
		}
	}
	for receiver := range 3 {
		for pipe := range pipes {
			for i, tags := range [][]int{nil, {}, {0, 1, 5}, {6}, {6, 11}, {16}, {21}, {11, 6}} {
				names := []string{"", "func", "FUNC", "é", "break", "continue", "quoted\x00", "\xff"}
				emit(receiver, math.MinInt, math.MaxInt, pipe, names[i], tags)
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 17_000 {
			name := make([]byte, random.IntN(21))
			for i := range name {
				name[i] = byte(random.Uint32())
			}
			var tags []int
			if random.IntN(3) != 0 {
				tags = make([]int, random.IntN(8))
				for i := range tags {
					tags[i] = random.IntN(26)
				}
			}
			emit(random.IntN(3), int(random.Uint64()), int(random.Uint64()), random.IntN(len(pipes)), string(name), tags)
		}
	}
	if err := out.Flush(); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
}
