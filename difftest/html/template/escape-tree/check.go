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
	for _, state := range []int{0, 10} {
		key := "callee"
		if state == 10 {
			key = "callee$htmltemplate_stateJS"
		}
		for mode, result := range []string{"27", "missing", "incomplete", fmt.Sprint(state), fmt.Sprint(state)} {
			fmt.Fprintln(&input, state, mode)
			if state == 10 && mode == 4 {
				result = "12"
			}
			want = append(want, fmt.Sprintf("%s %t %s", key, state == 10 && mode == 3, result))
		}
	}
	for i, got := range check.LeanRows("godiff-html-template-escape-tree", len(want), &input) {
		if got != want[i] {
			log.Fatalf("row %d: Lean %q, want %q", i+1, got, want[i])
		}
	}
	if err := check.TestInPackage("html/template", "TestGoLeanEscapeTree",
		"difftest/html/template/escape-tree/testdata/tree_test.go"); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%d escapeTree cases passed\n", len(want))
}
