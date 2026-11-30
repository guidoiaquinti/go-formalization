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

type fixture struct {
	Tag, Start   int
	Query        rune
	Instructions []syntax.Inst
	Want         string
}

func main() {
	file, err := os.CreateTemp("", "golean-program-walk-*")
	must(err)
	defer os.Remove(file.Name())
	writer := bufio.NewWriter(file)
	encoder := gob.NewEncoder(writer)
	compare := func(label string, rows []fixture) {
		var input strings.Builder
		for _, row := range rows {
			fmt.Fprint(&input, row.Tag, " ", row.Start, " ", row.Query, " ", len(row.Instructions))
			for _, inst := range row.Instructions {
				fmt.Fprint(&input, " ", int(inst.Op), " ", inst.Out, " ", inst.Arg, " ", len(inst.Rune))
				for _, r := range inst.Rune {
					fmt.Fprint(&input, " ", r)
				}
			}
			input.WriteByte('\n')
		}
		for i, got := range check.LeanRows("godiff-regexp-syntax-program-walk", len(rows), strings.NewReader(input.String())) {
			rows[i].Want = got
			must(encoder.Encode(rows[i]))
		}
		fmt.Printf("%s: %d regexp program rows\n", label, len(rows))
	}
	values := [][]rune{nil, {'A'}, {'K'}, {'\u212a'}, {'\u03a3'}, {'\u03c2'}, {-1}, {0xd800}, {0x110000},
		{'A', 'Z'}, {'A', 'F', 'K', 'M'}, {1, 3, 7, 10, 90, 100}, {0, 1, 4, 7, 9, 20, 40, 60},
		{1, 2, 4, 8, 9, 20, 30, 40, 50, 60, 70, 80}, {1, 2, 4, 8, 9, 20, 30, 40, 50, 60, 70},
		{10, 20, 8, 13}, {10, 20, 8, 13, 2, 4, 7, 8, 14, 15}}
	var fixed []fixture
	for _, runes := range values {
		for _, arg := range []uint32{0, 1, 2, 3, 0xffff_ffff} {
			for _, query := range []rune{-2, -1, 0, 1, 2, 3, 4, 7, 8, 9, 10, 13, 14, 15, 16, 19, 20, 21, 30, 40, 50, 60, 70, 80, 90, 100, 101, 'A', 'a', 'K', 'k', '\u212a', '\u03a3', '\u03c2', '\u03c3', 0xd800, 0xfffd, 0x110000} {
				fixed = append(fixed, fixture{Query: query, Instructions: []syntax.Inst{{Op: syntax.InstRune, Arg: arg, Rune: runes}}})
			}
		}
	}
	for opcode := range 13 {
		for _, arg := range []uint32{0, 1, 2, 32, 64, 255, 256, 257, 0xffff_ffff} {
			for _, runeValue := range []rune{'a', '\u212a', 0xfffd, 0xd800, -1, 0x110000} {
				p := []syntax.Inst{{Op: syntax.InstCapture, Out: 1}, {Op: syntax.InstNop, Out: 2}, {Op: syntax.InstOp(opcode), Out: 3, Arg: arg, Rune: []rune{runeValue}}, {Op: syntax.InstMatch}}
				fixed = append(fixed, fixture{Tag: 1, Instructions: p}, fixture{Tag: 1, Start: 2, Instructions: p}, fixture{Tag: 1, Start: 9, Instructions: p})
			}
		}
	}
	compare("boundaries", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for block := range 4 {
			rows := make([]fixture, 5000)
			for i := range rows {
				if i%2 == 0 {
					query := rune(rng.Intn(128) - 4)
					runes := make([]rune, rng.Intn(22))
					for j := range runes {
						runes[j] = rune(rng.Intn(128) - 4)
					}
					if i%6 == 0 {
						runes = values[rng.Intn(len(values))]
					}
					rows[i] = fixture{Query: query, Instructions: []syntax.Inst{{Op: syntax.InstRune, Arg: rng.Uint32(), Rune: runes}}}
				} else {
					n := 2 + rng.Intn(14)
					p := make([]syntax.Inst, n)
					for j := range p {
						p[j] = syntax.Inst{Op: syntax.InstOp(rng.Intn(11)), Out: uint32(j + 1 + rng.Intn(n-j)), Arg: rng.Uint32()}
						if rng.Intn(2) == 0 {
							p[j].Rune = []rune{rune(rng.Intn(0x110008) - 4)}
						}
					}
					rows[i] = fixture{Tag: 1, Start: rng.Intn(n), Instructions: p}
				}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(writer.Flush())
	must(file.Close())
	must(os.Setenv("GOLEAN_REGEXP_PROGRAM_WALK", file.Name()))
	must(check.TestInPackage("regexp/syntax", "TestGoLeanProgramWalk", "difftest/regexp/syntax/program-walk/testdata/program_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
