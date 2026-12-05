package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/internal/fmtsort/sort/review/testdata/review_test.go"
	if err := check.TestInPackage("internal/fmtsort", "TestGoLeanSortReview", fixture); err != nil {
		log.Fatal(err)
	}
}
