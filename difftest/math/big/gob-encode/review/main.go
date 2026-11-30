package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math/bits"
	"os"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Flags, Form, Mode, Accuracy, Precision         int
	Negative                                       bool
	Exponent                                       int32
	Int, Numerator, Denominator, Significand, Want string
}

func main() {
	single, wide := "c000000000000000", "80000000000000008000000000000000"
	if bits.UintSize == 32 {
		single, wide = "c0000000", "800000000000000080000000"
	}
	cases := []fixture{
		{7, 0, 0, 0, 0, false, 0, "0", "0", "1", "0", "nil|nil|nil"},
		{8, 0, 0, 0, 0, false, 0, "0", "0", "1", "0", "02|0200000000|010800000000"},
		{0, 0, 1, 1, 5, true, 0, "-256", "0", "1", "0", "030100|020000000001|013100000005"},
		{0, 2, 5, -1, 53, true, 0, "256", "-65536", "257", "0", "020100|03000000030100000101|01a500000035"},
		{0, 1, 4, 1, 80, true, -2, "255", "6", "8", "3", "02ff|02000000010304|019300000050fffffffe" + single},
		{0, 1, 3, 0, 65, false, 3, "18446744073709551616", "7", "128", "18446744073709551617",
			"02010000000000000000|02000000010780|016a0000004100000003" + wide},
	}
	file, err := os.CreateTemp("", "numeric-gob-encoding-review-*")
	must(err)
	defer os.Remove(file.Name())
	enc := gob.NewEncoder(file)
	var input, alternate bytes.Buffer
	for _, c := range cases {
		negative := 0
		if c.Negative {
			negative = 1
		}
		fmt.Fprintln(&input, bits.UintSize/8, c.Flags, c.Int, c.Numerator, c.Denominator, c.Form,
			negative, c.Mode, c.Accuracy, c.Precision, c.Exponent, c.Significand)
		fmt.Fprintln(&alternate, 12-bits.UintSize/8, c.Flags, c.Int, c.Numerator, c.Denominator, c.Form,
			negative, c.Mode, c.Accuracy, c.Precision, c.Exponent, c.Significand)
		must(enc.Encode(c))
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_BIG_GOB", file.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanGobEncode", "difftest/math/big/gob-encode/testdata/gob_test.go"))
	rows := check.LeanRows("godiff-math-big-gob-encode", len(cases), &input)
	for i, got := range rows {
		if got != cases[i].Want {
			log.Fatalf("row %d: got %q want %q", i, got, cases[i].Want)
		}
	}
	otherSingle, otherWide := "c0000000", "800000000000000080000000"
	if bits.UintSize == 32 {
		otherSingle, otherWide = "c000000000000000", "80000000000000008000000000000000"
	}
	otherWants := []string{cases[0].Want, cases[1].Want, cases[2].Want, cases[3].Want,
		"02ff|02000000010304|019300000050fffffffe" + otherSingle,
		"02010000000000000000|02000000010780|016a0000004100000003" + otherWide,
	}
	for i, got := range check.LeanRows("godiff-math-big-gob-encode", len(cases), &alternate) {
		if got != otherWants[i] {
			log.Fatalf("alternate word width row %d: got %q want %q", i, got, otherWants[i])
		}
	}
	for _, m := range []struct {
		row, col int
		wrong    string
	}{
		{0, 0, "02"}, {0, 1, "0200000000"}, {0, 2, "010800000000"}, {2, 0, "020100"}, {1, 1, "020000000001"},
		{2, 1, "0200000000"}, {3, 1, "0300000002030100000101"}, {3, 2, "01a400000035"},
		{4, 2, "01930000005000000002" + single}, {5, 2, "016a0000004100000003" + single},
	} {
		if strings.Split(rows[m.row], "|")[m.col] == m.wrong {
			log.Fatalf("row %d column %d accepted mutant", m.row, m.col)
		}
	}
	fmt.Println("Six pinned Go and Lean fixtures reject ten incorrect Gob encoder observations. The alternate Lean word width matches its literals.")
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
