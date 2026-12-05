package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/go/doc/comment/import-and-text-review/testdata/review_test.go"
	if err := check.TestInPackage("go/doc/comment", "TestGoLeanImportAndTextReview", fixture); err != nil {
		log.Fatal(err)
	}
}
