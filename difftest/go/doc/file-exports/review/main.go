package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/go/doc/file-exports/review/testdata/file_exports_review_test.go"
	if err := check.TestInPackage("go/doc", "TestGoLeanFileExportsReview", fixture); err != nil {
		log.Fatal(err)
	}
}
