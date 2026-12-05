package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/internal/coverage/calloc/allocate/review/testdata/review_test.go"
	if err := check.TestInPackage("internal/coverage/calloc", "TestGoLeanCounterAllocReview", fixture); err != nil {
		log.Fatal(err)
	}
}
