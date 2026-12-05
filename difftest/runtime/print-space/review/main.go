package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const dir = "difftest/runtime/print-space/"
	if err := check.TestInPackage("runtime", "TestGoLeanPrintSpaceReview",
		dir+"testdata/capture_test.go", dir+"review/testdata/print_space_review_test.go"); err != nil {
		log.Fatal(err)
	}
}
