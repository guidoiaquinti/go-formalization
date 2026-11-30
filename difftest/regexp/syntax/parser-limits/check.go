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

type node struct {
	Op, Runes, Min, Max int
	Size, Height        int
	Children            []int
}

type fixture struct {
	Nodes                                                     []node
	Stack                                                     []int
	Allocations, Runes, Repeats, Sized, Heighted, Force, Root int
	Want                                                      string
}

func main() {
	var cases []fixture
	const instructionLimit = 134217728 / 40
	const runeLimit = 134217728 / 4
	for _, n := range []int{1, 999, 1000, 1001, 1002, instructionLimit - 1, instructionLimit, instructionLimit + 1} {
		for _, runeCount := range []int{0, runeLimit - 1, runeLimit, runeLimit + 1} {
			for _, repeat := range []int{0, 1, 2, instructionLimit - 1, instructionLimit} {
				for size := range 2 {
					for height := range 2 {
						for force := range 2 {
							cases = append(cases, fixture{
								Nodes: []node{{Op: 3, Runes: 4, Size: instructionLimit, Height: 999},
									{Op: 17, Min: 1000, Max: 1000, Children: []int{0}},
									{Op: 17, Min: 0, Max: -1, Children: []int{1}}},
								Stack: []int{0, 1}, Root: 2, Allocations: n, Runes: runeCount, Repeats: repeat, Sized: size, Heighted: height, Force: force,
							})
						}
					}
				}
			}
		}
	}
	for _, depth := range []int{998, 999, 1000, 1001, 1002} {
		nodes := []node{{Op: 3, Runes: 1}}
		for i := 1; i < depth; i++ {
			nodes = append(nodes, node{Op: 13, Children: []int{i - 1}})
		}
		for _, alloc := range []int{999, 1000, 1001, depth} {
			cases = append(cases, fixture{Nodes: nodes, Stack: []int{depth - 2}, Root: depth - 1, Allocations: alloc})
		}
	}
	fixed := len(cases)
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for i := range 20_000 {
			count := 1 + random.Intn(12)
			c := fixture{Root: random.Intn(count), Allocations: []int{count, 999, 1000, 1001, instructionLimit}[i%5],
				Runes: []int{0, 17, runeLimit - 1, runeLimit, runeLimit + 1}[random.Intn(5)], Repeats: random.Intn(41),
				Sized: random.Intn(2), Heighted: random.Intn(2), Force: random.Intn(2)}
			for j := range count {
				op := 1 + random.Intn(19)
				n := node{Op: op, Runes: random.Intn(21), Min: random.Intn(7)}
				n.Max = n.Min + random.Intn(12)
				if j == 0 && op >= 13 && op <= 17 {
					n.Op = 3
				}
				if random.Intn(5) == 0 {
					n.Max = -1
				}
				if n.Op >= 13 && n.Op <= 17 {
					n.Children = []int{random.Intn(j)}
				}
				if (n.Op == 18 || n.Op == 19) && j > 0 {
					for range random.Intn(4) {
						n.Children = append(n.Children, random.Intn(j))
					}
				}
				if c.Sized != 0 && random.Intn(7) == 0 {
					n.Size = 1 + random.Intn(300)
				}
				if c.Heighted != 0 && random.Intn(7) == 0 {
					n.Height = 1 + random.Intn(1000)
				}
				c.Nodes = append(c.Nodes, n)
			}
			for range random.Intn(4) {
				c.Stack = append(c.Stack, random.Intn(count))
			}
			cases = append(cases, c)
		}
	}
	file, err := os.CreateTemp("", "golean-regexp-parser-limits")
	must(err)
	defer os.Remove(file.Name())
	defer file.Close()
	encoder := gob.NewEncoder(file)
	for start := 0; start < len(cases); start += 2000 {
		block := cases[start:min(start+2000, len(cases))]
		var input bytes.Buffer
		for _, c := range block {
			fmt.Fprintf(&input, "%d %d %d %d %d %d %d %d %d", c.Allocations, c.Runes, c.Repeats,
				c.Sized, c.Heighted, c.Force, c.Root, len(c.Stack), len(c.Nodes))
			for _, id := range c.Stack {
				fmt.Fprintf(&input, " %d", id)
			}
			for _, n := range c.Nodes {
				fmt.Fprintf(&input, " %d %d %d %d %d %d %d", n.Op, n.Runes, n.Min, n.Max, n.Size, n.Height, len(n.Children))
				for _, child := range n.Children {
					fmt.Fprintf(&input, " %d", child)
				}
			}
			input.WriteByte('\n')
		}
		for i, lean := range check.LeanRows("godiff-regexp-parser-limits", len(block), &input) {
			c := block[i]
			c.Want = lean
			must(encoder.Encode(c))
		}
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_REGEXP_PARSER_LIMITS", file.Name()))
	must(check.TestInPackage("regexp/syntax", "TestGoLeanParserLimits",
		"difftest/regexp/syntax/parser-limits/testdata/parser_limits_test.go"))
	fmt.Printf("%d parser limit cases agree, including %d boundaries and seeds 17, 2718, 65537\n", len(cases), fixed)
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
