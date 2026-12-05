package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const dir = "difftest/unicode/custom-case/"
	if err := check.TestInPackage("unicode", "TestGoLeanReviewCaseConversion",
		dir+"testdata/export_test.go", dir+"review/testdata/export_test.go", dir+"review/testdata/case_test.go"); err != nil {
		log.Fatal(err)
	}
}
