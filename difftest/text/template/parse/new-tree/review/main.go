package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/text/template/parse/new-tree/review/testdata/review_test.go"
	if err := check.TestInPackage("text/template/parse", "TestGoLeanNewTreeReview", fixture); err != nil {
		log.Fatal(err)
	}
}
