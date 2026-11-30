package main

import (
	"encoding/gob"
	"fmt"
	"log"
	"math"
	"math/big"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Form, Negative, Precision, Mode, Accuracy, Words, Sticky int
	Exponent, NewExponent                                    int64
	Mantissa, Want                                           string
}

func main() {
	const width = strconv.IntSize
	word := func(eighths int64) string {
		return new(big.Int).Lsh(big.NewInt(eighths), width-3).String()
	}
	twoWords := new(big.Int).Add(new(big.Int).Lsh(big.NewInt(1), 2*width-1),
		new(big.Int).Lsh(big.NewInt(1), width-1)).String()
	form := func(kind int, exp int64, acc, words int, mant string) string {
		return fmt.Sprintf("%d:%d:%d:%d:%s", kind, exp, acc, words, mant)
	}
	cases := []fixture{
		{1, 0, 2, 0, 1, 1, 0, 7, 10, word(5), form(1, 7, -1, 1, word(4)) + "|" + form(1, 10, -1, 1, word(4))},
		{1, 0, 2, 0, 0, 1, 1, 7, 10, word(5), form(1, 7, 1, 1, word(6)) + "|" + form(1, 10, 1, 1, word(6))},
		{1, 1, 2, 0, -1, 1, 0, 7, 10, word(5), form(1, 7, 1, 1, word(4)) + "|" + form(1, 10, 1, 1, word(4))},
		{1, 1, 2, 1, 1, 1, 0, 7, 10, word(5), form(1, 7, -1, 1, word(6)) + "|" + form(1, 10, -1, 1, word(6))},
		{1, 0, 2, 0, 0, 1, 0, 13, math.MaxInt32, word(7), form(1, 14, 1, 1, word(4)) + "|" + form(2, math.MaxInt32, 1, 1, word(1))},
		{1, 1, 2, 0, 0, 1, 0, math.MaxInt32, math.MinInt32 - 1, word(7), form(2, math.MaxInt32, -1, 1, word(1)) + "|" + form(0, math.MaxInt32, 1, 1, word(7))},
		{1, 0, width, 0, 1, 2, 0, 11, math.MinInt32, twoWords, form(1, 11, -1, 1, word(4)) + "|" + form(1, math.MinInt32, -1, 1, word(4))},
		{1, 0, width + 1, 0, -1, 2, 0, 11, math.MaxInt32 + 1, twoWords, form(1, 11, 0, 2, twoWords) + "|" + form(2, 11, 1, 2, twoWords)},
		{2, 1, 2, 4, -1, 1, 1, 23, 24, word(5), form(2, 23, 0, 1, word(5)) + "|" + form(1, 24, -1, 1, word(6))},
		{1, 0, width, 3, -1, 1, 1, -9, -8, word(4), form(1, -9, 0, 1, word(4)) + "|" + form(1, -8, 0, 1, word(4))},
	}
	f, err := os.CreateTemp("", "float-round-review-*")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input strings.Builder
	for _, c := range cases {
		must(enc.Encode(c))
		fmt.Fprintln(&input, width, c.Form, c.Negative, c.Precision, c.Mode, c.Exponent, c.Accuracy, c.Mantissa, c.Words, c.Sticky, c.NewExponent)
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_FLOAT_ROUND", f.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanFloatRound", "difftest/math/big/float-round/testdata/round_test.go"))
	rows := check.LeanRows("godiff-math-big-float-round", len(cases), strings.NewReader(input.String()))
	for i, got := range rows {
		if got != cases[i].Want {
			log.Fatalf("row %d: got %q want %q", i, got, cases[i].Want)
		}
	}
	for _, m := range []struct {
		row, col int
		wrong    string
	}{
		{0, 0, form(1, 7, 1, 1, word(6))},
		{1, 0, form(1, 7, -1, 1, word(4))},
		{2, 0, form(1, 7, -1, 1, word(4))},
		{3, 0, form(1, 7, 1, 1, word(4))},
		{4, 0, form(1, 13, 1, 1, word(4))},
		{4, 1, form(2, math.MaxInt32, 1, 1, "0")},
		{5, 1, form(0, math.MinInt32, -1, 1, word(7))},
		{6, 0, form(1, 11, -1, 2, twoWords)},
		{7, 1, form(2, math.MaxInt32, 1, 2, twoWords)},
		{8, 0, form(2, 23, -1, 1, word(5))},
		{9, 0, form(1, -9, 1, 1, word(4))},
	} {
		if strings.SplitN(rows[m.row], "|", 2)[m.col] == m.wrong {
			log.Fatalf("row %d column %d accepted mutant", m.row, m.col)
		}
	}
	fmt.Println("Ten pinned Go and Lean rounding fixtures reject eleven incorrect state observations")
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
