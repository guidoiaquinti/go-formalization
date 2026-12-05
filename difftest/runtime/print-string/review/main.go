package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const dir = "difftest/runtime/print-string/"
	if err := check.TestInPackage("runtime", "TestGoLeanPrintStringReview",
		dir+"testdata/capture_test.go", dir+"review/testdata/print_string_review_test.go"); err != nil {
		log.Fatal(err)
	}
}
