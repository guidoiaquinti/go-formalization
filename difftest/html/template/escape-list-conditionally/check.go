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
	for mode := range 3 {
		for jumps := range 2 {
			fmt.Fprintln(&input, mode, jumps)
			want = append(want, fmt.Sprintf("%d %t %d %t", 30*jumps, mode == 2, jumps, mode == 2))
		}
	}
	for i, got := range check.LeanRows("godiff-html-template-escape-list-conditionally", len(want), &input) {
		if got != want[i] {
			log.Fatalf("row %d: Lean %q, want %q", i+1, got, want[i])
		}
	}
	if err := check.TestInPackage("html/template", "TestGoLeanEscapeListConditionally",
		"difftest/html/template/escape-list-conditionally/testdata/conditional_test.go"); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%d escapeListConditionally cases passed\n", len(want))
}
