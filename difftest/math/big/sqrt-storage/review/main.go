package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const bridge = "difftest/math/big/sqrt-storage/review/testdata/storage_test.go"
	if err := check.TestInPackage("math/big", "TestGoLeanReviewSqrtStorage", bridge); err != nil {
		log.Fatal(err)
	}
	rows := []struct {
		width, precision int
		buffer           string
	}{
		{32, 31, "0:0:true"},
		{32, 32, "2:6:false"},
		{32, 63, "2:6:false"},
		{64, 63, "0:0:true"},
		{64, 64, "2:6:false"},
		{64, 127, "2:6:false"},
		{64, 128, "4:8:false"},
	}
	var input strings.Builder
	for _, r := range rows {
		fmt.Fprintln(&input, r.width, r.precision)
	}
	var failures [3]int
	for i, got := range check.LeanRows("godiff-math-big-sqrt-storage", len(rows), strings.NewReader(input.String())) {
		r := rows[i]
		want := r.buffer + "|3:53:true"
		if got != want {
			log.Fatalf("width %d precision %d: Lean %s, want %s", r.width, r.precision, got, want)
		}
		ceil := 2 * ((r.precision + r.width - 1) / r.width)
		if fmt.Sprintf("%d:%d:false", ceil, ceil+4) != r.buffer {
			failures[0]++
		}
		floor := 2 * (r.precision / r.width)
		if fmt.Sprintf("%d:%d:%t", floor, floor, floor == 0) != r.buffer {
			failures[1]++
		}
		if r.buffer+"|3:53:false" != want {
			failures[2]++
		}
	}
	if failures != [3]int{4, 5, 7} {
		log.Fatalf("unexpected mutant failure counts: %v", failures)
	}
	fmt.Printf("%d literal Lean storage rows, ceil, no capacity reserve and fresh constant mutant failures %v\n", len(rows), failures)
}
