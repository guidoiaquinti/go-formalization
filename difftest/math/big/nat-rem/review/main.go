package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	var input strings.Builder
	cases := []struct{ row, want string }{
		{"100 7 8", "2|8"},
		{"100 0 8", "division by zero|8"},
		{"18446744073709551617 18446744073709551616 12", "1|12"},
	}
	for _, c := range cases {
		fmt.Fprintln(&input, c.row)
	}
	for i, got := range check.LeanRows("godiff-math-big-nat-rem", len(cases), strings.NewReader(input.String())) {
		if got != cases[i].want {
			log.Fatalf("row %d: Lean %q, want %q", i, got, cases[i].want)
		}
	}
	if err := check.TestInPackage("math/big", "TestGoLeanNatRemReview", "difftest/math/big/nat-rem/testdata/rem_review_test.go"); err != nil {
		log.Fatal(err)
	}
}
