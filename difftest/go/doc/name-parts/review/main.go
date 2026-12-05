package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/go/doc/name-parts/testdata/name_parts_review_test.go"
	if err := check.TestInPackage("go/doc", "TestGoLeanDocNamePartsReview", fixture); err != nil {
		log.Fatal(err)
	}
}
