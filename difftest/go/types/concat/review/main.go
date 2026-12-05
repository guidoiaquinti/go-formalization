package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const file = "difftest/go/types/concat/review/testdata/concat_review_test.go"
	if err := check.TestInPackage("go/types", "TestGoLeanConcatReview", file); err != nil {
		log.Fatal(err)
	}
}
