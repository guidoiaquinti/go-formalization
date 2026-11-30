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
	for funcs := range 2 {
		for derived := range 2 {
			for edits := range 2 {
				fmt.Fprintln(&input, 1, funcs, derived, edits)
				want = append(want, fmt.Sprintf("ok %t %t %t true", funcs != 0, derived != 0, edits != 0))
			}
		}
	}
	fmt.Fprintln(&input, "0 0 0 1")
	want = append(want, "no templates false false false false")
	for i, got := range check.LeanRows("godiff-html-template-escaper-commit", len(want), &input) {
		if got != want[i] {
			log.Fatalf("row %d: Lean %q, want %q", i+1, got, want[i])
		}
	}
	if err := check.TestInPackage("html/template", "TestGoLeanEscaperCommit",
		"difftest/html/template/escaper-commit/testdata/commit_test.go"); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%d escaper.commit cases passed\n", len(want))
}
