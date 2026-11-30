package main

import (
	"bytes"
	"fmt"
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	want := []string{"ok|enabled|true", "end root|disabled|false", "prior root|disabled|false", "missing missing|initial|false"}
	var input bytes.Buffer
	for fixture := range want {
		fmt.Fprintln(&input, fixture)
	}
	for i, got := range check.LeanRows("godiff-html-template-top-level-escape", len(want), &input) {
		if got != want[i] {
			log.Fatalf("row %d: Lean %q, want %q", i+1, got, want[i])
		}
	}
	if err := check.TestInPackage("html/template", "TestGoLeanTopLevelEscape",
		"difftest/html/template/top-level-escape/testdata/escape_test.go"); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%d escapeTemplate cases passed\n", len(want))
}
