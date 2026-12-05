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

func commentObserve[T any](call func() T) (value T, panicked bool) {
	defer func() { panicked = recover() != nil }()
	return call(), false
}

func commentByteWire(text string) string {
	var result strings.Builder
	for i := range len(text) {
		if i != 0 {
			result.WriteByte(',')
		}
		fmt.Fprint(&result, text[i])
	}
	return result.String()
}

func TestGoLeanCommentNode(t *testing.T) {
	file, err := os.Create(os.Getenv("GOLEAN_TEMPLATE_PARSE_COMMENT_NODE"))
	if err != nil {
		t.Fatal(err)
	}
	out := bufio.NewWriter(file)
	emit := func(present, hasTree, hasBuilder, tag, pos int, initial, left, right, body string) {
		t.Helper()
		var tree *Tree
		if hasTree != 0 {
			tree = &Tree{leftDelim: left, rightDelim: right}
		}
		var comment *CommentNode
		if present != 0 {
			comment = &CommentNode{NodeType: NodeType(tag), Pos: Pos(pos), tr: tree, Text: body}
		}
		var builder *strings.Builder
		if hasBuilder != 0 {
			builder = &strings.Builder{}
			builder.WriteString(initial)
		}
		_, writePanic := commentObserve(func() struct{} {
			comment.writeTo(builder)
			return struct{}{}
		})
		text, stringPanic := commentObserve(comment.String)
		foundTree, treePanic := commentObserve(comment.tree)
		copy, copyPanic := commentObserve(comment.Copy)

		fmt.Fprintf(out, "%d %d %d %d %d %d %d %d", present, hasTree, hasBuilder, tag, pos, len(initial), len(left), len(right))
		for _, raw := range []string{initial, left, right, body} {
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
			fmt.Fprint(out, commentByteWire(builder.String()))
		}
		if stringPanic {
			fmt.Fprint(out, "~panic")
		} else {
			fmt.Fprint(out, "~", commentByteWire(text))
		}
		if treePanic {
			fmt.Fprint(out, "~panic")
		} else {
			if foundTree != tree {
				t.Fatal("tree returned a different pointer")
			}
			fmt.Fprintf(out, "~%d", hasTree)
		}
		if copyPanic {
			fmt.Fprintln(out, "~panic")
			return
		}
		fresh := copy.(*CommentNode)
		if fresh.tr != tree {
			t.Fatal("copy changed the comment's tree pointer")
		}
		fmt.Fprintf(out, "~%d,%d,%d,%t:%s\n", fresh.NodeType, fresh.Pos, hasTree, fresh != comment, commentByteWire(fresh.Text))
		fresh.Text = "changed:" + body
		if comment.Text != body {
			t.Fatal("changing the copy modified the source text")
		}
	}

	for present := range 2 {
		for tree := range 2 {
			for builder := range 2 {
				emit(present, tree, builder, -1, math.MinInt, "prefix\x00", "<\xff", "\x00>", "comment")
				emit(present, tree, builder, 20, math.MaxInt, "", "", "", "")
				emit(present, tree, builder, 20, 0, "pre", "{{", "}}", "/* comment */")
				emit(present, tree, builder, 21, -1, "\x00", "«", "»", "\xff")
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
			emit(random.IntN(2), random.IntN(2), random.IntN(2),
				int(random.Uint64()), int(random.Uint64()), raw(), raw(), raw(), raw())
		}
	}
	if err := out.Flush(); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
}
