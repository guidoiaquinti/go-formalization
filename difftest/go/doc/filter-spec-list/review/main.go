package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/go/doc/filter-spec-list/review/testdata/review_test.go"
	if err := check.TestInPackage("go/doc", "TestGoLeanFilterSpecListReview", fixture); err != nil {
		log.Fatal(err)
	}
}
