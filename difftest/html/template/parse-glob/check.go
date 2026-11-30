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
	for entry, receivers := range []int{3, 3, 1} {
		for receiver := range receivers {
			for pattern, result := range []string{"2", "3", "0 a", "0 a,b", "4", "5"} {
				fmt.Fprintln(&input, entry, receiver, pattern)
				if receiver == 2 {
					result = "1"
				}
				want = append(want, result)
			}
		}
	}
	for i, got := range check.LeanRows("godiff-html-template-parse-glob", len(want), &input) {
		if got != want[i] {
			log.Fatalf("row %d: Lean %q, want %q", i+1, got, want[i])
		}
	}
	if err := check.TestInPackage("html/template", "TestGoLeanParseGlob",
		"difftest/html/template/parse-glob/testdata/glob_test.go"); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%d parseGlob branch cases passed\n", len(want))
}
