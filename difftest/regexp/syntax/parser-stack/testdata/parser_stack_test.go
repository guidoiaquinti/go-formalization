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

type parserStackFixture struct {
	Count, Lower, Upper, LowerFlags, UpperFlags, Source, Flags, Free, Captures int
	Rune, RuneFlags, Operator, Repeat, Min, Max, Nested, Short                 int
	Perl, Want                                                                 string
}

func newParserStackGraph(c parserStackFixture) parserLeadGraph {
	lower := &Regexp{Op: Op(c.Lower), Flags: Flags(c.LowerFlags), Rune: []rune{'A', 'b'}}
	upper := &Regexp{Op: Op(c.Upper), Flags: Flags(c.UpperFlags), Min: 500, Max: 1000}
	older := &Regexp{Op: OpLiteral, Rune: []rune{'m'}}
	if upper.Op == OpLiteral {
		upper.Rune = []rune{'a'}
	}
	if upper.Op == OpRepeat {
		upper.Sub = []*Regexp{older}
	}
	freeA := &Regexp{Op: OpEmptyMatch, Flags: 19}
	freeB := &Regexp{Op: OpBeginLine}
	freeA.Sub0[0] = freeB
	incoming := &Regexp{Op: OpCharClass, Flags: 19}
	switch c.Source {
	case 0:
		incoming.Rune = []rune{'a', 'a'}
	case 1:
		incoming.Rune = []rune{'A', 'A', 'a', 'a'}
	case 2:
		incoming.Rune = []rune{0x100, 0x101}
	case 3:
		incoming.Rune = []rune{'k', 'k', 'K', 'K'}
	case 4:
		incoming.Rune = []rune{10, 15, 19, 25}
	default:
		incoming.Op = OpLiteral
		incoming.Rune = []rune{'F'}
	}
	nodes := []*Regexp{nil, lower, upper, older, freeA, freeB, incoming}
	ids := make(map[*Regexp]int, len(nodes))
	for i, n := range nodes[1:] {
		ids[n] = i + 1
	}
	stack := []*Regexp{older, lower, upper}
	p := parser{stack: stack[3-c.Count:], flags: Flags(c.Flags), numRegexp: 6, numCap: c.Captures}
	if c.Free != 0 {
		p.free = freeA
	}
	return parserLeadGraph{parse: p, nodes: nodes, ids: ids}
}

func stackBytes(raw string) string {
	values := make([]string, 0, len(raw))
	for i := range len(raw) {
		values = append(values, strconv.Itoa(int(raw[i])))
	}
	return strings.Join(values, ",")
}

func stackResult(rest string, err error) string {
	if err == nil {
		return stackBytes(rest)
	}
	e := err.(*Error)
	return fmt.Sprintf("%s:%s", e.Code, stackBytes(e.Expr))
}

func stackReceipt(g *parserLeadGraph, out *Regexp) string {
	var numbers []int
	for _, node := range g.parse.stack {
		if g.ids[node] == 0 {
			g.ids[node] = len(g.nodes)
			g.nodes = append(g.nodes, node)
		}
		numbers = append(numbers, g.ids[node])
	}
	graph := g.snapshot(out)
	var names []string
	for _, node := range g.nodes[1:] {
		names = append(names, stackBytes(node.Name))
	}
	return fmt.Sprintf("%d,%d,%d,%d,%s;%s;%s", g.parse.flags, g.parse.numCap, g.parse.numRunes, g.parse.repeats,
		parserLeadNums(numbers), graph, strings.Join(names, ":"))
}

func parserStackTrace(c parserStackFixture) string {
	g := newParserStackGraph(c)
	combined := g.parse.maybeConcat(rune(c.Rune), Flags(c.RuneFlags))
	maybe := fmt.Sprintf("%t;%s", combined, stackReceipt(&g, nil))
	g = newParserStackGraph(c)
	pushed := stackReceipt(&g, g.parse.push(g.nodes[6]))
	g = newParserStackGraph(c)
	g.parse.literal(rune(c.Rune))
	literal := stackReceipt(&g, nil)
	g = newParserStackGraph(c)
	operated := stackReceipt(&g, g.parse.op(Op(c.Operator)))
	g = newParserStackGraph(c)
	after := "xy"
	if c.Short != 0 {
		after = "?xy"
	}
	last := ""
	if c.Nested != 0 {
		last = "+**" + after
	}
	remaining, err := g.parse.repeat(Op(c.Repeat), c.Min, c.Max, "**"+after, after, last)
	repeated := stackResult(remaining, err) + ";" + stackReceipt(&g, nil)
	g = newParserStackGraph(c)
	remaining, err = g.parse.parsePerlFlags("(?" + c.Perl)
	flags := stackResult(remaining, err) + ";" + stackReceipt(&g, nil)
	return strings.Join([]string{maybe, pushed, literal, operated, repeated, flags}, "|")
}

func TestGoLeanParserStack(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_REGEXP_PARSER_STACK"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	decoder := gob.NewDecoder(file)
	for i := 0; ; i++ {
		var c parserStackFixture
		if err := decoder.Decode(&c); err != nil {
			if err == io.EOF {
				t.Logf("%d parser stack observations per declaration", i)
				return
			}
			t.Fatal(err)
		}
		got, want := strings.Split(parserStackTrace(c), "|"), strings.Split(c.Want, "|")
		c.Want = ""
		for op, actual := range got {
			if actual != want[op] {
				t.Fatalf("case %d operation %d %+v: Go got %q, Lean predicted %q", i, op, c, actual, want[op])
			}
		}
	}
}
