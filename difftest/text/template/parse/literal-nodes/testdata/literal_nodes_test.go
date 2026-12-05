package parse

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"
)

func literalObservation(run func() string) (result string) {
	defer func() {
		if recover() != nil {
			result = "panic"
		}
	}()
	return run()
}

func TestGoLeanLiteralNodes(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_TEMPLATE_PARSE_LITERAL_NODES"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	trees := map[int]*Tree{-1: nil, 0: {Name: "same"}, 1: {Name: "same"}}
	identity := func(tree *Tree) int {
		for id, candidate := range trees {
			if tree == candidate {
				return id
			}
		}
		t.Fatal("returned unknown tree pointer")
		return 0
	}
	observe := func(node Node, builderPresent bool, initial []int) string {
		var builder *strings.Builder
		if builderPresent {
			builder = &strings.Builder{}
			for _, b := range initial {
				builder.WriteByte(byte(b))
			}
		}
		tag := literalObservation(func() string { return strconv.Itoa(int(node.Type())) })
		text := literalObservation(node.String)
		written := literalObservation(func() string {
			node.writeTo(builder)
			result := builder.String()
			decimal := make([]string, len(result))
			for i := range len(result) {
				decimal[i] = strconv.Itoa(int(result[i]))
			}
			return strings.Join(decimal, ",")
		})
		tree := literalObservation(func() string { return strconv.Itoa(identity(node.tree())) })
		copied := literalObservation(func() string {
			copy := node.Copy()
			switch copy := copy.(type) {
			case *DotNode:
				if _, ok := node.(*DotNode); ok && copy != nil {
					return fmt.Sprintf("%d,%d,%d,%t", copy.NodeType, copy.Pos, identity(copy.tr), copy != node)
				}
			case *NilNode:
				if _, ok := node.(*NilNode); ok && copy != nil {
					return fmt.Sprintf("%d,%d,%d,%t", copy.NodeType, copy.Pos, identity(copy.tr), copy != node)
				}
			}
			t.Fatalf("copy of %T returned %T with wrong type or nil value", node, copy)
			return ""
		})
		return strings.Join([]string{tag, text, written, tree, copied}, "|")
	}
	scan := bufio.NewScanner(file)
	for scan.Scan() {
		input, want, ok := strings.Cut(scan.Text(), ";")
		fields := strings.Fields(input)
		if !ok || len(fields) < 5 {
			t.Fatalf("malformed case %q", scan.Text())
		}
		values := make([]int, len(fields))
		for i, field := range fields {
			values[i], err = strconv.Atoi(field)
			if err != nil {
				t.Fatal(err)
			}
		}
		var dot *DotNode
		var nilNode *NilNode
		if values[0] != 0 {
			dot = &DotNode{NodeType: NodeType(values[1]), Pos: Pos(values[2]), tr: trees[values[3]]}
			nilNode = &NilNode{NodeType: NodeType(values[1]), Pos: Pos(values[2]), tr: trees[values[3]]}
		}
		got := observe(dot, values[4] != 0, values[5:]) + "|" + observe(nilNode, values[4] != 0, values[5:])
		if got != want {
			t.Fatalf("input %q: Go returned %q, want %q", input, got, want)
		}
	}
	if err := scan.Err(); err != nil {
		t.Fatal(err)
	}
}
