package syntax

import (
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
	"unsafe"
)

type parserLeadFixture struct {
	Depth, Fan, Leaf, Flags, Length, Cut, Recycle, Free, Op int
	Raw, Want                                               string
}

type parserLeadGraph struct {
	parse parser
	nodes []*Regexp
	ids   map[*Regexp]int
	root  *Regexp
}

func newParserLeadGraph(c parserLeadFixture) parserLeadGraph {
	node := func(id int, op Op, flags Flags, runes []rune, children ...*Regexp) *Regexp {
		clone := slices.Clone(runes)
		return &Regexp{Op: op, Flags: flags, Rune: clone, Sub: children, Min: -id, Max: id, Cap: id, Name: "A"}
	}
	first := node(1, Op(c.Leaf), Flags(c.Flags), []rune{-1, 65, 107, 0xfffd, 0x1f600}[:c.Length])
	second := node(2, OpLiteral, 0, []rune{'a'})
	third := node(3, OpAnyChar, 0, nil)
	freeA := node(4, OpCapture, 2, nil, second)
	freeB := node(5, OpRepeat, 4, nil, third)
	freeA.Sub0[0] = freeB
	root := first
	nodes := []*Regexp{nil, first, second, third, freeA, freeB}
	for i := range c.Depth {
		children := []*Regexp{root, second, third}
		root = node(6+i, OpConcat, Flags(c.Flags+i), nil, children[:c.Fan]...)
		nodes = append(nodes, root)
	}
	p := parser{height: make(map[*Regexp]int), size: make(map[*Regexp]int64), numRegexp: len(nodes) - 1}
	if c.Free != 0 {
		p.free = freeA
	}
	ids := make(map[*Regexp]int, len(nodes))
	for id, n := range nodes[1:] {
		p.height[n] = 7
		p.size[n] = 9
		ids[n] = id + 1
	}
	return parserLeadGraph{parse: p, nodes: nodes, ids: ids, root: root}
}

func parserLeadNums[T ~int | ~int32](values []T) string {
	text := make([]string, 0, len(values))
	for _, i := range values {
		text = append(text, strconv.Itoa(int(i)))
	}
	return strings.Join(text, ",")
}

func parserLeadBit(b bool) int {
	if b {
		return 1
	}
	return 0
}

func (g *parserLeadGraph) snapshot(out *Regexp) string {
	if out != nil && g.ids[out] == 0 {
		g.ids[out] = len(g.nodes)
		g.nodes = append(g.nodes, out)
	}
	var trace []string
	for _, node := range g.nodes[1:] {
		_, height := g.parse.height[node]
		_, size := g.parse.size[node]
		children := make([]int, 0, len(node.Sub))
		for _, child := range node.Sub {
			children = append(children, g.ids[child])
		}
		trace = append(trace, fmt.Sprintf("%d,%d,%d,%d,%d,%d,%d,%d,%d/%s/%s",
			node.Op, node.Flags, node.Min, node.Max, node.Cap, g.ids[node.Sub0[0]], parserLeadBit(height), parserLeadBit(size),
			len(node.Name), parserLeadNums(node.Rune), parserLeadNums(children)))
	}
	return fmt.Sprintf("%d,%d,%d;%s", g.ids[out], g.ids[g.parse.free], g.parse.numRegexp, strings.Join(trace, ":"))
}

func parserLeadTrace(t *testing.T, c parserLeadFixture) string {
	t.Helper()
	p := newParserLeadGraph(c)
	allocated := p.snapshot(p.parse.newRegexp(Op(c.Op)))
	p = newParserLeadGraph(c)
	p.parse.reuse(p.root)
	recycled := p.snapshot(p.root)
	p = newParserLeadGraph(c)
	text, flag := p.parse.leadingString(p.root)
	first := p.parse.leadingRegexp(p.root)
	leading := fmt.Sprintf("%s/%d/%d", parserLeadNums(text), flag, p.ids[first])
	p = newParserLeadGraph(c)
	trimmedText := p.snapshot(p.parse.removeLeadingString(p.root, c.Cut))
	p = newParserLeadGraph(c)
	trimmed := p.snapshot(p.parse.removeLeadingRegexp(p.root, c.Recycle != 0))
	parsed := literalRegexp(c.Raw, Flags(c.Flags))
	if !slices.Equal(parsed.Rune, []rune(c.Raw)) {
		t.Fatal("literal representation disagrees with Go UTF-8 decoding")
	}
	inline := parserLeadBit(unsafe.SliceData(parsed.Rune) == &parsed.Rune0[0])
	literal := fmt.Sprintf("%d,%d,%d/%s/%s", parsed.Op, parsed.Flags, inline,
		parserLeadNums(parsed.Rune), parserLeadNums(parsed.Rune0[:]))
	return strings.Join([]string{allocated, recycled, leading, trimmedText, trimmed, literal}, "|")
}

func TestGoLeanParserLeading(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_REGEXP_PARSER_LEADING"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	decoder := gob.NewDecoder(file)
	for i := 0; ; i++ {
		var c parserLeadFixture
		if err := decoder.Decode(&c); err != nil {
			if err == io.EOF {
				t.Logf("%d parser leading observations per declaration", i)
				return
			}
			t.Fatal(err)
		}
		if got := parserLeadTrace(t, c); got != c.Want {
			t.Fatalf("case %d %+v: Go got %q, Lean predicted %q", i, c, got, c.Want)
		}
	}
}
