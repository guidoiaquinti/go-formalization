package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math/big"
	"os"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Kind, Offset      int
	Negative          bool
	Significand, Want string
}

func main() {
	if value, accuracy := big.NewFloat(1.5).Uint64(); value != 1 || accuracy != big.Exact {
		log.Fatalf("pinned public Uint64(1.5) got %d with accuracy %v", value, accuracy)
	}
	cases := []fixture{
		{1, -1, false, "3", "1:0|1:-1|1:-1|3/2:0"},
		{1, -1, true, "3", "0:1|-1:1|-1:1|-3/2:0"},
		{1, -1, false, "1", "0:-1|0:-1|0:-1|1/2:0"},
		{0, 0, true, "0", "0:0|0:0|0:0|0/1:0"},
		{1, 63, true, "1", "0:1|-9223372036854775808:0|-9223372036854775808:0|-9223372036854775808/1:0"},
		{1, -1, true, "18446744073709551617", "0:1|-9223372036854775808:1|-9223372036854775808:1|-18446744073709551617/2:0"},
		{1, -1, false, "36893488147419103231", "18446744073709551615:-1|9223372036854775807:-1|18446744073709551615:-1|36893488147419103231/2:0"},
		{1, 64, false, "1", "18446744073709551615:-1|9223372036854775807:-1|18446744073709551616:0|18446744073709551616/1:0"},
		{2, 0, true, "0", "0:1|-9223372036854775808:1|nil:1|nil:1"},
		{2, 0, false, "0", "18446744073709551615:-1|9223372036854775807:-1|nil:-1|nil:-1"},
	}
	file, err := os.CreateTemp("", "float-conversion-review-*")
	must(err)
	defer os.Remove(file.Name())
	enc := gob.NewEncoder(file)
	var input bytes.Buffer
	for _, c := range cases {
		sign := 0
		if c.Negative {
			sign = 1
		}
		fmt.Fprintln(&input, c.Kind, sign, c.Significand, c.Offset)
		must(enc.Encode(c))
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_BIG_FLOAT_CONVERSIONS", file.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanFloatConversions", "difftest/math/big/float-conversions/testdata/conversions_test.go"))
	rows := check.LeanRows("godiff-math-big-float-conversions", len(cases), &input)
	for i, got := range rows {
		if got != cases[i].Want {
			log.Fatalf("row %d: got %q want %q", i, got, cases[i].Want)
		}
	}
	for _, m := range []struct {
		row, col int
		wrong    string
	}{
		{0, 0, "1:-1"}, {0, 1, "1:0"}, {1, 2, "-2:-1"}, {2, 0, "0:0"}, {4, 1, "-9223372036854775808:1"},
		{5, 1, "-9223372036854775808:0"}, {6, 0, "18446744073709551615:0"}, {7, 2, "18446744073709551615:-1"},
		{8, 2, "71:1"}, {9, 3, "71/4:-1"}, {1, 3, "-1/1:1"},
	} {
		if strings.Split(rows[m.row], "|")[m.col] == m.wrong {
			log.Fatalf("row %d column %d accepted mutant", m.row, m.col)
		}
	}
	fmt.Println("Ten pinned Go and Lean fixtures reject eleven incorrect observations. Direct Uint64(1.5) returns (1, Exact).")
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
