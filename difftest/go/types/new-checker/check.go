package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/go/types/new-checker/testdata/constructor_test.go"
	if err := check.TestInPackage("go/types", "TestGoLeanNewChecker", fixture); err != nil {
		log.Fatal(err)
	}
	var input strings.Builder
	var expected []string
	for config := range 3 {
		for fset := range 2 {
			for pkg := range 3 {
				for info := range 2 {
					fmt.Fprintln(&input, config, fset, pkg, info)
					context := 0
					if config == 2 {
						context = 1
					}
					expected = append(expected, fmt.Sprintf("%t %d %d %d %t true true true true",
						config == 0, context, fset, pkg, info == 0))
				}
			}
		}
	}
	for i, got := range check.LeanRows("godiff-go-types-new-checker", len(expected), strings.NewReader(input.String())) {
		if got != expected[i] {
			log.Fatalf("profile %d: Lean returned %q, want %q", i, got, expected[i])
		}
	}
	fmt.Printf("%d deterministic NewChecker profiles agreed in Go and Lean\n", len(expected))
}
