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
)

type compositeNode struct {
	Op, Flags, Min, Max, Cap, Next int
	Runes                          []rune
	Name                           string
	Children                       []int
}
type compositeFixture struct {
	Nodes                 []compositeNode
	Roots, Stack          []int
	Flags, Operator, Free int
	Whole, Want           string
}

type compositeParser struct {
	state parser
	roots []*Regexp
	ids   map[*Regexp]int
}

func compositeInputs(c compositeFixture) compositeParser {
	nodes := []*Regexp{nil}
	ids := make(map[*Regexp]int)
	for _, n := range c.Nodes {
		re := &Regexp{Op: Op(n.Op), Flags: Flags(n.Flags), Min: n.Min, Max: n.Max, Cap: n.Cap, Name: n.Name, Rune: slices.Clone(n.Runes)}
		for _, id := range n.Children {
			re.Sub = append(re.Sub, nodes[id])
		}
		if n.Next != 0 {
			re.Sub0[0] = nodes[n.Next]
		}
		ids[re] = len(nodes)
		nodes = append(nodes, re)
	}
	p := parser{flags: Flags(c.Flags), free: nodes[c.Free], numRegexp: len(c.Nodes), wholeRegexp: c.Whole}
	for _, id := range c.Stack {
		p.stack = append(p.stack, nodes[id])
	}
	var roots []*Regexp
	for _, id := range c.Roots {
		roots = append(roots, nodes[id])
	}
	return compositeParser{p, roots, ids}
}

func compositeBytes(s string) string {
	values := make([]string, 0, len(s))
	for i := range len(s) {
		values = append(values, strconv.Itoa(int(s[i])))
	}
	return strings.Join(values, ",")
}

func compositeTree(re *Regexp) string {
	children := make([]string, 0, len(re.Sub))
	for _, child := range re.Sub {
		children = append(children, compositeTree(child))
	}
	runes := make([]string, 0, len(re.Rune))
	for _, r := range re.Rune {
		runes = append(runes, strconv.FormatInt(int64(r), 10))
	}
	return fmt.Sprintf("%d,%d,%d,%d,%d/%s/%s(%s)", re.Op, re.Flags, re.Cap, re.Min, re.Max,
		strings.Join(runes, ","), compositeBytes(re.Name), strings.Join(children, ","))
}

func (p compositeParser) receipt(out ...*Regexp) string {
	compositeList := func(nodes []*Regexp) string {
		values := make([]string, 0, len(nodes))
		for _, n := range nodes {
			values = append(values, compositeTree(n))
		}
		return strings.Join(values, ":")
	}
	var free []string
	for node := p.state.free; node != nil; node = node.Sub0[0] {
		id, ok := p.ids[node]
		if !ok {
			id = -1
		}
		free = append(free, strconv.Itoa(id))
	}
	return fmt.Sprintf("%d,%d,%d,%d;%s;%s;%s", p.state.flags, p.state.numRunes, p.state.repeats, p.state.numRegexp,
		strings.Join(free, ","), compositeList(p.state.stack), compositeList(out))
}

func compositeTrace(c compositeFixture) string {
	p := compositeInputs(c)
	collapsed := p.state.collapse(p.roots, Op(c.Operator))
	collapseResult := p.receipt(collapsed)
	p = compositeInputs(c)
	factored := p.state.factor(p.roots)
	factorResult := p.receipt(factored...)
	p = compositeInputs(c)
	joined := p.state.concat()
	concatResult := p.receipt(joined)
	p = compositeInputs(c)
	alternated := p.state.alternate()
	alternateResult := p.receipt(alternated)
	p = compositeInputs(c)
	p.state.parseVerticalBar()
	barResult := p.receipt()
	p = compositeInputs(c)
	status := ""
	if err := p.state.parseRightParen(); err != nil {
		e := err.(*Error)
		status = string(e.Code) + ":" + compositeBytes(e.Expr)
	}
	return strings.Join([]string{collapseResult, factorResult, concatResult, alternateResult, barResult, status + ";" + p.receipt()}, "|")
}

func TestGoLeanParserComposite(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_REGEXP_PARSER_COMPOSITE"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	decoder := gob.NewDecoder(file)
	for i := 0; ; i++ {
		var c compositeFixture
		if err := decoder.Decode(&c); err != nil {
			if err == io.EOF {
				t.Logf("%d parser composite observations per declaration", i)
				return
			}
			t.Fatal(err)
		}
		got, want := strings.Split(compositeTrace(c), "|"), strings.Split(c.Want, "|")
		c.Want = ""
		for part, value := range got {
			if value != want[part] {
				t.Fatalf("case %d operation %d %+v: Go got %q, Lean predicted %q", i, part, c, value, want[part])
			}
		}
	}
}
