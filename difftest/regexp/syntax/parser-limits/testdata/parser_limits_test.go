package syntax

import (
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"testing"
)

type limitNode struct {
	Op, Runes, Min, Max, Size, Height int
	Children                          []int
}
type limitFixture struct {
	Nodes                                                     []limitNode
	Stack                                                     []int
	Allocations, Runes, Repeats, Sized, Heighted, Force, Root int
	Want                                                      string
}

func limitObjects(c limitFixture) []*Regexp {
	nodes := make([]*Regexp, 0, len(c.Nodes))
	for _, n := range c.Nodes {
		re := &Regexp{Op: Op(n.Op), Rune: make([]rune, n.Runes), Min: n.Min, Max: n.Max}
		for _, i := range n.Children {
			re.Sub = append(re.Sub, nodes[i])
		}
		nodes = append(nodes, re)
	}
	return nodes
}

func limitParser(c limitFixture, nodes []*Regexp) parser {
	p := parser{numRegexp: c.Allocations, numRunes: c.Runes, repeats: int64(c.Repeats)}
	if c.Sized != 0 {
		p.size = make(map[*Regexp]int64)
	}
	if c.Heighted != 0 {
		p.height = make(map[*Regexp]int)
	}
	for i, n := range c.Nodes {
		if p.size != nil && n.Size != 0 {
			p.size[nodes[i]] = int64(n.Size)
		}
		if p.height != nil && n.Height != 0 {
			p.height[nodes[i]] = n.Height
		}
	}
	for _, id := range c.Stack {
		p.stack = append(p.stack, nodes[id])
	}
	return p
}

func showLimitMap[T ~int | ~int64](catalog map[*Regexp]T, nodes []*Regexp) string {
	if catalog == nil {
		return "-"
	}
	values := make([]string, 0, len(nodes))
	for _, node := range nodes {
		values = append(values, strconv.FormatInt(int64(catalog[node]), 10))
	}
	return strings.Join(values, ",")
}

func limitState(p parser, nodes []*Regexp) string {
	return fmt.Sprintf("%d;%s;%s", p.repeats, showLimitMap(p.size, nodes), showLimitMap(p.height, nodes))
}

func limitCheck(run func()) (issue string) {
	defer func() {
		if problem := recover(); problem != nil {
			issue = fmt.Sprint(problem)
		}
	}()
	run()
	return ""
}

func parserLimitTrace(t *testing.T, c limitFixture) string {
	t.Helper()
	nodes := limitObjects(c)
	root := nodes[c.Root]
	p := limitParser(c, nodes)
	if p.size == nil {
		p.size = make(map[*Regexp]int64)
	}
	size := p.calcSize(root, c.Force != 0)
	observedSize := fmt.Sprintf("%d:%s", size, limitState(p, nodes))
	p = limitParser(c, nodes)
	if p.height == nil {
		p.height = make(map[*Regexp]int)
	}
	height := p.calcHeight(root, c.Force != 0)
	if c.Heighted == 0 {
		// The fixture follows topological order, so a forward pass computes
		// the longest path without recursion or a caller cache.
		lengths := make([]int, len(c.Nodes))
		for i, n := range c.Nodes {
			lengths[i] = 1
			for _, child := range n.Children {
				lengths[i] = max(lengths[i], lengths[child]+1)
			}
		}
		if want := lengths[c.Root]; height != want {
			t.Fatalf("height got %d, want %d", height, want)
		}
	}
	observedHeight := fmt.Sprintf("%d:%s", height, limitState(p, nodes))
	p = limitParser(c, nodes)
	sizeCheck := limitCheck(func() { p.checkSize(root) }) + ":" + limitState(p, nodes)
	p = limitParser(c, nodes)
	heightCheck := limitCheck(func() { p.checkHeight(root) }) + ":" + limitState(p, nodes)
	p = limitParser(c, nodes)
	allCheck := limitCheck(func() { p.checkLimits(root) }) + ":" + limitState(p, nodes)
	return strings.Join([]string{observedSize, observedHeight, sizeCheck, heightCheck, allCheck}, "|")
}

func TestGoLeanParserLimits(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_REGEXP_PARSER_LIMITS"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	decoder := gob.NewDecoder(file)
	for i := 0; ; i++ {
		var c limitFixture
		if err := decoder.Decode(&c); err != nil {
			if err == io.EOF {
				t.Logf("%d parser limit observations per declaration", i)
				return
			}
			t.Fatal(err)
		}
		if got := parserLimitTrace(t, c); got != c.Want {
			t.Fatalf("case %d %+v: Go got %q, Lean predicted %q", i, c, got, c.Want)
		}
	}
}
