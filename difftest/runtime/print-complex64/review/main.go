package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const dir = "difftest/runtime/print-complex64/"
	if err := check.TestInPackage("runtime", "TestGoLeanPrintComplex64Review",
		dir+"testdata/capture_test.go", dir+"review/testdata/print_complex64_review_test.go"); err != nil {
		log.Fatal(err)
	}
}
