package main

import (
	"bytes"
	"fmt"
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	want := []string{"true incomplete -", "true ok ok", "true fresh fresh",
		"true cached cached", "true ok ok"}
	var input bytes.Buffer
	for fixture := range want {
		fmt.Fprintln(&input, fixture)
	}
	for i, got := range check.LeanRows("godiff-html-template-template-escape", len(want), &input) {
		if got != want[i] {
			log.Fatalf("row %d: Lean %q, want %q", i+1, got, want[i])
		}
	}
	if err := check.TestInPackage("html/template", "TestGoLeanTemplateEscape",
		"difftest/html/template/template-escape/testdata/escape_test.go"); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%d Template.escape cases passed\n", len(want))
}
