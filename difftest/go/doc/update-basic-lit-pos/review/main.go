package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/go/doc/update-basic-lit-pos/review/testdata/review_test.go"
	if err := check.TestInPackage("go/doc", "TestGoLeanBasicLitPosReview", fixture); err != nil {
		log.Fatal(err)
	}
}
