package main

import (
	"bytes"
	"fmt"
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	want := []string{"0|a &lt; b", "0|-", "0|AB", "19| ", "10|<LF>", "25| "}
	var input bytes.Buffer
	for i := range want {
		fmt.Fprintln(&input, i)
	}
	for i, got := range check.LeanRows("godiff-html-template-escape-text", len(want), &input) {
		if got != want[i] {
			log.Fatalf("fixture %d: Lean %q, want %q", i, got, want[i])
		}
	}
	if err := check.TestInPackage("html/template", "TestGoLeanEscapeText",
		"difftest/html/template/escape-text/testdata/text_test.go"); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%d escapeText cases passed\n", len(want))
}
