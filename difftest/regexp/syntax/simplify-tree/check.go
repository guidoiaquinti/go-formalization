package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"maps"
	"math/rand"
	"os"
	"regexp/syntax"
	"slices"
	"strconv"
	"strings"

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
	Nodes                        []node
	Root, Unary, Child, Original int
	Flags                        uint16
	Want                         string
}

func materialize(spec []node) []syntax.Regexp {
	nodes := make([]syntax.Regexp, len(spec))
	for i, n := range spec {
		nodes[i] = syntax.Regexp{Op: syntax.Op(n.Op), Flags: syntax.Flags(n.Flags), Min: n.Min, Max: n.Max, Cap: n.Cap, Name: "x", Rune: n.Runes}
		for _, child := range n.Children {
			var pointer *syntax.Regexp
			if child >= 0 {
				pointer = &nodes[child]
			}
			nodes[i].Sub = append(nodes[i].Sub, pointer)
		}
	}
	return nodes
}

func unary(op syntax.Op, flags syntax.Flags, child, original *syntax.Regexp) *syntax.Regexp {
	if child == nil {
		panic("nil pointer")
	}
	greed := flags & syntax.NonGreedy
	if child.Op == syntax.OpEmptyMatch || child.Op == op && child.Flags&syntax.NonGreedy == greed {
		return child
	}
	if original != nil && original.Op == op && original.Flags&syntax.NonGreedy == greed {
		if len(original.Sub) == 0 {
			panic("bounds")
		}
		if original.Sub[0] == child {
			return original
		}
	}
	return &syntax.Regexp{Op: op, Flags: flags, Sub: []*syntax.Regexp{child}}
}

func concat(sub ...*syntax.Regexp) *syntax.Regexp {
	return &syntax.Regexp{Op: syntax.OpConcat, Sub: sub}
}

func expand(n *syntax.Regexp) *syntax.Regexp {
	if n == nil {
		return nil
	}
	switch n.Op {
	case syntax.OpCapture, syntax.OpConcat, syntax.OpAlternate:
		newChildren := make([]*syntax.Regexp, len(n.Sub))
		for i, child := range n.Sub {
			newChildren[i] = expand(child)
		}
		if slices.Equal(newChildren, n.Sub) {
			return n
		}
		copied := *n
		copied.Sub, copied.Rune = newChildren, nil
		return &copied
	case syntax.OpStar, syntax.OpPlus, syntax.OpQuest:
		if len(n.Sub) == 0 {
			panic("bounds")
		}
		return unary(n.Op, n.Flags, expand(n.Sub[0]), n)
	case syntax.OpRepeat:
	default:
		return n
	}
	low, high := n.Min, n.Max
	if low == 0 && high == 0 {
		return &syntax.Regexp{Op: syntax.OpEmptyMatch}
	}
	if len(n.Sub) == 0 {
		panic("bounds")
	}
	child := expand(n.Sub[0])
	if low == 1 && high == 1 {
		return child
	}
	if high == -1 {
		if low == 0 {
			return unary(syntax.OpStar, n.Flags, child, nil)
		}
		closed := unary(syntax.OpPlus, n.Flags, child, nil)
		if low == 1 {
			return closed
		}
		return concat(append(slices.Repeat([]*syntax.Regexp{child}, max(0, low-1)), closed)...)
	}
	parts := slices.Repeat([]*syntax.Regexp{child}, max(0, low))
	if high > low {
		tails := slices.Repeat([]*syntax.Regexp{child}, high-low)
		var optional *syntax.Regexp
		for _, item := range tails {
			if optional != nil {
				item = concat(item, optional)
			}
			optional = unary(syntax.OpQuest, n.Flags, item, nil)
		}
		if len(parts) == 0 {
			return optional
		}
		parts = append(parts, optional)
	}
	if len(parts) == 0 {
		return &syntax.Regexp{Op: syntax.OpNoMatch}
	}
	return concat(parts...)
}

