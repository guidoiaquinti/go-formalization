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
	Prefix, Code, Expression, Want string
	Args                           []string
	Start                          int
	Value                          uint32
	Instructions                   []syntax.Inst
	NilRunes                       []bool
}

func main() {
	file, err := os.CreateTemp("", "golean-program-text-*")
	must(err)
	defer os.Remove(file.Name())
	writer := bufio.NewWriter(file)
	encoder := gob.NewEncoder(writer)
	compare := func(label string, rows []fixture) {
		var input strings.Builder
		word := func(s string) {
			fmt.Fprint(&input, " ", len(s))
			for i := 0; i < len(s); i++ {
				fmt.Fprint(&input, " ", s[i])
			}
		}
		for _, row := range rows {
			fmt.Fprint(&input, row.Start, " ", row.Value, " ", len(row.Args), " ", len(row.Instructions))
			word(row.Prefix)
			word(row.Code)
			word(row.Expression)
			for _, arg := range row.Args {
				word(arg)
			}
			for j, i := range row.Instructions {
				nilRunes := 0
				if row.NilRunes[j] {
					nilRunes = 1
				}
				fmt.Fprint(&input, " ", int(i.Op), " ", i.Out, " ", i.Arg, " ", nilRunes, " ", len(i.Rune))
				for _, r := range i.Rune {
					fmt.Fprint(&input, " ", r)
				}
			}
			input.WriteByte('\n')
		}
		for i, got := range check.LeanRows("godiff-regexp-syntax-program-text", len(rows), strings.NewReader(input.String())) {
			rows[i].Want = got
			must(encoder.Encode(rows[i]))
		}
		fmt.Printf("%s: %d regexp program text rows\n", label, len(rows))
	}
	var fixed []fixture
	text := []string{"", "abc", "\xff\x00", "界🙂", "`\r\n", "\x1b\x7f"}
	runes := [][]rune{nil, {}, {'a', '"', '\\', 0, 7, 8, 9, 10, 11, 12, 13, 31, 127}, {0x80, 0x99, 0x7ff, 0xd800, 0xfffd, 0xffff, 0x10000, 0x10ffff, 0x110000, -1}}
	for op := range 16 {
		for _, args := range [][]string{nil, {""}, {"x", "", "\x00\xff"}} {
			for r, characters := range runes {
				for _, flag := range []uint32{0, 1, 2, 0xffff_ffff} {
					i := syntax.Inst{Op: syntax.InstOp(op), Arg: flag, Out: flag, Rune: characters}
					j := len(fixed)
					fixed = append(fixed, fixture{Prefix: text[j%6], Code: text[(j/6)%6], Expression: text[(j/36)%6], Args: args,
						Start: j%4 - 1, Value: flag, Instructions: []syntax.Inst{i, {Op: syntax.InstMatch}}, NilRunes: []bool{r == 0, true}})
				}
			}
		}
	}
	for _, n := range []int{0, 9, 10, 99, 100, 999, 1000, 1001} {
		program := make([]syntax.Inst, n)
		for i := range program {
			program[i] = syntax.Inst{Op: syntax.InstFail}
		}
		for _, start := range []int{-1, 0, n - 1, n} {
			fixed = append(fixed, fixture{Start: start, Instructions: program, NilRunes: make([]bool, n)})
		}
	}
	compare("boundaries", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		raw := func() string {
			bytes := make([]byte, rng.Intn(12))
			_, err := rng.Read(bytes)
			must(err)
			return string(bytes)
		}
		for block := range 4 {
			rows := make([]fixture, 5000)
			for i := range rows {
				n := rng.Intn(5)
				program := make([]syntax.Inst, n)
				nilRunes := make([]bool, n)
				for j := range program {
					r := make([]rune, rng.Intn(7))
					for k := range r {
						if k%2 == 0 {
							r[k] = rune(rng.Intn(128))
						} else {
							r[k] = rune(rng.Intn(0x120000) - 80)
						}
					}
					nilRunes[j] = len(r) == 0 && rng.Intn(2) == 0
					program[j] = syntax.Inst{Op: syntax.InstOp(rng.Intn(15)), Out: rng.Uint32(), Arg: rng.Uint32(), Rune: r}
				}
				args := make([]string, rng.Intn(5))
				for j := range args {
					args[j] = raw()
				}
				rows[i] = fixture{Prefix: raw(), Code: raw(), Expression: raw(), Args: args, Start: rng.Intn(n+2) - 1, Value: rng.Uint32(), Instructions: program, NilRunes: nilRunes}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(writer.Flush())
	must(file.Close())
	must(os.Setenv("GOLEAN_REGEXP_PROGRAM_TEXT", file.Name()))
	must(check.TestInPackage("regexp/syntax", "TestGoLeanProgramText", "difftest/regexp/syntax/program-text/testdata/program_text_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
