package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/go/doc/comment/doc-link/review/testdata/review_test.go"
	if err := check.TestInPackage("go/doc/comment", "TestGoLeanDocLinkReview", fixture); err != nil {
		log.Fatal(err)
	}
}
