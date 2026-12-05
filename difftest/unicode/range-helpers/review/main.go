package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const dir = "difftest/unicode/range-helpers/"
	if err := check.TestInPackage("unicode", "TestGoLeanReviewRangeHelpers",
		dir+"testdata/export_test.go", dir+"review/testdata/helpers_test.go"); err != nil {
		log.Fatal(err)
	}
}
