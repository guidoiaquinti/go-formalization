package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/go/types/compare-func/review/testdata/compare_func_review_test.go"
	if err := check.TestInPackage("go/types", "TestGoLeanCompareFuncReview", fixture); err != nil {
		log.Fatal(err)
	}
	const exported = "1 1 2 3 206 169 112 47 255"
	const hidden = "2 0 1 4 97 112 47 195 169"
	const rawHidden = "3 0 1 3 97 112 47 255"
	const samePath = "4 0 1 4 97 112 47 195 169"
	const otherExported = "5 1 2 4 206 169 112 47 195 169"
	const longer = "6 0 2 3 97 98 112 47 255"
	const nilFunc = "0 0 0 0"
	witnesses := []struct{ first, second, want string }{
		{exported, hidden, "-1"},
		{hidden, exported, "1"},
		{rawHidden, hidden, "1"},
		{hidden, samePath, "0"},
		{exported, otherExported, "0"},
		{hidden, longer, "-1"},
		{hidden, hidden, "0"},
		{nilFunc, hidden, "nil receiver panic"},
		{hidden, nilFunc, "nil receiver panic"},
		{nilFunc, nilFunc, "nil receiver panic"},
	}
	var input strings.Builder
	for _, w := range witnesses {
		fmt.Fprintln(&input, w.first, w.second)
	}
	for i, got := range check.LeanRows("godiff-go-types-compare-func", len(witnesses), strings.NewReader(input.String())) {
		if want := witnesses[i].want; got != want {
			log.Fatalf("Lean function-order row %d = %q, want %q", i+1, got, want)
		}
	}
	fmt.Printf("Go and Lean passed %d function-order controls.\n", len(witnesses))
}
