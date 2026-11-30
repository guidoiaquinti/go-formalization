package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math"
	"math/rand"
	"os"
	"unicode"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type node struct {
	Op, Flags, Min, Max int
	Name                string
	Runes               []rune
	Children            []int
}
type fixture struct {
	Rune                                                                      rune
	Force, Root, Start, Last, Flags, WriteFlags, Map, InitialID, InitialFlags int
	Nodes                                                                     []node
	Want                                                                      string
}

func main() {
	var cases []fixture
	common := []node{{Op: 3, Runes: []rune{'K', '\n'}, Flags: 1}, {Op: 3, Runes: []rune{'k', '?'}},
		{Op: 18, Children: []int{0, 1, 0}}, {Op: 17, Flags: 32, Min: 1, Max: -1, Children: []int{2}}}
	for r := range 0x10000 {
		cases = append(cases, fixture{Rune: rune(r), Force: r % 2, Root: r % 4, Start: r % 4, Last: r / 4 % 4,
			Flags: r % 256, WriteFlags: r / 7 % 256, Map: r % 2, InitialID: r/11%5 - 1, InitialFlags: r / 15 % 256, Nodes: common})
	}
	for _, r := range []rune{math.MinInt32, -1, 0, 7, 9, 10, 11, 12, 13, 31, 32, '-', '[', '\\', 0x7f, 0xad,
		0xff, 0x100, 0x17f, 0x200d, 0x212a, 0xd800, 0xffff, 0x10000, 0x1e943, unicode.MaxRune, unicode.MaxRune + 1, math.MaxInt32} {
		for force := range 2 {
			for _, classes := range [][]rune{nil, {0, unicode.MaxRune}, {0, 9, 11, unicode.MaxRune}, {0, 44, 46, unicode.MaxRune},
				{'K', 'K', 'k', 'k'}, {1, 8, 10, 10}, {'-', '-'}, {'-', '_'}} {
				tree := []node{{Op: 4, Runes: classes}, {Op: 5}, {Op: 6}, {Op: 7}, {Op: 10, Flags: 256},
					{Op: 19, Children: []int{0, 1, 2, 3, 4, 1}}, {Op: 13, Name: "named_1", Children: []int{5}}}
				cases = append(cases, fixture{Rune: r, Force: force, Root: 6, Start: 2, Last: 2, Flags: 23, WriteFlags: 15,
					Map: 1, InitialID: 0, InitialFlags: 8, Nodes: tree})
			}
		}
	}
	fixed := len(cases)
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		interesting := []rune{0, 1, 7, 9, 10, 13, 40, 41, 45, 46, 65, 90, 97, 122, 125, 'ſ', 'K', 0xad, 0xfffd, 0x1f600}
		for i := range 20_000 {
			size := 1 + random.Intn(10)
			c := fixture{Rune: rune(random.Uint32()), Force: random.Intn(2), Root: random.Intn(size),
				Start: random.Intn(size), Last: random.Intn(size), Flags: random.Intn(256), WriteFlags: random.Intn(256),
				Map: random.Intn(2), InitialID: random.Intn(size+1) - 1, InitialFlags: random.Intn(256)}
			if i%2 == 0 {
				c.Rune = rune(random.Intn(unicode.MaxRune + 1))
			}
			for j := range size {
				op := 1 + random.Intn(23)
				n := node{Op: op, Flags: random.Intn(1024), Min: random.Intn(8)}
				n.Max = n.Min + random.Intn(6)
				if i%3 == 0 {
					n.Max = -1
				}
				if n.Op >= 13 && n.Op <= 17 {
					if j == 0 {
						n.Op = 3
					} else {
						n.Children = []int{random.Intn(j)}
					}
				}
				if n.Op == 3 {
					for range random.Intn(6) {
						n.Runes = append(n.Runes, interesting[random.Intn(len(interesting))])
					}
				}
				if n.Op == 4 {
					point := rune(random.Intn(140))
					for range random.Intn(5) {
						last := point + rune(random.Intn(4))
						n.Runes = append(n.Runes, point, last)
						point = last + 2 + rune(random.Intn(3))
					}
				}
				if n.Op == 13 && j%2 == 0 {
					n.Name = []string{"name", "_a", "1", "\x00\xff"}[random.Intn(4)]
				}
				if (n.Op == 18 || n.Op == 19) && j > 0 {
					for range random.Intn(4) {
						n.Children = append(n.Children, random.Intn(j))
					}
				}
				c.Nodes = append(c.Nodes, n)
			}
			cases = append(cases, c)
		}
	}
	file, err := os.CreateTemp("", "golean-regexp-print")
	must(err)
	defer os.Remove(file.Name())
	defer file.Close()
	encoder := gob.NewEncoder(file)
	for start := 0; start < len(cases); start += 2000 {
		block := cases[start:min(start+2000, len(cases))]
		var input bytes.Buffer
		for _, c := range block {
			fmt.Fprintf(&input, "%d %d %d %d %d %d %d %d %d %d %d", c.Rune, c.Force, c.Root, c.Start, c.Last, c.Flags,
				c.WriteFlags, c.Map, c.InitialID, c.InitialFlags, len(c.Nodes))
			for _, n := range c.Nodes {
				fmt.Fprintf(&input, " %d %d %d %d %d %d %d", n.Op, n.Flags, n.Min, n.Max, len(n.Name), len(n.Runes), len(n.Children))
				for i := range len(n.Name) {
					fmt.Fprintf(&input, " %d", n.Name[i])
				}
				for _, r := range n.Runes {
					fmt.Fprintf(&input, " %d", r)
				}
				for _, child := range n.Children {
					fmt.Fprintf(&input, " %d", child)
				}
			}
			input.WriteByte('\n')
		}
		for i, lean := range check.LeanRows("godiff-regexp-print", len(block), &input) {
			c := block[i]
			c.Want = lean
			must(encoder.Encode(c))
		}
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_REGEXP_PRINT", file.Name()))
	must(check.TestInPackage("regexp/syntax", "TestGoLeanRegexpPrint",
		"difftest/regexp/syntax/regexp-print/testdata/regexp_print_test.go"))
	fmt.Printf("%d regexp print cases agree, including %d boundaries and seeds 17, 2718, 65537\n", len(cases), fixed)
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
