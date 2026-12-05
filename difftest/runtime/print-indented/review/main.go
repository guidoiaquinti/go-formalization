package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const dir = "difftest/runtime/print-indented/"
	if err := check.TestInPackage("runtime", "TestGoLeanPrintIndentedReview",
		dir+"testdata/capture_test.go", dir+"review/testdata/print_indented_review_test.go"); err != nil {
		log.Fatal(err)
	}
}
