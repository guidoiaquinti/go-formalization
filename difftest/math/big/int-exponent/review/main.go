package main

import (
	"encoding/gob"
	"fmt"
	"log"
	"math/big"
	"os"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	X, Y, M  string
	Receiver int
	Want     string
}

func optional(s string) string {
	if s == "nil" {
		return "0 0"
	}
	return "1 " + s
}

func main() {
	cases := []struct {
		fixture
		altered string
	}{
		{fixture{"-2", "-1", "5", 1, "3"}, "2"},
		{fixture{"-2", "-1", "-5", 2, "3"}, "2"},
		{fixture{"-2", "-2", "5", 3, "4"}, "1"},
		{fixture{"-2", "3", "-5", 4, "2"}, "-3"},
		{fixture{"2", "-1", "4", 0, "no inverse"}, "nil pointer"},
		{fixture{"2", "-1", "4", 4, "no inverse"}, "0"},
		{fixture{"-2", "-3", "nil", 2, "1"}, "-8"},
		{fixture{"-2", "3", "0", 4, "-8"}, "0"},
		{fixture{"nil", "-1", "nil", 1, "nil pointer"}, "1"},
		{fixture{"2", "nil", "5", 1, "nil pointer"}, "1"},
		{fixture{"2", "3", "5", 0, "nil pointer"}, "3"},
		{fixture{"-2", "0", "1", 3, "0"}, "1"},
	}
	// Preserve the pinned discrepancy independently of the exponent fixture.
	inverse := new(big.Int).ModInverse(big.NewInt(-2), big.NewInt(5))
	if inverse == nil || inverse.Cmp(big.NewInt(2)) != 0 {
		log.Fatalf("literal inverse differs from 2: %v", inverse)
	}
	file, err := os.CreateTemp("", "golean-int-exponent-review-*.gob")
	must(err)
	defer os.Remove(file.Name())
	enc := gob.NewEncoder(file)
	var input strings.Builder
	for _, c := range cases {
		present := 1
		if c.Receiver == 0 {
			present = 0
		}
		fmt.Fprintln(&input, present, optional(c.X), optional(c.Y), optional(c.M))
		must(enc.Encode(c.fixture))
	}
	must(file.Close())
	for i, got := range check.LeanRows("godiff-math-big-int-exponent", len(cases), strings.NewReader(input.String())) {
		if got != cases[i].Want {
			log.Fatalf("fixture %d: Lean %q, want %q", i, got, cases[i].Want)
		}
		if got == cases[i].altered {
			log.Fatalf("fixture %d: altered observation survived", i)
		}
	}
	must(os.Setenv("GOLEAN_BIG_INT_EXPONENT", file.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanIntExponent", "difftest/math/big/int-exponent/testdata/exponent_test.go"))
	fmt.Printf("passed %d literal signed exponent fixtures and rejected %d altered observations\n", len(cases), len(cases))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
