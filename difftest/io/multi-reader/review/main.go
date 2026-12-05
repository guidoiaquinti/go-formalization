package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const dir = "difftest/io/multi-reader/"
	if err := check.TestInPackage("io", "TestGoLeanReviewConstructor",
		dir+"testdata/export_test.go", dir+"review/testdata/review_test.go"); err != nil {
		log.Fatal(err)
	}
}
