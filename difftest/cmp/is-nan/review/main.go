package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/cmp/is-nan/review/testdata/classification_test.go"
	if err := check.TestInPackage("cmp", "TestGoLeanIsNaNReview", "difftest/cmp/is-nan/review/testdata/export_test.go", fixture); err != nil {
		log.Fatal(err)
	}
}
