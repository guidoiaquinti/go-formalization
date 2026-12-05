package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const dir = "difftest/runtime/print-newline/"
	if err := check.TestInPackage("runtime", "TestGoLeanPrintNewlineReview",
		dir+"testdata/capture_test.go", dir+"review/testdata/print_newline_review_test.go"); err != nil {
		log.Fatal(err)
	}
}
