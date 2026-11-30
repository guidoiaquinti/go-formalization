package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math/rand"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type tree struct {
	Op, Flags, Min, Max, Cap int
	Runes                    []rune
	Name                     string
	Sub                      []tree
}
type node struct {
	Op, Flags, Min, Max, Cap, Next int
	Runes                          []rune
	Name                           string
	Children                       []int
}
type fixture struct {
	Nodes                 []node
	Roots, Stack          []int
	Flags, Operator, Free int
	Whole, Want           string
}

func literal(s string, flags int) tree { return tree{Op: 3, Runes: []rune(s), Flags: flags} }
func concat(sub ...tree) tree          { return tree{Op: 18, Sub: sub} }
func char(lo, hi rune) tree            { return tree{Op: 4, Runes: []rune{lo, hi}} }
func fixedRepeat(child tree) tree      { return tree{Op: 17, Min: 2, Max: 2, Sub: []tree{child}} }

func makeCase(roots []tree, flags, operator, form, free int, whole string) fixture {
	c := fixture{Flags: flags, Operator: operator, Whole: whole}
	var appendTree func(tree) int
	appendTree = func(t tree) int {
		children := make([]int, 0, len(t.Sub))
		for _, child := range t.Sub {
			children = append(children, appendTree(child))
		}
		c.Nodes = append(c.Nodes, node{Op: t.Op, Flags: t.Flags, Min: t.Min, Max: t.Max, Cap: t.Cap, Name: t.Name, Runes: t.Runes, Children: children})
		return len(c.Nodes)
	}
	for _, root := range roots {
		c.Roots = append(c.Roots, appendTree(root))
	}
	c.Stack = append(c.Stack, c.Roots...)
	switch form {
	case 1, 2, 3, 4:
		op, cap := 128, 0
		if form == 2 || form == 3 {
			cap = 1
		}
		if form == 4 {
			op = 129
		}
		marker := appendTree(tree{Op: op, Flags: flags ^ 0x11, Cap: cap, Name: "group"})
		c.Stack = append([]int{marker}, c.Stack...)
		if form == 3 && len(c.Roots) > 0 {
			bar := appendTree(tree{Op: 129, Flags: flags})
			c.Stack = append([]int{marker, c.Roots[0], bar}, c.Roots[1:]...)
		}
	}
	if free != 0 {
		tail := appendTree(tree{Op: 7})
		first := appendTree(tree{Op: 2})
		c.Nodes[first-1].Next = tail
		c.Free = first
	}
	return c
}

func main() {
	patterns := [][]tree{nil, {{Op: 2}}, {{Op: 2}, {Op: 2}, {Op: 2}},
		{literal("ABC", 0), literal("ABD", 0), literal("AEF", 0), literal("BCX", 0), literal("BCY", 0)},
		{literal("ABC", 1), literal("ABD", 0), literal("AZ", 1)},
		{concat(fixedRepeat(char('a', 'z')), literal("first", 0)), concat(fixedRepeat(char('a', 'z')), literal("second", 0))},
		{char(0, 9), char(11, 0x10ffff), literal("\n", 0)}, {char('B', 'E'), literal("k", 1), literal("x", 0), {Op: 2}},
		{concat(literal("a", 0), literal("b", 0)), concat(literal("a", 0), literal("c", 0))},
		{{Op: 19, Sub: []tree{literal("bb", 0), literal("bc", 0)}}, literal("bc", 0), literal("aa", 0)},
	}
	var cases []fixture
	for _, pattern := range patterns {
		for flags := range 16 {
			for _, op := range []int{18, 19} {
				for form := range 5 {
					for free := range 2 {
						cases = append(cases, makeCase(pattern, flags, op, form, free, "input)tail"))
					}
				}
			}
		}
	}
	fixed := len(cases)
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		var sample func(int) tree
		sample = func(depth int) tree {
			switch random.Intn(8) {
			case 0:
				return tree{Op: 2}
			case 1:
				return char('A', rune('A'+random.Intn(10)))
			case 2:
				return tree{Op: 5 + random.Intn(5)}
			case 3:
				if depth > 0 {
					return concat(sample(depth-1), sample(depth-1))
				}
			case 4:
				if depth > 0 {
					return tree{Op: 19, Sub: []tree{sample(depth - 1), sample(depth - 1)}}
				}
			case 5:
				return fixedRepeat(char('a', 'z'))
			}
			words := []string{"A", "a", "K", "λ", "ABC", "ABD", "AEF", "BCD", "BCD", "zz"}
			return literal(words[random.Intn(len(words))], random.Intn(2))
		}
		for i := range 20_000 {
			var roots []tree
			if i%11 == 0 {
				roots = patterns[random.Intn(len(patterns))]
			} else {
				for range random.Intn(7) {
					roots = append(roots, sample(1+random.Intn(2)))
				}
			}
			cases = append(cases, makeCase(roots, random.Intn(1024), 18+i%2, random.Intn(5), random.Intn(2), "test)tail\xff"))
		}
	}
	file, err := os.CreateTemp("", "golean-regexp-parser-composite")
	must(err)
	defer os.Remove(file.Name())
	defer file.Close()
	encoder := gob.NewEncoder(file)
	for start := 0; start < len(cases); start += 1500 {
		block := cases[start:min(start+1500, len(cases))]
		var input bytes.Buffer
		for _, c := range block {
			fmt.Fprintf(&input, "%d %d %d %d %d %d %d", c.Flags, c.Free, len(c.Roots), len(c.Stack), c.Operator, len(c.Nodes), len(c.Whole))
			for _, list := range [][]int{c.Roots, c.Stack} {
				for _, id := range list {
					fmt.Fprintf(&input, " %d", id)
				}
			}
			for i := range len(c.Whole) {
				fmt.Fprintf(&input, " %d", c.Whole[i])
			}
			for _, n := range c.Nodes {
				fmt.Fprintf(&input, " %d %d %d %d %d %d %d %d %d", n.Op, n.Flags, n.Min, n.Max, n.Cap, n.Next, len(n.Runes), len(n.Children), len(n.Name))
				for _, r := range n.Runes {
					fmt.Fprintf(&input, " %d", r)
				}
				for _, id := range n.Children {
					fmt.Fprintf(&input, " %d", id)
				}
				for i := range len(n.Name) {
					fmt.Fprintf(&input, " %d", n.Name[i])
				}
			}
			input.WriteByte('\n')
		}
		for i, lean := range check.LeanRows("godiff-regexp-parser-composite", len(block), &input) {
			c := block[i]
			c.Want = lean
			must(encoder.Encode(c))
		}
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_REGEXP_PARSER_COMPOSITE", file.Name()))
	must(check.TestInPackage("regexp/syntax", "TestGoLeanParserComposite",
		"difftest/regexp/syntax/parser-composite/testdata/parser_composite_test.go"))
	fmt.Printf("%d parser composite cases agree, including %d boundaries and seeds 17, 2718, 65537\n", len(cases), fixed)
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
