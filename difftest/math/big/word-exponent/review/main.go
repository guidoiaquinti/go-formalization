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
	X, Y           uint64
	Base, Exponent string
	LogModulus     uint
	Want           string
}

func main() {
	const word = "18446744073709551621"
	const threeWords = "340282366920938463481821351505477763077"
	cases := []struct {
		fixture
		altered string
	}{
		{fixture{0, 0, "0", "1", 65, "1|misuse"}, "0|misuse"},
		{fixture{0, 99, "0", word, 1, "0|empty base"}, "0|1"},
		{fixture{1, ^uint64(0), "3", word, 1, "1|1"}, "0|1"},
		{fixture{19, 1, "2", word, 257, "19|0"}, "19|1"},
		{fixture{3, 5, "3", word, 65, "243|243"}, "243|0"},
		{fixture{3, 5, "3", word, 67, "243|73786976294838206707"}, "243|243"},
		{fixture{3, 5, "3", threeWords, 131, "243|36354629090917338228375454085818614003"}, "243|1397484096774671192081873883812891459827"},
		{fixture{7, 2, "3", word, 0, "49|0"}, "49|1"},
	}
	file, err := os.CreateTemp("", "golean-word-exponent-review-*.gob")
	must(err)
	defer os.Remove(file.Name())
	enc := gob.NewEncoder(file)
	var input strings.Builder
	for _, c := range cases {
		fmt.Fprintln(&input, 64, c.X, c.Y, c.Base, c.Exponent, c.LogModulus)
		must(enc.Encode(c.fixture))
	}
	must(file.Close())
	for i, got := range check.LeanRows("godiff-math-big-word-exponent", len(cases), strings.NewReader(input.String())) {
		if got != cases[i].Want {
			log.Fatalf("fixture %d: Lean %q, want %q", i, got, cases[i].Want)
		}
		if got == cases[i].altered {
			log.Fatalf("fixture %d: altered observation survived", i)
		}
	}
	must(os.Setenv("GOLEAN_BIG_WORD_EXPONENT", file.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanWordExponent", "difftest/math/big/word-exponent/testdata/exponent_test.go"))
	must(check.TestInPackage("math/big", "TestGoLeanWordExponentReview", "difftest/math/big/word-exponent/testdata/exponent_review_test.go"))
	fmt.Printf("passed %d literal exponent cases, rejected %d altered results, and checked per-call scratch restoration\n", len(cases), len(cases))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
