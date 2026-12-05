package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixtures = "difftest/errors/is/review/testdata/"
	if err := check.TestInPackage("errors", "TestGoLeanErrorsIsReview", fixtures+"export_test.go", fixtures+"is_test.go"); err != nil {
		log.Fatal(err)
	}
}
