package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const dir = "difftest/strconv/number-errors/"
	if err := check.TestInPackage("strconv", "TestGoLeanReviewNumberErrors",
		dir+"testdata/export_test.go", dir+"review/testdata/errors_test.go"); err != nil {
		log.Fatal(err)
	}
}
