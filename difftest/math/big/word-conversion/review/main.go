package main

import (
	"encoding/gob"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Base, Leaf, Words, OutSize int
	Value, Want                string
}

func main() {
	const small = "340282366920938463463374607431768223801"
	const large = "2135987035920910082395021706169552114602704522356652769947041607822219725780640550022962086948921"
	const hex = "100000000000000000000000000003039"
	first := "1" + strings.Repeat("0", 38) + ":127:38"
	second := "1" + strings.Repeat("0", 77) + ":256:77"
	hexFirst := "21267647932558653966460912964485513216:125:31"
	cases := []struct {
		fixture
		altered string
	}{
		{fixture{10, 2, 3, len(small) + 2, small, first + "|00" + small}, "|00" + small},
		{fixture{10, 2, 6, len(large), large, first + "," + second + "|" + large}, first + "|" + large},
		{fixture{10, 0, 3, len(small) + 2, small, "|00" + small}, first + "|00" + small},
		{fixture{10, 8, 3, len(small), small, "|" + small}, first + "|" + small},
		{fixture{16, 2, 3, len(hex) + 1, small, hexFirst + "|0" + hex}, hexFirst + "|" + hex + "0"},
		{fixture{10, 0, 3, 4, small, "|3801"}, "|3402"},
		{fixture{16, 0, 3, 4, small, "|3039"}, "|3903"},
	}
	file, err := os.CreateTemp("", "golean-word-conversion-review-*.gob")
	must(err)
	defer os.Remove(file.Name())
	enc := gob.NewEncoder(file)
	var input strings.Builder
	for _, c := range cases {
		fmt.Fprintln(&input, 64, c.Base, c.Leaf, c.Words, c.Value, c.OutSize)
		must(enc.Encode(c.fixture))
	}
	must(file.Close())
	for i, got := range check.LeanRows("godiff-math-big-word-conversion", len(cases), strings.NewReader(input.String())) {
		if got != cases[i].Want {
			log.Fatalf("fixture %d: Lean %q, want %q", i, got, cases[i].Want)
		}
		if got == cases[i].altered {
			log.Fatalf("fixture %d: altered result survived", i)
		}
	}
	must(os.Setenv("GOLEAN_BIG_WORD_CONVERSION", file.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanWordConversion", "difftest/math/big/word-conversion/testdata/conversion_test.go"))
	must(check.TestInPackage("math/big", "TestGoLeanWordConversionReview", "difftest/math/big/word-conversion/testdata/conversion_review_test.go"))
	fmt.Printf("passed %d fixed word-conversion fixtures, rejected %d altered observations, and checked cache growth\n", len(cases), len(cases))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
