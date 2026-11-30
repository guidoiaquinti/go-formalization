package main

import (
	"bytes"
	"fmt"
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	var input bytes.Buffer
	var want []string
	for _, first := range []int{-1, 0, 1} {
		for _, second := range []int{-1, 0, 1} {
			for a := range 2 {
				for b := range 2 {
					fmt.Fprintln(&input, 0, first, a, second, b)
					var expected string
					switch {
					case a == 1:
						expected = fmt.Sprintf("%d|0", first)
					case b == 1:
						expected = fmt.Sprintf("%d|0,%d", second, first)
					default:
						result := -2
						if first < 0 {
							result = first
						}
						expected = fmt.Sprintf("%d|0,%d", result, first)
					}
					want = append(want, expected)
				}
			}
		}
	}
	for i, got := range check.LeanRows("godiff-html-template-compute-out-ctx", len(want), &input) {
		if got != want[i] {
			log.Fatalf("row %d: Lean %q, want %q", i+1, got, want[i])
		}
	}
	if err := check.TestInPackage("html/template", "TestGoLeanComputeOutCtx",
		"difftest/html/template/compute-out-ctx/testdata/out_test.go"); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%d scripted Lean cases and 4 Go body fixtures passed\n", len(want))
}