func render(nodes []syntax.Regexp, result *syntax.Regexp) string {
	original := make(map[*syntax.Regexp]string)
	for i := range nodes {
		original[&nodes[i]] = fmt.Sprintf("o%d", i)
	}
	seen := make(map[*syntax.Regexp]string)
	next := 0
	var visit func(*syntax.Regexp) string
	visit = func(n *syntax.Regexp) string {
		if n == nil {
			return "-"
		}
		if id, ok := seen[n]; ok {
			return id
		}
		id, known := original[n]
		if !known {
			id = fmt.Sprintf("n%d", next)
			next++
		}
		seen[n] = id
		var rr, nn, child []string
		for _, r := range n.Rune {
			rr = append(rr, strconv.Itoa(int(r)))
		}
		for i := range len(n.Name) {
			nn = append(nn, strconv.Itoa(int(n.Name[i])))
		}
		for _, sub := range n.Sub {
			child = append(child, visit(sub))
		}
		return fmt.Sprintf("%s=%d,%d,%d,%d,%d:%s:%s[%s]", id, n.Op, n.Flags, n.Min, n.Max, n.Cap,
			strings.Join(rr, ","), strings.Join(nn, ","), strings.Join(child, ";"))
	}
	return visit(result)
}

type language map[string]bool

func concatLanguage(a, b language) language {
	out := language{}
	for x := range a {
		for y := range b {
			if len(x)+len(y) <= 3 {
				out[x+y] = true
			}
		}
	}
	return out
}

func boundedLanguage(n *syntax.Regexp, memo map[*syntax.Regexp]language) language {
	if n == nil {
		return language{}
	}
	if v, ok := memo[n]; ok {
		return v
	}
	epsilon := language{"": true}
	out := language{}
	join := func(a language) { maps.Copy(out, a) }
	switch n.Op {
	case syntax.OpEmptyMatch:
		out = epsilon
	case syntax.OpLiteral:
		if word := string(n.Rune); len(word) <= 3 {
			out[word] = true
		}
	case syntax.OpCapture:
		if len(n.Sub) == 1 {
			out = boundedLanguage(n.Sub[0], memo)
		}
	case syntax.OpConcat:
		out = epsilon
		for _, child := range n.Sub {
			out = concatLanguage(out, boundedLanguage(child, memo))
		}
	case syntax.OpAlternate:
		for _, child := range n.Sub {
			join(boundedLanguage(child, memo))
		}
	case syntax.OpStar, syntax.OpPlus, syntax.OpQuest, syntax.OpRepeat:
		if len(n.Sub) != 1 {
			break
		}
		lo, hi := n.Min, n.Max
		switch n.Op {
		case syntax.OpStar:
			lo, hi = 0, -1
		case syntax.OpPlus:
			lo, hi = 1, -1
		case syntax.OpQuest:
			lo, hi = 0, 1
		}
		if hi == -1 {
			hi = lo + 3
		}
		child := boundedLanguage(n.Sub[0], memo)
		acc := epsilon
		for n := 0; n <= hi; n++ {
			if n >= lo {
				join(acc)
			}
			acc = concatLanguage(acc, child)
		}
	}
	memo[n] = out
	return out
}

func validGrammar(nodes []node) bool {
	for _, n := range nodes {
		switch syntax.Op(n.Op) {
		case syntax.OpCapture, syntax.OpStar, syntax.OpPlus, syntax.OpQuest:
			if len(n.Children) != 1 {
				return false
			}
		case syntax.OpRepeat:
			if len(n.Children) != 1 || n.Min < 0 || (n.Max != -1 && n.Max < n.Min) {
				return false
			}
		case syntax.OpConcat, syntax.OpAlternate, syntax.OpNoMatch, syntax.OpEmptyMatch, syntax.OpLiteral:
		default:
			return false
		}
		if slices.Contains(n.Children, -1) {
			return false
		}
	}
	return true
}

func expected(row fixture) string {
	nodes := materialize(row.Nodes)
	at := func(index int) *syntax.Regexp {
		if index < 0 {
			return nil
		}
		return &nodes[index]
	}
	record := func(call func() *syntax.Regexp) (result string) {
		defer func() {
			if err := recover(); err != nil {
				reason, ok := err.(string)
				if !ok || reason != "bounds" && reason != "nil pointer" {
					panic(err)
				}
				result = "panic:" + reason
			}
		}()
		return render(nodes, call())
	}
	root := at(row.Root)
	tree := record(func() *syntax.Regexp {
		out := expand(root)
		if validGrammar(row.Nodes) && !maps.Equal(boundedLanguage(root, make(map[*syntax.Regexp]language)),
			boundedLanguage(out, make(map[*syntax.Regexp]language))) {
			log.Fatalf("changed bounded language: %+v", row)
		}
		return out
	})
	return tree + "|" + record(func() *syntax.Regexp {
		return unary(syntax.Op(row.Unary), syntax.Flags(row.Flags), at(row.Child), at(row.Original))
	})
}

