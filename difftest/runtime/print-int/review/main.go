package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const dir = "difftest/runtime/print-int/"
	if err := check.TestInPackage("runtime", "TestGoLeanPrintIntReview",
		dir+"testdata/capture_test.go", dir+"review/testdata/print_int_review_test.go"); err != nil {
		log.Fatal(err)
	}
}
