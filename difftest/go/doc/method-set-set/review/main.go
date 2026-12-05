package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/go/doc/method-set-set/review/testdata/review_test.go"
	if err := check.TestInPackage("go/doc", "TestGoLeanMethodSetSetReview", fixture); err != nil {
		log.Fatal(err)
	}
}
