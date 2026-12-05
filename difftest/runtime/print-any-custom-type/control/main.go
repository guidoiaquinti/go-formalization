package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const dir = "difftest/runtime/print-any-custom-type/"
	if err := check.TestInPackage("runtime", "TestGoLeanPrintAnyCustomTypeReview",
		dir+"testdata/capture_test.go", dir+"control/testdata/review_test.go"); err != nil {
		log.Fatal(err)
	}
}
