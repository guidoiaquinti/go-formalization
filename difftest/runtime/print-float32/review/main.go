package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const dir = "difftest/runtime/print-float32/"
	if err := check.TestInPackage("runtime", "TestGoLeanPrintFloat32Review",
		dir+"testdata/capture_test.go", dir+"review/testdata/print_float32_review_test.go"); err != nil {
		log.Fatal(err)
	}
}
