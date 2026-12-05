package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/go/doc/example-suffix/review/example_suffix_test.go.txt"
	if err := check.TestInPackage("go/doc", "TestGoLeanDocExampleSuffixReview", fixture); err != nil {
		log.Fatal(err)
	}
}
