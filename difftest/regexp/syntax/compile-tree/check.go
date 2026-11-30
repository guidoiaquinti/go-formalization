package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math/rand"
	"os"
	"regexp/syntax"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type node struct {
	Op            uint8
	Flags         uint16
	Min, Max, Cap int
	Runes         []rune
	Children      []int
}

type fixture struct {
	Nodes        []node
	Root, Budget int
	Flags        uint16
	Fold         rune
	Runes        []rune
	Want         string
}

type fragment struct {
	entry    uint32
	exits    []uint32
	nullable bool
}

type program struct {
	code       []syntax.Inst
	start, cap int
}

func fresh() *program { return &program{code: []syntax.Inst{{Op: syntax.InstFail}}, cap: 2} }

func (p *program) add(i syntax.Inst, exits bool, nullable bool) fragment {
	entry := uint32(len(p.code))
	p.code = append(p.code, i)
	f := fragment{entry: entry, nullable: nullable}
	if exits {
		f.exits = []uint32{entry * 2}
	}
	return f
}

func (p *program) set(link, value uint32) {
	edge := &p.code[link/2]
	if link%2 == 0 {
		edge.Out = value
	} else {
		edge.Arg = value
	}
}

func (p *program) join(left, right []uint32) []uint32 {
	if len(left) > 0 && len(right) > 0 {
		p.set(left[len(left)-1], right[0])
	}
	return slices.Concat(left, right)
}

func (p *program) patch(f fragment, target uint32) {
	for _, link := range f.exits {
		p.set(link, target)
	}
}

func (p *program) sequence(left, right fragment) fragment {
	if left.entry == 0 || right.entry == 0 {
		return fragment{}
	}
	p.patch(left, right.entry)
	return fragment{left.entry, right.exits, left.nullable && right.nullable}
}

func (p *program) optional(body fragment, nongreedy bool, cycle bool) fragment {
	inst := syntax.Inst{Op: syntax.InstAlt, Out: body.entry}
	exit := 1
	if nongreedy {
		inst.Out, inst.Arg = 0, body.entry
		exit = 0
	}
	entry := p.add(inst, false, true)
	entry.exits = []uint32{entry.entry*2 + uint32(exit)}
	if cycle {
		p.patch(body, entry.entry)
	} else {
		entry.exits = p.join(entry.exits, body.exits)
	}
	return entry
}

func (p *program) rune(runes []rune, flags syntax.Flags) fragment {
	i := syntax.Inst{Op: syntax.InstRune, Rune: runes}
	switch {
	case len(runes) == 1 && flags&syntax.FoldCase != 0 && unicode.SimpleFold(runes[0]) != runes[0]:
		i.Arg = 1
	case len(runes) == 1 || len(runes) == 2 && runes[0] == runes[1]:
		i.Op = syntax.InstRune1
	case slices.Equal(runes, []rune{0, unicode.MaxRune}):
		i.Op = syntax.InstRuneAny
	case slices.Equal(runes, []rune{0, 9, 11, unicode.MaxRune}):
		i.Op = syntax.InstRuneAnyNotNL
	}
	return p.add(i, true, false)
}

func (p *program) capture(slot uint32) fragment {
	p.cap = max(p.cap, int(slot)+1)
	return p.add(syntax.Inst{Op: syntax.InstCapture, Arg: slot}, true, true)
}

