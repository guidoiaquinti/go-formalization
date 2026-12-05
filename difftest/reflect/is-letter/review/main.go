package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const dir = "difftest/reflect/is-letter/"
	if err := check.TestInPackage("reflect", "TestGoLeanIsLetterReview",
		dir+"testdata/export_test.go", dir+"review/testdata/is_letter_review_test.go"); err != nil {
		log.Fatal(err)
	}
}
