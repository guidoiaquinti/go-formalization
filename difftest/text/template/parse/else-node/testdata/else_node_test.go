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

func elseNodeObserve[T any](call func() T) (value T, panicked bool) {
	defer func() { panicked = recover() != nil }()
	return call(), false
}

func elseNodeByteWire(text string) string {
	var result strings.Builder
	for i := range len(text) {
		if i != 0 {
			result.WriteByte(',')
		}
		fmt.Fprint(&result, text[i])
	}
	return result.String()
}

func TestGoLeanElseNode(t *testing.T) {
	file, err := os.Create(os.Getenv("GOLEAN_TEMPLATE_PARSE_ELSE_NODE"))
	if err != nil {
		t.Fatal(err)
	}
	out := bufio.NewWriter(file)

	emit := func(present, hasBuilder, kind, pos, line, tree int, initial, left, right string) {
		t.Helper()
		var node *elseNode
		var treePointer *Tree
		if tree != 0 {
			treePointer = &Tree{leftDelim: left, rightDelim: right}
		}
		if present != 0 {
			node = &elseNode{NodeType: NodeType(kind), Pos: Pos(pos), Line: line, tr: treePointer}
		}
		var builder *strings.Builder
		if hasBuilder != 0 {
			builder = &strings.Builder{}
			builder.WriteString(initial)
		}
		_, writePanic := elseNodeObserve(func() struct{} {
			node.writeTo(builder)
			return struct{}{}
		})
		text, stringPanic := elseNodeObserve(node.String)
		foundTree, treePanic := elseNodeObserve(node.tree)
		copy, copyPanic := elseNodeObserve(node.Copy)

		fmt.Fprintf(out, "%d %d %d %d %d %d %d %d", present, hasBuilder, kind, pos, line, tree, len(initial), len(left))
		for _, raw := range []string{initial, left, right} {
			for i := range len(raw) {
				fmt.Fprintf(out, " %d", raw[i])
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
			fmt.Fprint(out, elseNodeByteWire(builder.String()))
		}
		if stringPanic {
			fmt.Fprint(out, "~panic")
		} else {
			fmt.Fprint(out, "~", elseNodeByteWire(text))
		}
		if treePanic {
			fmt.Fprint(out, "~panic")
		} else {
			if foundTree != treePointer {
				t.Fatal("tree returned a different pointer")
			}
			fmt.Fprintf(out, "~%d", tree)
		}
		if copyPanic {
			fmt.Fprintf(out, "~panic~%d\n", node.Type())
			return
		}
		fresh := copy.(*elseNode)
		if fresh.tr != treePointer {
			t.Fatal("copy changed the else node's tree pointer")
		}
		fmt.Fprintf(out, "~%d,%d,%d,%d,%t~%d\n", fresh.NodeType, fresh.Pos, fresh.Line, tree, fresh != node, node.Type())
		fresh.Pos = Pos(pos ^ 1)
		fresh.Line = line ^ 1
		if node.Pos != Pos(pos) || node.Line != line {
			t.Fatal("changing the copy modified the source position or line")
		}
	}

	for present := range 2 {
		for builder := range 2 {
			for tree := range 3 {
				emit(present, builder, -1, math.MinInt, math.MaxInt, tree, "pre\x00", "{{", "}}")
				emit(present, builder, 6, math.MaxInt, math.MinInt, tree, "", "", "")
				emit(present, builder, 7, -1, 0, tree, "pre", "«", "»")
				emit(present, builder, 6, 0, -1, tree, "\xff", "\xff\x00", "\x00\xff")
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
			emit(random.IntN(2), random.IntN(2), int(random.Uint64()), int(random.Uint64()), int(random.Uint64()),
				random.IntN(3), raw(), raw(), raw())
		}
	}
	if err := out.Flush(); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
}
