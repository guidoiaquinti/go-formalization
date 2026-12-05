package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixtures = "difftest/errors/as/review/testdata/"
	if err := check.TestInPackage("errors", "TestGoLeanAsReview", fixtures+"export_test.go", fixtures+"as_test.go"); err != nil {
		log.Fatal(err)
	}
}
