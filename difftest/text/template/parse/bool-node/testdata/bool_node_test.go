package parse

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"
)

func boolNodeObservation(run func() string) (result string) {
	defer func() {
		if recover() != nil {
			result = "panic"
		}
	}()
	return run()
}

func TestGoLeanBoolNode(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_TEMPLATE_PARSE_BOOL_NODES"))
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
	scan := bufio.NewScanner(file)
	for scan.Scan() {
		input, want, ok := strings.Cut(scan.Text(), ";")
		fields := strings.Fields(input)
		if !ok || len(fields) < 6 {
			t.Fatalf("malformed case %q", scan.Text())
		}
		values := make([]int, len(fields))
		for i, field := range fields {
			values[i], err = strconv.Atoi(field)
			if err != nil {
				t.Fatal(err)
			}
		}
		var node *BoolNode
		if values[0] != 0 {
			node = &BoolNode{NodeType: NodeType(values[2]), Pos: Pos(values[3]), tr: trees[values[4]], True: values[1] != 0}
		}
		var builder *strings.Builder
		if values[5] != 0 {
			builder = &strings.Builder{}
			for _, b := range values[6:] {
				builder.WriteByte(byte(b))
			}
		}
		text := boolNodeObservation(func() string { return node.String() })
		written := boolNodeObservation(func() string {
			node.writeTo(builder)
			result := builder.String()
			decimal := make([]string, len(result))
			for i := 0; i < len(result); i++ {
				decimal[i] = strconv.Itoa(int(result[i]))
			}
			return strings.Join(decimal, ",")
		})
		tree := boolNodeObservation(func() string { return strconv.Itoa(identity(node.tree())) })
		copied := boolNodeObservation(func() string {
			copy, ok := node.Copy().(*BoolNode)
			if !ok || copy == nil {
				t.Fatal("copy did not return a nonnil *BoolNode")
			}
			return fmt.Sprintf("%d,%d,%d,%t,%t", copy.NodeType, copy.Pos, identity(copy.tr), copy.True, copy != node)
		})
		if got := strings.Join([]string{text, written, tree, copied}, "|"); got != want {
			t.Fatalf("input %q: Go returned %q, want %q", input, got, want)
		}
	}
	if err := scan.Err(); err != nil {
		t.Fatal(err)
	}
}
