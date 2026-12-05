package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const dir = "difftest/runtime/print-complex128/"
	if err := check.TestInPackage("runtime", "TestGoLeanPrintComplex128Review",
		dir+"testdata/capture_test.go", dir+"review/testdata/print_complex128_review_test.go"); err != nil {
		log.Fatal(err)
	}
}
