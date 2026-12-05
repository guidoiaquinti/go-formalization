package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const base = "difftest/math/rand/source-review/testdata/"
	if err := check.TestInPackage("math/rand", "TestGoLeanRandSourceReview",
		base+"bridge_test.go", base+"source_review_test.go"); err != nil {
		log.Fatal(err)
	}
}
