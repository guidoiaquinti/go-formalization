package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const file = "difftest/go/types/checker-single-index/review/testdata/single_index_review_test.go"
	if err := check.TestInPackage("go/types", "TestGoLeanTypesCheckerSingleIndexReview", file); err != nil {
		log.Fatal(err)
	}
}
