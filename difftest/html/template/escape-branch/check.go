package main

import (
	"bytes"
	"fmt"
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	want := []string{"branch", "0", "0", "missing", "reentry branch"}
	var input bytes.Buffer
	for i := range want {
		fmt.Fprintln(&input, i)
	}
	for i, got := range check.LeanRows("godiff-html-template-escape-branch", len(want), &input) {
		if got != want[i] {
			log.Fatalf("fixture %d: Lean %q, want %q", i, got, want[i])
		}
	}
	if err := check.TestInPackage("html/template", "TestGoLeanEscapeBranch",
		"difftest/html/template/escape-branch/testdata/branch_test.go"); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%d escapeBranch cases passed\n", len(want))
}
