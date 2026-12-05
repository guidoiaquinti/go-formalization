package parse

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"
)

func observeControlNode(run func() string) (result string) {
	defer func() {
		if recover() != nil {
			result = "panic"
		}
	}()
	return run()
}

func controlBytes(data string) string {
	decimal := make([]string, len(data)+1)
	decimal[0] = "0"
	for i := range len(data) {
		decimal[i+1] = strconv.Itoa(int(data[i]))
	}
	return strings.Join(decimal, ",")
}

func TestGoLeanControlNodes(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_TEMPLATE_PARSE_CONTROL_NODES"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	scan := bufio.NewScanner(file)
	for scan.Scan() {
		input, want, ok := strings.Cut(scan.Text(), ";")
		fields := strings.Fields(input)
		if !ok || len(fields) < 8 {
			t.Fatalf("malformed case %q", scan.Text())
		}
		values := make([]int, len(fields))
		for i, field := range fields {
			values[i], err = strconv.Atoi(field)
			if err != nil {
				t.Fatal(err)
			}
		}
		leftEnd, rightEnd := 8+values[6], 8+values[6]+values[7]
		raw := func(numbers []int) string {
			data := make([]byte, len(numbers))
			for i, b := range numbers {
				data[i] = byte(b)
			}
			return string(data)
		}
		left, right, initial := raw(values[8:leftEnd]), raw(values[leftEnd:rightEnd]), raw(values[rightEnd:])
		trees := map[int]*Tree{-1: nil,
			0: {Name: "same", leftDelim: left, rightDelim: right},
			1: {Name: "same", leftDelim: left, rightDelim: right}}
		identity := func(tree *Tree) int {
			for id, candidate := range trees {
				if tree == candidate {
					return id
				}
			}
			t.Fatal("returned unknown tree pointer")
			return 0
		}
		observe := func(node Node) string {
			var builder *strings.Builder
			if values[5] != 0 {
				builder = &strings.Builder{}
				builder.WriteString(initial)
			}
			text := observeControlNode(func() string { return controlBytes(node.String()) })
			written := observeControlNode(func() string {
				node.writeTo(builder)
				return controlBytes(builder.String())
			})
			// A panic must leave any live builder unchanged.
			if written == "panic" && builder != nil && builder.String() != initial {
				t.Fatalf("input %q: writeTo panic changed builder contents", input)
			}
			tree := observeControlNode(func() string { return strconv.Itoa(identity(node.tree())) })
			copied := observeControlNode(func() string {
				copy := node.Copy()
				switch copy := copy.(type) {
				case *BreakNode:
					if _, ok := node.(*BreakNode); ok && copy != nil {
						return fmt.Sprintf("%d,%d,%d,%d,%t", copy.NodeType, copy.Pos, copy.Line, identity(copy.tr), copy != node)
					}
				case *ContinueNode:
					if _, ok := node.(*ContinueNode); ok && copy != nil {
						return fmt.Sprintf("%d,%d,%d,%d,%t", copy.NodeType, copy.Pos, copy.Line, identity(copy.tr), copy != node)
					}
				}
				t.Fatalf("copy of %T returned %T with wrong type or nil value", node, copy)
				return ""
			})
			return strings.Join([]string{text, written, tree, copied}, "|")
		}
		var breakNode *BreakNode
		var continueNode *ContinueNode
		if values[0] != 0 {
			breakNode = &BreakNode{NodeType: NodeType(values[1]), Pos: Pos(values[2]), Line: values[3], tr: trees[values[4]]}
			continueNode = &ContinueNode{NodeType: NodeType(values[1]), Pos: Pos(values[2]), Line: values[3], tr: trees[values[4]]}
		}
		got := observe(breakNode) + "|" + observe(continueNode)
		if got != want {
			t.Fatalf("input %q: Go returned %q, want %q", input, got, want)
		}
	}
	if err := scan.Err(); err != nil {
		t.Fatal(err)
	}
}
