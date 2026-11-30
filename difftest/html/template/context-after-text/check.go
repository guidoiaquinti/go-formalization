package main

import (
	"bytes"
	"fmt"
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	want := []string{"8 0 2 4", "8 0 2 8", "1 0 0 5", "1 0 0 11",
		"1 1 0 16", "1 0 0 3", "bad HTML", "0 0 0 0"}
	var input bytes.Buffer
	for i := range want {
		fmt.Fprintln(&input, i)
	}
	for i, got := range check.LeanRows("godiff-html-template-context-after-text", len(want), &input) {
		if got != want[i] {
			log.Fatalf("fixture %d: Lean %q, want %q", i, got, want[i])
		}
	}
	if err := check.TestInPackage("html/template", "TestGoLeanContextAfterText",
		"difftest/html/template/context-after-text/testdata/context_test.go"); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%d contextAfterText fixtures passed\n", len(want))
}