func (p *program) compile(nodes []node, index int) (fragment, bool) {
	n := nodes[index]
	op := syntax.Op(n.Op)
	flags := syntax.Flags(n.Flags)
	nop := func() fragment { return p.add(syntax.Inst{Op: syntax.InstNop}, true, true) }
	switch op {
	case syntax.OpNoMatch:
		return fragment{}, true
	case syntax.OpEmptyMatch:
		return nop(), true
	case syntax.OpLiteral:
		if len(n.Runes) == 0 {
			return nop(), true
		}
		f := p.rune(n.Runes[:1], flags)
		for i := 1; i < len(n.Runes); i++ {
			f = p.sequence(f, p.rune(n.Runes[i:i+1], flags))
		}
		return f, true
	case syntax.OpCharClass:
		return p.rune(n.Runes, flags), true
	case syntax.OpAnyChar:
		return p.rune([]rune{0, unicode.MaxRune}, 0), true
	case syntax.OpAnyCharNotNL:
		return p.rune([]rune{0, 9, 11, unicode.MaxRune}, 0), true
	case syntax.OpBeginLine, syntax.OpEndLine, syntax.OpBeginText, syntax.OpEndText, syntax.OpWordBoundary, syntax.OpNoWordBoundary:
		return p.add(syntax.Inst{Op: syntax.InstEmptyWidth, Arg: 1 << (op - syntax.OpBeginLine)}, true, true), true
	case syntax.OpCapture:
		first := p.capture(uint32(2 * n.Cap))
		child, ok := p.compile(nodes, n.Children[0])
		if !ok {
			return fragment{}, false
		}
		last := p.capture(uint32(2*n.Cap + 1))
		return p.sequence(p.sequence(first, child), last), true
	case syntax.OpStar, syntax.OpPlus, syntax.OpQuest:
		child, ok := p.compile(nodes, n.Children[0])
		if !ok {
			return fragment{}, false
		}
		nongreedy := flags&syntax.NonGreedy != 0
		if op == syntax.OpQuest {
			return p.optional(child, nongreedy, false), true
		}
		cycle := p.optional(child, nongreedy, true)
		if op == syntax.OpPlus {
			return fragment{child.entry, cycle.exits, child.nullable}, true
		}
		if child.nullable {
			return p.optional(fragment{child.entry, cycle.exits, true}, nongreedy, false), true
		}
		return cycle, true
	case syntax.OpConcat, syntax.OpAlternate:
		if len(n.Children) == 0 && op == syntax.OpConcat {
			return nop(), true
		}
		var f fragment
		for i, index := range n.Children {
			right, ok := p.compile(nodes, index)
			if !ok {
				return fragment{}, false
			}
			if i == 0 {
				f = right
				continue
			}
			if op == syntax.OpConcat {
				f = p.sequence(f, right)
				continue
			}
			if f.entry == 0 {
				f = right
				continue
			}
			if right.entry == 0 {
				continue
			}
			next := p.add(syntax.Inst{Op: syntax.InstAlt, Out: f.entry, Arg: right.entry}, false, f.nullable || right.nullable)
			next.exits = p.join(f.exits, right.exits)
			f = next
		}
		return f, true
	default:
		return fragment{}, false
	}
}

func (p *program) String() string {
	var out strings.Builder
	fmt.Fprintf(&out, "%d,%d:", p.start, p.cap)
	for j, i := range p.code {
		if j != 0 {
			out.WriteByte(';')
		}
		fmt.Fprintf(&out, "%d,%d,%d:", i.Op, i.Out, i.Arg)
		for k, r := range i.Rune {
			if k != 0 {
				out.WriteByte(',')
			}
			fmt.Fprint(&out, r)
		}
	}
	return out.String()
}

func fragmentWire(p *program, f fragment) string {
	var head, tail uint32
	if len(f.exits) > 0 {
		head, tail = f.exits[0], f.exits[len(f.exits)-1]
	}
	return fmt.Sprintf("%d,%d,%d,%t:%s", f.entry, head, tail, f.nullable, p)
}

func repeatFits(nodes []node, index, budget, product int) bool {
	n := nodes[index]
	if syntax.Op(n.Op) == syntax.OpRepeat {
		if n.Max == 0 {
			return true
		}
		multiplier := n.Max
		if multiplier < 0 {
			multiplier = n.Min
		}
		if multiplier > 0 {
			product *= multiplier
		}
		if product > budget && multiplier > 0 {
			return false
		}
	}
	for _, child := range n.Children {
		if !repeatFits(nodes, child, budget, product) {
			return false
		}
	}
	return true
}

func expected(r fixture) string {
	fold := r.Fold
	for next := unicode.SimpleFold(r.Fold); next != r.Fold; next = unicode.SimpleFold(next) {
		fold = min(fold, next)
	}
	p := fresh()
	runeFragment := p.rune(r.Runes, syntax.Flags(r.Flags))
	parts := []string{strconv.FormatInt(int64(fold), 10), strconv.FormatBool(repeatFits(r.Nodes, r.Root, r.Budget, 1)), fragmentWire(p, runeFragment)}
	p = fresh()
	f, ok := p.compile(r.Nodes, r.Root)
	if !ok {
		const reason = "panic:regexp: unhandled case in compile"
		parts = append(parts, reason, reason)
	} else {
		parts = append(parts, fragmentWire(p, f))
		match := p.add(syntax.Inst{Op: syntax.InstMatch}, false, true)
		p.patch(f, match.entry)
		p.start = int(f.entry)
		parts = append(parts, p.String())
	}
	return strings.Join(parts, "|")
}

