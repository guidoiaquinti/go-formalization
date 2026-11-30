package main

import (
	"encoding/gob"
	"fmt"
	"log"
	"math/big"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Form, Precision, Words, Negative int
	Exponent                         int32
	Mantissa, Want                   string
}

func main() {
	const width = strconv.IntSize
	const panicText = "validate called but debugFloat is not set"
	const empty = "nonzero finite number with empty mantissa"
	const zeroPrecision = "zero precision finite number"
	msb := new(big.Int).Lsh(big.NewInt(1), width-1).String()
	low := new(big.Int).Lsh(big.NewInt(1), width)
	low.Add(low, big.NewInt(0xa0))
	const negative = "msb not set in last word 0x18 of -0x.18p-1"
	multi := "msb not set in last word 0x1 of 0x.1" + strings.Repeat("0", width/4-2) + "ap+0"
	cases := []fixture{
		{1, 0, 0, 0, 0, "0", empty},
		{1, 0, 1, 1, -1, "24", negative},
		{1, 0, 1, 0, 0, msb, zeroPrecision},
		{1, 1, 1, 1, 0, msb, ""},
		{2, 0, 0, 1, -1, "0", ""},
		{1, 1, 2, 0, 0, low.String(), multi},
	}
	f, err := os.CreateTemp("", "review-float-validation-")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input strings.Builder
	for i := range cases {
		c := &cases[i]
		c.Want += "|" + panicText
		must(enc.Encode(*c))
		fmt.Fprintln(&input, width, c.Form, c.Precision, c.Words, c.Mantissa, c.Negative, c.Exponent)
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_FLOAT_VALIDATE", f.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanFloatValidate", "difftest/math/big/float-validate/testdata/validate_test.go"))
	rows := check.LeanRows("godiff-math-big-float-validate", len(cases), strings.NewReader(input.String()))
	for i, row := range rows {
		if row != cases[i].Want {
			log.Fatalf("row %d gave %q, want %q", i, row, cases[i].Want)
		}
	}
	for _, m := range []struct {
		row   int
		wrong string
	}{
		{0, zeroPrecision + "|" + panicText},
		{1, zeroPrecision + "|" + panicText},
		{2, "|" + panicText},
		{3, "|"},
		{4, empty + "|" + panicText},
		{5, strings.Replace(multi, "ap+0", "a0p+0", 1) + "|" + panicText},
	} {
		if rows[m.row] == m.wrong {
			log.Fatalf("row %d accepted mutant %q", m.row, m.wrong)
		}
	}
	log.Print("six pinned Float validation fixtures passed with Go and Lean, rejecting six wrong expectations")
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
