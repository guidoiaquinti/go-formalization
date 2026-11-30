package main

import (
	"bufio"
	"encoding/gob"
	"fmt"
	"log"
	"math/rand"
	"os"
	"regexp/syntax"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type node struct {
	Op, Flags, Min, Max, Cap int
	Runes                    []rune
	Children                 []int
	Name                     string
}

type fixture struct {
	X, Y    int
	Nodes   []node
	Initial []string
	Want    string
}

func main() {
	file, err := os.CreateTemp("", "golean-tree-metadata-*")
	must(err)
	defer os.Remove(file.Name())
	writer := bufio.NewWriter(file)
	encoder := gob.NewEncoder(writer)
	compare := func(label string, rows []fixture) {
		var input strings.Builder
		word := func(s string) {
			fmt.Fprint(&input, " ", len(s))
			for i := range len(s) {
				fmt.Fprint(&input, " ", s[i])
			}
		}
		for _, row := range rows {
			fmt.Fprint(&input, row.X, " ", row.Y, " ", len(row.Nodes), " ", len(row.Initial))
			for _, v := range row.Initial {
				word(v)
			}
			for _, n := range row.Nodes {
				fmt.Fprint(&input, " ", n.Op, " ", n.Flags, " ", n.Min, " ", n.Max, " ", n.Cap, " ", len(n.Runes), " ", len(n.Children))
				for _, r := range n.Runes {
					fmt.Fprint(&input, " ", r)
				}
				for _, child := range n.Children {
					fmt.Fprint(&input, " ", child)
				}
				word(n.Name)
			}
			input.WriteByte('\n')
		}
		for i, got := range check.LeanRows("godiff-regexp-syntax-tree-metadata", len(rows), strings.NewReader(input.String())) {
			rows[i].Want = got
			must(encoder.Encode(rows[i]))
		}
		fmt.Printf("%s: %d regexp tree rows\n", label, len(rows))
	}
	var fixed []fixture
	for op := range 24 {
		for _, lhsFlags := range []int{0, 1, 32, 256, 65535} {
			for _, rhsFlags := range []int{0, 1, 32, 256, 65535} {
				for mode := range 7 {
					a := node{Op: op, Flags: lhsFlags, Min: 1, Max: 7, Cap: 2, Children: []int{2, 3}, Runes: []rune{'a', 'b'}, Name: "a"}
					b := a
					b.Flags = rhsFlags
					switch mode {
					case 1:
						b.Runes = []rune{'a', 'c'}
					case 2:
						b.Children = []int{3, 2}
					case 3:
						b.Children = nil
					case 4:
						b.Min = 0
					case 5:
						b.Cap = 1
					case 6:
						b.Name = "\xff"
					}
					nodes := []node{a, b, {Op: int(syntax.OpCapture), Cap: 1, Children: []int{3}, Name: "inner"}, {Op: int(syntax.OpLiteral), Runes: []rune{'z'}}}
					fixed = append(fixed, fixture{X: 0, Y: 1, Nodes: nodes, Initial: []string{"untouched", "old", "old", "tail"}})
				}
			}
		}
	}
	for _, v := range []int{-3, -2, -1, 0, 1, 3, 7} {
		nodes := []node{{Op: int(syntax.OpCapture), Cap: v, Name: "negative"}}
		fixed = append(fixed, fixture{X: 0, Y: 0, Nodes: nodes}, fixture{X: -1, Y: 0, Nodes: nodes})
	}
	compare("boundaries", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		raw := func() string {
			bytes := make([]byte, rng.Intn(8))
			_, err := rng.Read(bytes)
			must(err)
			return string(bytes)
		}
		for block := range 4 {
			rows := make([]fixture, 5000)
			for i := range rows {
				n := 2 + rng.Intn(10)
				nodes := make([]node, n)
				for j := range nodes {
					runes := make([]rune, rng.Intn(5))
					for k := range runes {
						runes[k] = rune(rng.Int31())
					}
					var children []int
					for k := 0; k < rng.Intn(4); k++ {
						child := j + 1 + rng.Intn(n-j)
						if child == n {
							child = -1
						}
						children = append(children, child)
					}
					nodes[j] = node{Op: rng.Intn(23), Flags: rng.Intn(65536), Min: rng.Intn(6) - 2, Max: rng.Intn(10) - 1,
						Cap: rng.Intn(11) - 2, Runes: runes, Children: children, Name: raw()}
				}
				x, y := rng.Intn(n+1)-1, rng.Intn(n+1)-1
				if i%5 == 0 {
					y = x
				}
				if i%7 == 0 {
					nodes[0] = nodes[1]
					x, y = 0, 1
				}
				initial := make([]string, rng.Intn(9))
				for j := range initial {
					initial[j] = raw()
				}
				rows[i] = fixture{X: x, Y: y, Nodes: nodes, Initial: initial}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(writer.Flush())
	must(file.Close())
	must(os.Setenv("GOLEAN_REGEXP_TREE_METADATA", file.Name()))
	must(check.TestInPackage("regexp/syntax", "TestGoLeanTreeMetadata", "difftest/regexp/syntax/tree-metadata/testdata/tree_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
