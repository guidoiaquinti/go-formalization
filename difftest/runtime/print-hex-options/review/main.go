package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const dir = "difftest/runtime/print-hex-options/"
	if err := check.TestInPackage("runtime", "TestGoLeanPrintHexOptionsReview",
		dir+"testdata/capture_test.go", dir+"review/testdata/print_hex_options_review_test.go"); err != nil {
		log.Fatal(err)
	}
}
