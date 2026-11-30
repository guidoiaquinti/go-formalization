package main

import (
	"bytes"
	"fmt"
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	want := []string{"true - undefined", "true - incomplete", "true - out-of-sync",
		"true - cached", "true target ok", "true target fresh", "true target ok"}
	var input bytes.Buffer
	for i := range want {
		fmt.Fprintln(&input, i)
	}
	for i, got := range check.LeanRows("godiff-html-template-lookup-and-escape", len(want), &input) {
		if got != want[i] {
			log.Fatalf("row %d: Lean %q, want %q", i+1, got, want[i])
		}
	}
	if err := check.TestInPackage("html/template", "TestGoLeanLookupAndEscape",
		"difftest/html/template/lookup-and-escape/testdata/lookup_test.go"); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%d lookupAndEscapeTemplate fixtures passed\n", len(want))
}
