package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const base = "difftest/math/rand/private-read/review/testdata/"
	if err := check.TestInPackage("math/rand", "TestGoLeanPrivateReadReview",
		base+"bridge_test.go", base+"read_review_test.go"); err != nil {
		log.Fatal(err)
	}
}
