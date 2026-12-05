package parse

import (
	"bufio"
	"fmt"
	"math/rand/v2"
	"os"
	"strings"
	"testing"
	"unicode"
)

const (
	emptyTreeNil = iota
	emptyTreeComment
	emptyTreeText
	emptyTreeList
	emptyTreeAction
	emptyTreeIf
	emptyTreeRange
	emptyTreeTemplate
	emptyTreeWith
	emptyTreeNilText
	emptyTreeNilList
	emptyTreeUnsupported
)

type emptyTreeFixture struct {
	kind       int
	nilPointer bool
	body       string
	children   []emptyTreeFixture
}

func (f emptyTreeFixture) build() (Node, string) {
	switch f.kind {
	case emptyTreeNil:
		return nil, "true"
	case emptyTreeComment:
		if f.nilPointer {
			return (*CommentNode)(nil), "true"
		}
		return &CommentNode{Text: f.body}, "true"
	case emptyTreeText:
		blank := strings.IndexFunc(f.body, func(r rune) bool { return !unicode.IsSpace(r) }) < 0
		return &TextNode{Text: []byte(f.body)}, fmt.Sprint(blank)
	case emptyTreeList:
		nodes := make([]Node, 0, len(f.children))
		expected := "true"
		for _, child := range f.children {
			built, result := child.build()
			nodes = append(nodes, built)
			if expected == "true" {
				expected = result
			}
		}
		return &ListNode{Nodes: nodes}, expected
	case emptyTreeAction:
		if f.nilPointer {
			return (*ActionNode)(nil), "false"
		}
		return &ActionNode{}, "false"
	case emptyTreeIf:
		if f.nilPointer {
			return (*IfNode)(nil), "false"
		}
		return &IfNode{}, "false"
	case emptyTreeRange:
		if f.nilPointer {
			return (*RangeNode)(nil), "false"
		}
		return &RangeNode{}, "false"
	case emptyTreeTemplate:
		if f.nilPointer {
			return (*TemplateNode)(nil), "false"
		}
		return &TemplateNode{}, "false"
	case emptyTreeWith:
		if f.nilPointer {
			return (*WithNode)(nil), "false"
		}
		return &WithNode{}, "false"
	case emptyTreeNilText:
		return (*TextNode)(nil), "panic"
	case emptyTreeNilList:
		return (*ListNode)(nil), "panic"
	default:
		if f.nilPointer {
			return (*BoolNode)(nil), "panic"
		}
		return &BoolNode{True: true}, "panic"
	}
}

func encodeEmptyTree(out *bufio.Writer, node Node) {
	switch n := node.(type) {
	case nil:
		fmt.Fprintf(out, " %d", emptyTreeNil)
	case *CommentNode:
		fmt.Fprintf(out, " %d", emptyTreeComment)
	case *TextNode:
		if n == nil {
			fmt.Fprintf(out, " %d", emptyTreeNilText)
			return
		}
		fmt.Fprintf(out, " %d %d", emptyTreeText, len(n.Text))
		for _, b := range n.Text {
			fmt.Fprintf(out, " %d", b)
		}
	case *ListNode:
		if n == nil {
			fmt.Fprintf(out, " %d", emptyTreeNilList)
			return
		}
		fmt.Fprintf(out, " %d %d", emptyTreeList, len(n.Nodes))
		for _, child := range n.Nodes {
			encodeEmptyTree(out, child)
		}
	case *ActionNode:
		fmt.Fprintf(out, " %d", emptyTreeAction)
	case *IfNode:
		fmt.Fprintf(out, " %d", emptyTreeIf)
	case *RangeNode:
		fmt.Fprintf(out, " %d", emptyTreeRange)
	case *TemplateNode:
		fmt.Fprintf(out, " %d", emptyTreeTemplate)
	case *WithNode:
		fmt.Fprintf(out, " %d", emptyTreeWith)
	default:
		fmt.Fprintf(out, " %d", emptyTreeUnsupported)
	}
}

func observeEmptyTree(node Node) (result string) {
	defer func() {
		if recover() != nil {
			result = "panic"
		}
	}()
	return fmt.Sprint(IsEmptyTree(node))
}

func TestGoLeanIsEmptyTree(t *testing.T) {
	file, err := os.Create(os.Getenv("GOLEAN_TEMPLATE_PARSE_IS_EMPTY_TREE"))
	if err != nil {
		t.Fatal(err)
	}
	out := bufio.NewWriter(file)
	emit := func(node Node, want string) {
		t.Helper()
		if got := observeEmptyTree(node); got != want {
			t.Fatalf("IsEmptyTree(%T) = %s, want %s", node, got, want)
		}
		encodeEmptyTree(out, node)
		fmt.Fprintf(out, "@%s\n", want)
	}
	for kind := emptyTreeNil; kind <= emptyTreeUnsupported; kind++ {
		for _, nilPointer := range []bool{false, true} {
			node, want := (emptyTreeFixture{kind: kind, nilPointer: nilPointer}).build()
			emit(node, want)
		}
	}
	for _, children := range [][]emptyTreeFixture{
		{{kind: emptyTreeComment}, {kind: emptyTreeText, body: "\u2003\u00a0\n"}},
		{{kind: emptyTreeText, body: "\xff"}, {kind: emptyTreeNilList}},
		{{kind: emptyTreeNilList}, {kind: emptyTreeAction}},
		{{kind: emptyTreeList, children: []emptyTreeFixture{{kind: emptyTreeComment}}}, {kind: emptyTreeUnsupported}},
		{{kind: emptyTreeText, body: "\x00"}},
		{{kind: emptyTreeText, body: "\u200b"}},
	} {
		node, want := (emptyTreeFixture{kind: emptyTreeList, children: children}).build()
		emit(node, want)
	}
	for _, c := range []struct{ input, want string }{
		{"", "true"}, {"\u2003\t\n", "true"}, {"{{/* comment */}}\n ", "true"},
		{"ordinary", "false"}, {"{{.}}", "false"}, {"{{if .}}{{end}}", "false"},
		{"{{range .}}{{end}}", "false"}, {"{{with .}}{{end}}", "false"}, {"{{template \"name\"}}", "false"},
	} {
		tree := New("fixture")
		tree.Mode = ParseComments
		parsed, err := tree.Parse(c.input, "", "", make(map[string]*Tree))
		if err != nil {
			t.Fatal(err)
		}
		emit(parsed.Root, c.want)
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		var generate func(depth int) emptyTreeFixture
		generate = func(depth int) emptyTreeFixture {
			f := emptyTreeFixture{kind: random.IntN(emptyTreeUnsupported + 1), nilPointer: random.IntN(2) == 0}
			if f.kind == emptyTreeText {
				switch random.IntN(4) {
				case 0:
					f.body = "\u2003\u00a0\r\n"
				case 1:
					f.body = "word"
				case 2:
					f.body = ""
				case 3:
					bytes := make([]byte, random.IntN(17))
					for i := range bytes {
						bytes[i] = byte(random.Uint32())
					}
					f.body = string(bytes)
				}
			}
			if f.kind == emptyTreeList && depth > 0 {
				for range random.IntN(5) {
					f.children = append(f.children, generate(depth-1))
				}
			}
			return f
		}
		for range 17_000 {
			f := generate(4)
			if random.IntN(2) == 0 {
				f = emptyTreeFixture{kind: emptyTreeList, children: []emptyTreeFixture{generate(4), f}}
			}
			node, want := f.build()
			emit(node, want)
		}
	}
	if err := out.Flush(); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
}
