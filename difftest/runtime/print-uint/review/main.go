package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const dir = "difftest/runtime/print-uint/"
	if err := check.TestInPackage("runtime", "TestGoLeanPrintUintReview",
		dir+"testdata/capture_test.go", dir+"review/testdata/print_uint_review_test.go"); err != nil {
		log.Fatal(err)
	}
}
