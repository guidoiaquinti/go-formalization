package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/internal/fmtsort/compare/review/testdata/review_test.go"
	if err := check.TestInPackage("internal/fmtsort", "TestGoLeanNilCompareReview", fixture, "difftest/internal/fmtsort/compare/testdata/export_compare_test.go"); err != nil {
		log.Fatal(err)
	}
}
