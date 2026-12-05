package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/go/doc/filter-spec/review/testdata/review_test.go"
	if err := check.TestInPackage("go/doc", "TestGoLeanFilterSpecReview", fixture); err != nil {
		log.Fatal(err)
	}
}
