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

func variableObserve[T any](call func() T) (value T, panicked bool) {
	defer func() { panicked = recover() != nil }()
	return call(), false
}

func variableByteWire(text string) string {
	var result strings.Builder
	for i := range len(text) {
		if i != 0 {
			result.WriteByte(',')
		}
		fmt.Fprint(&result, text[i])
	}
	return result.String()
}

func variableBit(value bool) int {
	if value {
		return 1
	}
	return 0
}

func TestGoLeanVariableNode(t *testing.T) {
	file, err := os.Create(os.Getenv("GOLEAN_TEMPLATE_PARSE_VARIABLE_NODE"))
	if err != nil {
		t.Fatal(err)
	}
	out := bufio.NewWriter(file)
	trees := []*Tree{nil, {Name: "first"}, {Name: "second"}}
	emit := func(present, hasBuilder, kind, pos, tree int, initial string, identifiers []string) {
		t.Helper()
		var node *VariableNode
		if present != 0 {
			node = &VariableNode{NodeType: NodeType(kind), Pos: Pos(pos), tr: trees[tree], Ident: identifiers}
		}
		var builder *strings.Builder
		if hasBuilder != 0 {
			builder = &strings.Builder{}
			builder.WriteString(initial)
		}
		_, writePanic := variableObserve(func() struct{} {
			node.writeTo(builder)
			return struct{}{}
		})
		text, stringPanic := variableObserve(node.String)
		foundTree, treePanic := variableObserve(node.tree)
		copy, copyPanic := variableObserve(node.Copy)

		fmt.Fprintf(out, "%d %d %d %d %d %d %d", present, hasBuilder, kind, pos, tree,
			variableBit(identifiers != nil), len(initial))
		for i := range len(initial) {
			fmt.Fprintf(out, " %d", initial[i])
		}
		for _, identifier := range identifiers {
			fmt.Fprintf(out, " %d", len(identifier))
			for j := range len(identifier) {
				fmt.Fprintf(out, " %d", identifier[j])
			}
		}
		if writePanic {
			fmt.Fprint(out, "@panic:")
		} else {
			fmt.Fprint(out, "@ok:")
		}
		if builder == nil {
			fmt.Fprint(out, "nil")
		} else {
			fmt.Fprint(out, variableByteWire(builder.String()))
		}
		if stringPanic {
			fmt.Fprint(out, "~panic")
		} else {
			fmt.Fprint(out, "~", variableByteWire(text))
		}
		if treePanic {
			fmt.Fprint(out, "~panic")
		} else {
			if foundTree != trees[tree] {
				t.Fatal("tree returned a different pointer")
			}
			fmt.Fprintf(out, "~%d", tree)
		}
		if copyPanic {
			fmt.Fprintln(out, "~panic")
			return
		}
		fresh := copy.(*VariableNode)
		if fresh.tr != trees[tree] {
			t.Fatal("copy changed the variable's tree pointer")
		}
		separate := len(identifiers) == 0 || (len(fresh.Ident) > 0 && &fresh.Ident[0] != &node.Ident[0])
		fmt.Fprintf(out, "~%d,%d,%d,%t,%t,%t", fresh.NodeType, fresh.Pos, tree, fresh.Ident != nil, fresh != node, separate)
		for _, identifier := range fresh.Ident {
			fmt.Fprintf(out, "|%d:%s", len(identifier), variableByteWire(identifier))
		}
		fmt.Fprintln(out)
		if len(identifiers) > 0 && len(fresh.Ident) > 0 {
			original := node.Ident[0]
			fresh.Ident[0] = "changed:" + original
			if node.Ident[0] != original {
				t.Fatal("writing a copy identifier changed the original")
			}
		}
	}

	for present := range 2 {
		for builder := range 2 {
			for tree := range trees {
				for _, ids := range [][]string{nil, {}, {""}, {"$variable", "\x00\xff", "field"}} {
					for _, pos := range []int{math.MinInt, 0, math.MaxInt} {
						emit(present, builder, -1, pos, tree, "prefix\x00", ids)
					}
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		raw := func() string {
			data := make([]byte, random.IntN(21))
			for i := range data {
				data[i] = byte(random.Uint32())
			}
			return string(data)
		}
		for range 17_000 {
			var identifiers []string
			if random.IntN(3) != 0 {
				identifiers = make([]string, random.IntN(5), 7)
				for i := range identifiers {
					identifiers[i] = raw()
				}
			}
			emit(random.IntN(2), random.IntN(2), int(random.Uint64()), int(random.Uint64()),
				random.IntN(len(trees)), raw(), identifiers)
		}
	}
	if err := out.Flush(); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
}