func drawTree(random *rand.Rand) []node {
	var nodes []node
	var draw func(int) int
	draw = func(depth int) int {
		index := len(nodes)
		nodes = append(nodes, node{})
		op := syntax.Op(1 + random.Intn(int(syntax.OpAlternate)))
		if depth == 0 {
			op = syntax.Op(1 + random.Intn(int(syntax.OpNoWordBoundary)))
		}
		if op == syntax.OpRepeat && random.Intn(5) != 0 {
			op = syntax.OpStar
		}
		n := node{Op: uint8(op), Flags: uint16(random.Uint32()), Min: random.Intn(7), Max: random.Intn(13) - 1, Cap: random.Intn(24) - 3}
		switch op {
		case syntax.OpLiteral, syntax.OpCharClass:
			for range random.Intn(5) {
				n.Runes = append(n.Runes, []rune{'a', 'k', 'Σ', 'ß', 'ς', 0, unicode.MaxRune, '😀'}[random.Intn(8)])
			}
		case syntax.OpCapture, syntax.OpStar, syntax.OpPlus, syntax.OpQuest, syntax.OpRepeat:
			n.Children = []int{draw(depth - 1)}
		case syntax.OpConcat, syntax.OpAlternate:
			for range random.Intn(4) {
				n.Children = append(n.Children, draw(depth-1))
			}
		}
		nodes[index] = n
		return index
	}
	draw(4)
	return nodes
}

func main() {
	var rows []fixture
	shapes := [][]rune{nil, {}, {0, 0}, {0, unicode.MaxRune}, {0, 9, 11, unicode.MaxRune}, {0, 9, 10, unicode.MaxRune}, {'K'}, {'\u212a'}, {'0'}, {'ß'}, {0xd800}, {-1}, {unicode.MaxRune + 1}, {'A', 'z'}}
	for _, runes := range shapes {
		for op := range 256 {
			nodes := []node{{Op: uint8(op), Runes: runes, Children: []int{1}, Cap: 2, Min: 3, Max: 9}, {Op: uint8(syntax.OpEmptyMatch)}}
			rows = append(rows, fixture{Nodes: nodes, Budget: op % 11, Runes: runes, Fold: rune(op), Flags: uint16(op)})
		}
	}
	for r := rune(0); r <= unicode.MaxRune; r++ {
		if unicode.SimpleFold(r) != r {
			rows = append(rows, fixture{Nodes: []node{{Op: uint8(syntax.OpLiteral), Runes: []rune{r}, Flags: 1}},
				Flags: 1, Fold: r, Runes: []rune{r}})
		}
	}
	for _, r := range []rune{-1, 65, 0x1e943, 0x1e944, unicode.MaxRune + 1} {
		rows = append(rows, fixture{Nodes: []node{{Op: uint8(syntax.OpNoMatch)}}, Runes: []rune{r}, Fold: r})
	}
	for parent := range 14 {
		for child := range 14 {
			for _, budget := range []int{0, 1, 5, 12, 50, 1000} {
				rows = append(rows, fixture{Budget: budget, Nodes: []node{
					{Op: 17, Min: parent, Max: parent - 1, Children: []int{1}},
					{Op: 17, Min: child, Max: child - 1, Children: []int{2}},
					{Op: 2},
				}})
			}
		}
	}
	boundaries := len(rows)
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for i := range 20_000 {
			fold := rune(random.Intn(unicode.MaxRune+3) - 1)
			runes := shapes[random.Intn(len(shapes))]
			if i%4 == 0 {
				runes = []rune{fold}
			}
			rows = append(rows, fixture{Nodes: drawTree(random), Budget: random.Intn(1001), Flags: uint16(random.Uint32()), Fold: fold, Runes: runes})
		}
	}
	var input bytes.Buffer
	for _, r := range rows {
		fmt.Fprintf(&input, "%d %d %d %d %d %d %d", strconv.IntSize, r.Root, r.Budget, r.Flags, r.Fold, len(r.Runes), len(r.Nodes))
		for _, v := range r.Runes {
			fmt.Fprint(&input, " ", v)
		}
		for _, n := range r.Nodes {
			fmt.Fprintf(&input, " %d %d %d %d %d %d %d", n.Op, n.Flags, n.Min, n.Max, n.Cap, len(n.Runes), len(n.Children))
			for _, v := range n.Runes {
				fmt.Fprint(&input, " ", v)
			}
			for _, v := range n.Children {
				fmt.Fprint(&input, " ", v)
			}
		}
		input.WriteByte('\n')
	}
	file, err := os.CreateTemp("", "golean-regexp-compile-tree")
	must(err)
	defer os.Remove(file.Name())
	defer file.Close()
	enc := gob.NewEncoder(file)
	for i, lean := range check.LeanRows("godiff-regexp-syntax-compile-tree", len(rows), &input) {
		row := rows[i]
		row.Want = expected(row)
		if lean != row.Want {
			log.Fatalf("row %d %+v: Lean %q", i, row, lean)
		}
		must(enc.Encode(row))
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_REGEXP_COMPILE_TREE", file.Name()))
	must(check.TestInPackage("regexp/syntax", "TestGoLeanCompileTree", "difftest/regexp/syntax/compile-tree/testdata/compile_tree_test.go"))
	fmt.Printf("%d compiler tree cases agree, including %d boundaries and seeds 17, 2718, 65537\n", len(rows), boundaries)
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
