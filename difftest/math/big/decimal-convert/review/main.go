package main

import (
	"encoding/gob"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Mantissa, Digits, Want        string
	Shift, Exponent, Right, Spare int
}

func main() {
	cases := []fixture{
		{"0", "", "0:|11:", -60, 11, 1, 3},
		{"48", "1", "0:75|0:125", -6, 1, 3, 0},
		{"1250", "1024", "5:1|1:1", 3, 4, 10, 400},
		{"1", "999", "-18:4336808689942017736029811203479766845703125|3:4995", -61, 3, 1, 3},
		{"10", "7", "2:1|-4:7", 0, -4, 0, 0},
	}
	f, err := os.CreateTemp("", "review-decimal-convert-")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input strings.Builder
	for _, c := range cases {
		must(enc.Encode(c))
		fmt.Fprint(&input, strconv.IntSize, " ", c.Mantissa, " ", c.Shift, " ", c.Exponent, " ", c.Right)
		for i := range len(c.Digits) {
			fmt.Fprint(&input, " ", c.Digits[i]-'0')
		}
		fmt.Fprintln(&input)
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_DECIMAL_CONVERT", f.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanDecimalConvert", "difftest/math/big/decimal-convert/testdata/convert_test.go"))
	rows := check.LeanRows("godiff-math-big-decimal-convert", len(cases), strings.NewReader(input.String()))
	for i, row := range rows {
		if row != cases[i].Want {
			log.Fatalf("row %d gave %q, want %q", i, row, cases[i].Want)
		}
	}
	for _, m := range []struct {
		row, field int
		wrong      string
	}{
		{0, 0, "11:"}, {0, 1, "0:"}, {1, 0, "0:7"}, {1, 1, "1:125"},
		{2, 0, "1:1"}, {2, 1, "1:1000"}, {3, 0, "-18:867361737988403547205962240695953369140625"}, {4, 1, "0:7"},
	} {
		if strings.Split(rows[m.row], "|")[m.field] == m.wrong {
			log.Fatalf("row %d field %d accepted mutant %q", m.row, m.field, m.wrong)
		}
	}
	log.Print("five pinned decimal conversion fixtures passed with Go and Lean, rejecting eight wrong expectations")
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
