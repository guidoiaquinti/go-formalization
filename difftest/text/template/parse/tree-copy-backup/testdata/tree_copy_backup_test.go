package parse

import (
	"bufio"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

type treeCopyTestNode struct {
	Node
	fails bool
}

func (n *treeCopyTestNode) Copy() Node {
	if n.fails {
		panic("root child copy sentinel")
	}
	copied := *n
	return &copied
}

func treeCopyObserve[T any](call func() T) (value T, panicked bool) {
	defer func() { panicked = recover() != nil }()
	return call(), false
}

func treeCopyWire(text string) string {
	var result strings.Builder
	for i := range len(text) {
		if i != 0 {
			result.WriteByte(',')
		}
		fmt.Fprint(&result, text[i])
	}
	return result.String()
}

func TestGoLeanTreeCopyBackup(t *testing.T) {
	file, err := os.Create(os.Getenv("GOLEAN_TEMPLATE_PARSE_TREE_COPY_BACKUP"))
	if err != nil {
		t.Fatal(err)
	}
	out := bufio.NewWriter(file)
	emit := func(present, rootTag, peek int, name, parseName, text, left, right string) {
		t.Helper()
		var tree *Tree
		if present != 0 {
			tree = &Tree{Name: name, ParseName: parseName, text: text,
				leftDelim: left, rightDelim: right, Mode: ParseComments | SkipFuncCheck,
				funcs: []map[string]any{{}}, lex: &lexer{},
				token: [3]item{{typ: itemText, pos: -1, line: 7, val: "token"},
					{typ: itemError, pos: 8, line: -3, val: "\xff"}, {typ: itemString, pos: 3, line: 4, val: "quoted"}},
				peekCount: peek, vars: []string{"$v"}, treeSet: map[string]*Tree{"reuse": nil},
				actionLine: -1, rangeDepth: 2, stackDepth: 3}
			if rootTag != 0 {
				tree.Root = &ListNode{NodeType: NodeText, Pos: -19, tr: tree}
				if rootTag > 1 {
					tree.Root.Nodes = []Node{&treeCopyTestNode{fails: rootTag == 3}}
				}
			}
		}

		copy, copyPanic := treeCopyObserve(tree.Copy)
		var before Tree
		if tree != nil {
			before = *tree
		}
		_, backupPanic := treeCopyObserve(func() struct{} {
			tree.backup()
			return struct{}{}
		})

		fmt.Fprintf(out, "%d %d %d %d", present, rootTag, peek, strconv.IntSize)
		for _, raw := range []string{name, parseName, text, left, right} {
			fmt.Fprintf(out, " %d", len(raw))
			for i := range len(raw) {
				fmt.Fprintf(out, " %d", raw[i])
			}
		}
		switch {
		case copyPanic:
			fmt.Fprint(out, "@panic")
		case copy == nil:
			fmt.Fprint(out, "@nil")
		default:
			root := 0
			if copy.Root != nil {
				if before.Root == nil || copy.Root == before.Root || copy.Root.tr != tree ||
					copy.Root.Pos != before.Root.Pos || copy.Root.NodeType != NodeList ||
					len(copy.Root.Nodes) != len(before.Root.Nodes) {
					t.Fatal("Tree.Copy did not preserve independently copied root metadata")
				}
				root = 9
				if len(copy.Root.Nodes) != 0 {
					if copy.Root.Nodes[0] == before.Root.Nodes[0] {
						t.Fatal("Tree.Copy shared the root child")
					}
					root = 10
				}
			}
			zero := *copy
			zero.Name, zero.ParseName, zero.text, zero.leftDelim, zero.rightDelim, zero.Root = "", "", "", "", "", nil
			reset := reflect.DeepEqual(zero, Tree{})
			fmt.Fprintf(out, "@%s|%s|%s|%s|%s|%d|%t|%t", treeCopyWire(copy.Name), treeCopyWire(copy.ParseName),
				treeCopyWire(copy.text), treeCopyWire(copy.leftDelim), treeCopyWire(copy.rightDelim), root, copy != tree, reset)
		}
		if backupPanic {
			fmt.Fprintln(out, "~panic")
		} else {
			after := *tree
			after.peekCount = before.peekCount
			untouched := reflect.DeepEqual(after, before) && tree.Root == before.Root && tree.lex == before.lex
			fmt.Fprintf(out, "~%d,%t\n", tree.peekCount, untouched)
		}
	}

	for present := range 2 {
		for root := range 4 {
			for _, peek := range []int{math.MinInt, -1, 0, 1, 2, 3, 4, math.MaxInt} {
				emit(present, root, peek, "name\x00", "\xffparent", "text\n", "{{", "}}")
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
			emit(random.IntN(2), random.IntN(4), int(random.Uint64()), raw(), raw(), raw(), raw(), raw())
		}
	}
	if err := out.Flush(); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
}
