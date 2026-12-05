package main

import (
	"fmt"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	if err := check.TestInPackage("go/token", "TestGoLeanKeywordInit", "difftest/go/token/keyword-init/testdata/keywords_test.go"); err != nil {
		panic(err)
	}
	words := []string{"break", "case", "chan", "const", "continue", "default", "defer", "else", "fallthrough",
		"for", "func", "go", "goto", "if", "import", "interface", "map", "package", "range", "return",
		"select", "struct", "switch", "type", "var"}
	for i, row := range check.LeanRows("godiff-go-token-keyword-init", len(words), nil) {
		if want := fmt.Sprintf("%s %d", words[i], 61+i); row != want {
			panic(fmt.Sprintf("row %d: got %q, want %q", i, row, want))
		}
	}
	fmt.Println("all 25 Go and Lean keyword entries agreed")
}
