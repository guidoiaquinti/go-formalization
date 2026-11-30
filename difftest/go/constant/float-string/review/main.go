package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math/big"
	"os"
	"strconv"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type row struct {
	Tag, Exp, Precision int
	N, D, Want          string
}

func main() {
	den := new(big.Int).Lsh(big.NewInt(1), 600)
	num := new(big.Int).Add(den, new(big.Int).Lsh(big.NewInt(1), 547))
	num.Add(num, big.NewInt(1))
	rational := new(big.Rat).SetFrac(num, den)
	direct, _ := rational.Float64()
	cases := []row{
		{0, 0, 512, num.String(), den.String(), "1"},
		{0, 0, 512, "1", "3", "0.333333"},
		{0, 0, 512, "-7", "8", "-0.875"},
		{1, -25, 26, "33554433", "1", "1.0000000298023224"},
		{1, 0, 27, "123456789", "1", "1.23457e+08"},
		{1, 2000, 1, "1", "1", "1.14813e+602"},
		{1, -2000, 1, "-1", "1", "-0.870981e-602"},
		{2, 0, 8, "-1", "1", "-0"},
		{3, 0, 8, "-1", "1", "-Inf"},
	}
	mutants := []string{
		strconv.FormatFloat(direct, 'g', -1, 64),
		new(big.Rat).SetFrac64(1, 3).RatString(),
		"0", // integer division before formatting
		strconv.FormatFloat(1+0x1p-25, 'g', 6, 64),
		strconv.FormatFloat(123456789, 'g', -1, 64),
		"+Inf", // render the overflowing binary64 conversion
		"-0",   // render the underflowing binary64 conversion
		"0",    // drop the stored zero sign
		"+Inf", // drop the infinity sign
	}
	if mutants[0] != "1.0000000000000002" {
		log.Fatalf("direct rational rounding witness changed: %s", mutants[0])
	}
	for _, profile := range []int{0, 1, 2} {
		var input bytes.Buffer
		for _, c := range cases {
			fmt.Fprintln(&input, profile, c.Tag, c.N, c.D, c.Exp, c.Precision)
		}
		for i, got := range check.LeanRows("godiff-go-constant-float-string", len(cases), &input) {
			if got != cases[i].Want || got == mutants[i] {
				log.Fatalf("profile %d row %d: got %q, want %q, reject %q", profile, i, got, cases[i].Want, mutants[i])
			}
		}
	}
	checkNative(cases)
	fmt.Println("Nine native cases and nine cases per Lean profile matched, rejecting three rational and six float alternatives.")
}

func checkNative(cases []row) {
	file, err := os.CreateTemp("", "golean-float-string-review-*.gob")
	must(err)
	defer os.Remove(file.Name())
	encoder := gob.NewEncoder(file)
	for _, c := range cases {
		must(encoder.Encode(c))
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_CONSTANT_FLOAT_STRING", file.Name()))
	must(check.TestInPackage("go/constant", "TestGoLeanFloatString", "difftest/go/constant/float-string/testdata/string_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
