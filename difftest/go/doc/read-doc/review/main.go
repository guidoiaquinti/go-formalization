package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/go/doc/read-doc/review/testdata/review_test.go"
	if err := check.TestInPackage("go/doc", "TestGoLeanReadDocReview", fixture); err != nil {
		log.Fatal(err)
	}
}