func drawTree(random *rand.Rand) []node {
	var nodes []node
	operators := []syntax.Op{syntax.OpNoMatch, syntax.OpEmptyMatch, syntax.OpLiteral, syntax.OpCapture,
		syntax.OpStar, syntax.OpPlus, syntax.OpQuest, syntax.OpRepeat, syntax.OpConcat, syntax.OpAlternate}
	var draw func(int) int
	draw = func(depth int) int {
		index := len(nodes)
		nodes = append(nodes, node{})
		opts := operators
		if depth == 0 {
			opts = operators[:3]
		}
		op := opts[random.Intn(len(opts))]
		lo := random.Intn(5)
		hi := lo + random.Intn(4)
		if random.Intn(6) == 0 {
			hi = -1
		}
		n := node{Op: uint8(op), Flags: uint16(random.Intn(1024)), Min: lo, Max: hi, Cap: random.Intn(5)}
		if op == syntax.OpLiteral || random.Intn(7) == 0 {
			n.Runes = []rune{'a' + rune(random.Intn(2))}
			if random.Intn(8) == 0 {
				n.Runes = append(n.Runes, 'b')
			}
		}
		switch op {
		case syntax.OpCapture, syntax.OpStar, syntax.OpPlus, syntax.OpQuest, syntax.OpRepeat:
			n.Children = []int{draw(depth - 1)}
		case syntax.OpConcat, syntax.OpAlternate:
			for i := range random.Intn(4) {
				if i > 0 && random.Intn(4) == 0 {
					n.Children = append(n.Children, n.Children[0])
				} else {
					n.Children = append(n.Children, draw(depth-1))
				}
			}
		}
		nodes[index] = n
		return index
	}
	draw(3)
	return nodes
}

func main() {
	var rows []fixture
	for op := range 22 {
		for child := range 22 {
			for flag := range 4 {
				for bound := -1; bound <= 6; bound++ {
					nodes := []node{{Op: uint8(op), Flags: uint16(flag>>1) << 5, Min: flag, Max: bound, Runes: []rune{'b'}, Children: []int{1}},
						{Op: uint8(child), Flags: uint16(flag&1) << 5, Min: 0, Max: bound, Children: []int{2}, Runes: []rune{'a'}}, {Op: 3, Runes: []rune{'a'}}}
					rows = append(rows, fixture{Nodes: nodes, Unary: 14 + op%3, Flags: uint16(flag&1) << 5, Original: 0, Child: 1})
				}
			}
		}
	}
	for _, op := range []int{14, 15, 16, 17} {
		rows = append(rows, fixture{Nodes: []node{{Op: uint8(op), Min: 1, Max: 2}}, Root: 0, Unary: op, Child: -1, Original: 0})
		rows = append(rows, fixture{Nodes: []node{{Op: uint8(op)}, {Op: 3}}, Root: -1, Unary: op, Child: 1, Original: 0})
	}
	boundaries := len(rows)
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for range 20_000 {
			nodes := drawTree(random)
			rows = append(rows, fixture{Nodes: nodes, Unary: 14 + random.Intn(3), Flags: uint16(random.Intn(65536)),
				Child: random.Intn(len(nodes)+1) - 1, Original: random.Intn(len(nodes)+1) - 1})
		}
	}
	var input bytes.Buffer
	for _, r := range rows {
		fmt.Fprintf(&input, "%d %d %d %d %d %d", r.Root, r.Unary, r.Flags, r.Child, r.Original, len(r.Nodes))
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
	file, err := os.CreateTemp("", "golean-regexp-simplify")
	must(err)
	defer os.Remove(file.Name())
	defer file.Close()
	enc := gob.NewEncoder(file)
	for i, lean := range check.LeanRows("godiff-regexp-syntax-simplify-tree", len(rows), &input) {
		row := rows[i]
		row.Want = expected(row)
		if lean != row.Want {
			log.Fatalf("row %d %+v: Lean %q", i, row, lean)
		}
		must(enc.Encode(row))
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_REGEXP_SIMPLIFY", file.Name()))
	must(check.TestInPackage("regexp/syntax", "TestGoLeanSimplifyTree",
		"difftest/regexp/syntax/simplify-tree/testdata/simplify_tree_test.go"))
	fmt.Printf("%d tree simplification cases agree, including %d boundaries and seeds 17, 2718, 65537\n", len(rows), boundaries)
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
