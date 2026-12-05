package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/go/doc/filter-expr-list/review/testdata/review_test.go"
	if err := check.TestInPackage("go/doc", "TestGoLeanFilterExprListReview", fixture); err != nil {
		log.Fatal(err)
	}
}
