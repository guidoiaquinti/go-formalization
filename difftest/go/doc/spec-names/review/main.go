package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/go/doc/spec-names/review/spec_names_test.go.txt"
	if err := check.TestInPackage("go/doc", "TestGoLeanDocSpecNamesReview", fixture); err != nil {
		log.Fatal(err)
	}
}
