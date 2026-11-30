package main

import (
	"bytes"
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	var input bytes.Buffer
	var want []string
	for entry, receivers := range []int{3, 3, 1} {
		for receiver := range receivers {
			var visit func([]int)
			visit = func(patterns []int) {
				fmt.Fprint(&input, entry, " ", receiver)
				for _, pattern := range patterns {
					fmt.Fprint(&input, " ", pattern)
				}
				fmt.Fprintln(&input)
				var names strings.Builder
				result := ""
				for _, pattern := range patterns {
					if pattern >= 2 {
						result = []string{"no-match 2", "glob"}[pattern-2]
						break
					}
					names.WriteString([]string{"ab", "b"}[pattern])
				}
				if result == "" {
					switch {
					case receiver == 2:
						result = "executed"
					case len(patterns) == 0:
						result = "empty"
					default:
						result = names.String()
					}
				}
				want = append(want, result)
				if len(patterns) < 3 {
					for pattern := range 4 {
						visit(append(patterns, pattern))
					}
				}
			}
			visit(nil)
		}
	}
	for i, got := range check.LeanRows("godiff-html-template-parse-fs", len(want), &input) {
		if got != want[i] {
			log.Fatalf("row %d: Lean %q, want %q", i+1, got, want[i])
		}
	}
	if err := check.TestInPackage("html/template", "TestGoLeanParseFS",
		"difftest/html/template/parse-fs/testdata/fs_test.go"); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%d parseFS cases passed\n", len(want))
}
