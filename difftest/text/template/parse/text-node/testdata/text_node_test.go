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

func textNodeObserve[T any](call func() T) (value T, panicked bool) {
	defer func() { panicked = recover() != nil }()
	return call(), false
}

func textNodeByteWire(text string) string {
	var result strings.Builder
	for i := range len(text) {
		if i != 0 {
			result.WriteByte(',')
		}
		fmt.Fprint(&result, text[i])
	}
	return result.String()
}

func textNodeBit(value bool) int {
	if value {
		return 1
	}
	return 0
}

func TestGoLeanTextNode(t *testing.T) {
	originalFormat := textFormat
	if originalFormat != "%s" {
		t.Fatalf("unexpected default text format %q", originalFormat)
	}
	defer func() { textFormat = originalFormat }()
	file, err := os.Create(os.Getenv("GOLEAN_TEMPLATE_PARSE_TEXT_NODE"))
	if err != nil {
		t.Fatal(err)
	}
	out := bufio.NewWriter(file)
	trees := []*Tree{nil, {Name: "first"}, {Name: "second"}}
	emit := func(present, hasBuilder, kind, pos, tree, quoted int, initial string, body []byte) {
		t.Helper()
		textFormat = originalFormat
		if quoted != 0 {
			textFormat = "%q"
		}
		var node *TextNode
		if present != 0 {
			node = &TextNode{NodeType: NodeType(kind), Pos: Pos(pos), tr: trees[tree], Text: body}
		}
		var builder *strings.Builder
		if hasBuilder != 0 {
			builder = &strings.Builder{}
			builder.WriteString(initial)
		}
		_, writePanic := textNodeObserve(func() struct{} {
			node.writeTo(builder)
			return struct{}{}
		})
		text, stringPanic := textNodeObserve(node.String)
		foundTree, treePanic := textNodeObserve(node.tree)
		copy, copyPanic := textNodeObserve(node.Copy)

		fmt.Fprintf(out, "%d %d %d %d %d %d %d %d", present, hasBuilder, kind, pos, tree,
			textNodeBit(body != nil), quoted, len(initial))
		for i := range len(initial) {
			fmt.Fprintf(out, " %d", initial[i])
		}
		for _, b := range body {
			fmt.Fprintf(out, " %d", b)
		}
		if writePanic {
			fmt.Fprint(out, "@panic:")
		} else {
			fmt.Fprint(out, "@ok:")
		}
		if builder == nil {
			fmt.Fprint(out, "nil")
		} else {
			fmt.Fprint(out, textNodeByteWire(builder.String()))
		}
		if stringPanic {
			fmt.Fprint(out, "~panic")
		} else {
			fmt.Fprint(out, "~", textNodeByteWire(text))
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
		fresh := copy.(*TextNode)
		if fresh.tr != trees[tree] {
			t.Fatal("copy changed the text's tree pointer")
		}
		separate := len(body) == 0 || (len(fresh.Text) > 0 && &fresh.Text[0] != &node.Text[0])
		fmt.Fprintf(out, "~%d,%d,%d,%t,%t,%t:%s\n", fresh.NodeType, fresh.Pos, tree,
			fresh != node, separate, fresh.Text != nil, textNodeByteWire(string(fresh.Text)))
		if len(body) > 0 && len(fresh.Text) > 0 {
			original := node.Text[0]
			fresh.Text[0] ^= 0xff
			if node.Text[0] != original {
				t.Fatal("changing the copy modified the source text")
			}
		}
	}

	for present := range 2 {
		for builder := range 2 {
			for tree := range trees {
				for quoted := range 2 {
					emit(present, builder, -1, math.MinInt, tree, quoted, "pre\x00", nil)
					emit(present, builder, 0, math.MaxInt, tree, quoted, "", []byte{})
					emit(present, builder, 1, -1, tree, quoted, "pre", []byte("a\t\n\xff\x00\"\\é🙂"))
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		raw := func() []byte {
			data := make([]byte, random.IntN(21))
			for i := range data {
				data[i] = byte(random.Uint32())
			}
			return data
		}
		for range 17_000 {
			var body []byte
			if random.IntN(4) != 0 {
				body = raw()
			}
			emit(random.IntN(2), random.IntN(2), int(random.Uint64()), int(random.Uint64()),
				random.IntN(len(trees)), random.IntN(2), string(raw()), body)
		}
	}
	if err := out.Flush(); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
}
