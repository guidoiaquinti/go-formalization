package main

import (
	"bufio"
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math/rand"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

const target = "godiff-go-constant-float-literal"

type row struct {
	Tag, Zero     int
	Literal, Want string
}

func boundaries() []string {
	rows := []string{"", "+", "-", ".", "0", "-0", "0e-10000", "0p10240", "Inf", "inf", "INF", "-Inf", "+Inf", "NaN", " 1", "1 ", "0x", "0x.", "0b2", "0o8", "0x_.f", "0b1..01", "._5", "5_.0", "01", "008", "1p", "1e-", "1/2", "1\x00", "1\xff"}
	for _, prefix := range []string{"", "0b", "0o", "0x"} {
		for _, mantissa := range []string{"1", "1.0", ".01", "1.", "1_0", "1__0"} {
			for _, suffix := range []string{"", "p-4097", "p-4096", "p-4095", "p4094", "p4095", "p4096", "p4_096", "p_0"} {
				rows = append(rows, prefix+mantissa+suffix, "-"+prefix+mantissa+suffix)
			}
		}
	}
	for _, suffix := range []string{"e-1234", "e-1233", "e1232", "e1233", "e1234"} {
		rows = append(rows, "1.25"+suffix, "-1.25"+suffix)
	}
	return rows
}

func main() {
	file, err := os.CreateTemp("", "golean-constant-float-literal-*.gob")
	must(err)
	defer os.Remove(file.Name())
	buffer := bufio.NewWriter(file)
	encoder := gob.NewEncoder(buffer)
	compare := func(label string, rows []row) {
		var input bytes.Buffer
		for _, c := range rows {
			fmt.Fprint(&input, c.Tag, " ", c.Zero, " ", len(c.Literal))
			for _, b := range []byte(c.Literal) {
				fmt.Fprint(&input, " ", b)
			}
			switch c.Tag {
			case 4:
				if len(c.Literal) >= 2 {
					ch, _, _, err := strconv.UnquoteChar(c.Literal[1:len(c.Literal)-1], '\'')
					if err == nil {
						fmt.Fprint(&input, " ", ch)
					}
				}
			case 5:
				if unquoted, err := strconv.Unquote(c.Literal); err == nil {
					fmt.Fprint(&input, " ", 1)
					for _, b := range []byte(unquoted) {
						fmt.Fprint(&input, " ", b)
					}
				}
			}
			fmt.Fprintln(&input)
		}
		for i, result := range check.LeanRows(target, len(rows), &input) {
			rows[i].Want = result
			must(encoder.Encode(rows[i]))
		}
		fmt.Printf("%s: %d Lean rows\n", label, len(rows))
	}
	var fixed []row
	for _, literal := range boundaries() {
		fixed = append(fixed, row{Literal: literal}, row{Tag: 2, Literal: literal},
			row{Tag: 3, Literal: literal + "i"})
	}
	other := []string{"", "+", "-0", "08", "0x_1", "0b11", "1_2", "-9223372036854775808", "9223372036854775808", "-9223372036854775809", "'x'", "'ab'", "axa", "'é'", strconv.Quote("é"), "'\\U0010ffff'", strconv.Quote("\xff"), "``", "`a\r\nb`", string(byte(34))}
	for _, literal := range other {
		for _, tag := range []int{1, 3, 4, 5, 6} {
			fixed = append(fixed, row{Tag: tag, Literal: literal}, row{Tag: tag, Zero: 1, Literal: literal})
		}
	}
	compare("boundaries", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for block := range 4 {
			rows := make([]row, 0, 15000)
			count := 5000
			for i := range count {
				baseIndex := rng.Intn(4)
				base := []int{2, 8, 10, 16}[baseIndex]
				prefix := []string{"0b", "0o", "", "0x"}[baseIndex]
				mantissa := strconv.FormatUint(rng.Uint64(), base)
				if i%5 == 0 {
					mantissa += strings.Repeat("0", rng.Intn(550)) + "1"
				}
				dot := rng.Intn(len(mantissa) + 1)
				mantissa = mantissa[:dot] + "." + mantissa[dot:]
				marker := "p"
				exp := rng.Intn(8500) - 4250
				if base == 10 && i%2 == 0 {
					marker = "e"
					exp = rng.Intn(2400) - 1200
				}
				sign := []string{"", "+", "-"}[rng.Intn(3)]
				literal := sign + prefix + mantissa + marker + strconv.Itoa(exp)
				if i%7 == 0 {
					literal += "_"
				}
				rows = append(rows, row{Literal: literal})
				imaginary := literal + "i"
				if i%8 == 0 {
					imaginary = literal + "j"
				}
				tagged := []row{
					{Tag: 1, Literal: sign + prefix + strconv.FormatUint(rng.Uint64(), base)},
					{Tag: 2, Literal: literal},
					{Tag: 3, Literal: imaginary},
					{Tag: 4, Literal: strconv.QuoteRune(rune(rng.Intn(0x110000)))},
					{Tag: 5, Literal: strconv.QuoteToASCII(literal[:min(len(literal), 40)])},
					{Tag: 6, Zero: i % 2, Literal: literal},
				}
				candidate := tagged[i%len(tagged)]
				if i%13 == 0 {
					candidate.Literal += "!"
				}
				rows = append(rows, candidate)
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(buffer.Flush())
	must(file.Close())
	must(os.Setenv("GOLEAN_CONSTANT_FLOAT_LITERAL", file.Name()))
	must(check.TestInPackage("go/constant", "TestGoLeanFloatLiteral", "difftest/go/constant/float-literal/testdata/literal_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
