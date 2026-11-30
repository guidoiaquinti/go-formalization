package main

import (
	"bufio"
	"encoding/gob"
	"fmt"
	"log"
	"math/rand"
	"os"
	"regexp/syntax"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Start, NumCap                                         int
	Opcode                                                uint8
	Arg, LeftHead, LeftTail, RightHead, RightTail, Target uint32
	Body                                                  []syntax.Inst
	Want                                                  string
}

func main() {
	file, err := os.CreateTemp("", "golean-compiler-primitives-*")
	must(err)
	defer os.Remove(file.Name())
	writer := bufio.NewWriter(file)
	encoder := gob.NewEncoder(writer)
	compare := func(label string, rows []fixture) {
		var input strings.Builder
		for _, row := range rows {
			fmt.Fprint(&input, strconv.IntSize, " ", row.Opcode, " ", row.Arg, " ", row.Start, " ", row.NumCap, " ",
				row.LeftHead, " ", row.LeftTail, " ", row.RightHead, " ", row.RightTail, " ", row.Target)
			for _, i := range row.Body {
				fmt.Fprint(&input, " ", int(i.Op), " ", i.Out, " ", i.Arg)
			}
			input.WriteByte('\n')
		}
		for j, got := range check.LeanRows("godiff-regexp-syntax-compiler-primitives", len(rows), strings.NewReader(input.String())) {
			rows[j].Want = got
			must(encoder.Encode(rows[j]))
		}
		fmt.Printf("%s: %d compiler primitive rows\n", label, len(rows))
	}
	programs := [][]syntax.Inst{nil,
		{{Op: syntax.InstFail}},
		{{Op: syntax.InstFail, Arg: 2}, {Op: syntax.InstAlt, Out: 3, Arg: 4}, {Op: syntax.InstCapture, Out: 5, Arg: 0}},
		{{Op: syntax.InstFail, Arg: 2}, {Op: syntax.InstAlt, Out: 10, Arg: 0}},
	}
	var fixed []fixture
	for _, body := range programs {
		for _, head := range []uint32{0, 1, 2, 3, 4, 5, 6, 0xffff_ffff} {
			for _, arg := range []uint32{0, 1, 2, 0x7fff_fffe, 0x7fff_ffff, 0x8000_0000, 0xffff_fffe, 0xffff_ffff} {
				for op := range 16 {
					for _, numCap := range []int{-1, 0, 2, 17} {
						fixed = append(fixed, fixture{Start: op - 4, NumCap: numCap, Opcode: uint8(op), Arg: arg, Target: arg,
							LeftHead: head, LeftTail: uint32(op % 6), RightHead: uint32(op % 4), RightTail: arg, Body: body})
					}
				}
			}
		}
	}
	compare("boundaries", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for block := range 4 {
			rows := make([]fixture, 5000)
			for i := range rows {
				n := rng.Intn(10)
				body := make([]syntax.Inst, n)
				field := func(index int) uint32 {
					switch rng.Intn(3) {
					case 0:
						return 0
					case 1:
						return uint32(index + 1 + rng.Intn(n*2-index))
					default:
						return rng.Uint32() | 0x10000
					}
				}
				for j := range body {
					body[j] = syntax.Inst{Op: syntax.InstOp(rng.Intn(16)), Out: field(2 * j), Arg: field(2*j + 1)}
				}
				rows[i] = fixture{Start: rng.Intn(n+3) - 2, NumCap: rng.Intn(500) - 10, Opcode: uint8(rng.Uint32()), Arg: rng.Uint32(),
					LeftHead: uint32(rng.Intn(n*2 + 3)), LeftTail: uint32(rng.Intn(n*2 + 3)), RightHead: uint32(rng.Intn(n*2 + 3)), RightTail: rng.Uint32(),
					Target: rng.Uint32(), Body: body}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(writer.Flush())
	must(file.Close())
	must(os.Setenv("GOLEAN_REGEXP_COMPILER_PRIMITIVES", file.Name()))
	must(check.TestInPackage("regexp/syntax", "TestGoLeanCompilerPrimitives", "difftest/regexp/syntax/compiler-primitives/testdata/compiler_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
