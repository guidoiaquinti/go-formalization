package main

import (
	"fmt"
	"log"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const dir = "difftest/internal/saferio/slice-cap/review/"
	if err := check.TestInPackage("internal/saferio", "TestGoLeanReviewSliceCap", dir+"testdata/review_test.go"); err != nil {
		log.Fatal(err)
	}
	cases := []struct{ generic, size, count, want int }{
		{1, 0, 3_500_000, 3_500_000},
		{1, 1, 23, 23},
		{1, 3, 3_500_000, 3_495_253},
		{1, 8, 1_310_721, 1_310_720},
		{0, 2, 12, 12},
		{0, 1, 10_485_759, 10_485_759},
		{0, 1, 10_485_760, 10_485_760},
		{0, 1, 10_485_761, 10_485_760},
		{0, 10_485_761, 2, 1},
	}
	var input strings.Builder
	for _, c := range cases {
		fmt.Fprintln(&input, c.generic, strconv.IntSize, c.size, c.count)
	}
	for i, got := range check.LeanRows("godiff-internal-saferio-slice-cap", len(cases), strings.NewReader(input.String())) {
		if got != strconv.Itoa(cases[i].want) {
			log.Fatalf("size %d: Lean returned %q, want %d", cases[i].size, got, cases[i].want)
		}
	}
	fmt.Println("9 exact Go and Lean capacity controls passed")
}
