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

func stringNodeObserve[T any](call func() T) (value T, panicked bool) {
	defer func() { panicked = recover() != nil }()
	return call(), false
}

func stringNodeByteWire(text string) string {
	var result strings.Builder
	for i := range len(text) {
		if i != 0 {
			result.WriteByte(',')
		}
		fmt.Fprint(&result, text[i])
	}
	return result.String()
}

func TestGoLeanStringNode(t *testing.T) {
	file, err := os.Create(os.Getenv("GOLEAN_TEMPLATE_PARSE_STRING_NODE"))
	if err != nil {
		t.Fatal(err)
	}
	out := bufio.NewWriter(file)
	trees := []*Tree{nil, {Name: "first"}, {Name: "second"}}
	emit := func(present, hasBuilder, kind, pos, tree int, initial, quoted, body string) {
		t.Helper()
		var node *StringNode
		if present != 0 {
			node = &StringNode{NodeType: NodeType(kind), Pos: Pos(pos), tr: trees[tree], Quoted: quoted, Text: body}
		}
		var builder *strings.Builder
		if hasBuilder != 0 {
			builder = &strings.Builder{}
			builder.WriteString(initial)
		}
		_, writePanic := stringNodeObserve(func() struct{} {
			node.writeTo(builder)
			return struct{}{}
		})
		text, stringPanic := stringNodeObserve(node.String)
		foundTree, treePanic := stringNodeObserve(node.tree)
		copy, copyPanic := stringNodeObserve(node.Copy)

		fmt.Fprintf(out, "%d %d %d %d %d %d %d", present, hasBuilder, kind, pos, tree, len(initial), len(quoted))
		for _, raw := range []string{initial, quoted, body} {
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
			fmt.Fprint(out, stringNodeByteWire(builder.String()))
		}
		if stringPanic {
			fmt.Fprint(out, "~panic")
		} else {
			fmt.Fprint(out, "~", stringNodeByteWire(text))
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
		fresh := copy.(*StringNode)
		if fresh.tr != trees[tree] {
			t.Fatal("copy changed the string's tree pointer")
		}
		fmt.Fprintf(out, "~%d,%d,%d,%t:%s:%s\n", fresh.NodeType, fresh.Pos, tree,
			fresh != node, stringNodeByteWire(fresh.Quoted), stringNodeByteWire(fresh.Text))
		fresh.Quoted = "changed:" + quoted
		fresh.Text = "changed:" + body
		if node.Quoted != quoted || node.Text != body {
			t.Fatal("changing the copy modified the source text")
		}
	}

	for present := range 2 {
		for builder := range 2 {
			for tree := range trees {
				emit(present, builder, -1, math.MinInt, tree, "pre\x00", "\"a\\n\"", "a\n")
				emit(present, builder, 16, math.MaxInt, tree, "", "", "")
				emit(present, builder, 17, -1, tree, "pre", "`é🙂`", "é🙂")
				emit(present, builder, 16, 0, tree, "\xff", "\xff\x00", "\x00\xff")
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
			emit(random.IntN(2), random.IntN(2), int(random.Uint64()), int(random.Uint64()),
				random.IntN(len(trees)), raw(), raw(), raw())
		}
	}
	if err := out.Flush(); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
}
