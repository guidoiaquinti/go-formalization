package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const file = "difftest/go/types/checker-type-argument-count/review/testdata/checker_type_argument_count_review_test.go"
	if err := check.TestInPackage("go/types", "TestGoLeanTypeArgumentCountReview", file); err != nil {
		log.Fatal(err)
	}
}
