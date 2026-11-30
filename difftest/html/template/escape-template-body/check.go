package main

import (
	"bytes"
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	rows := []string{"0 0 0 0", "10 10 1 0", "10 10 0 1", "10 10 1 1", "0 27 0 0"}
	want := []string{
		"0 0 true 0 false",
		"10 1 true 10 false",
		"10 0 true 10 true",
		"10 1 false 10 false",
		"27 0 false 0 false",
	}
	input := bytes.NewBufferString(strings.Join(rows, "\n") + "\n")
	for i, got := range check.LeanRows("godiff-html-template-escape-template-body", len(want), input) {
		if got != want[i] {
			log.Fatalf("row %d: Lean %q, want %q", i+1, got, want[i])
		}
	}
	if err := check.TestInPackage("html/template", "TestGoLeanEscapeTemplateBody",
		"difftest/html/template/escape-template-body/testdata/body_test.go"); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%d escapeTemplateBody cases passed\n", len(want))
}
