package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const dir = "difftest/runtime/print-uintptr/"
	if err := check.TestInPackage("runtime", "TestGoLeanPrintUintptrReview",
		dir+"testdata/capture_test.go", dir+"review/testdata/print_uintptr_review_test.go"); err != nil {
		log.Fatal(err)
	}
}
