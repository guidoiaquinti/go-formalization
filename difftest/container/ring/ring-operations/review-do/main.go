package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/container/ring/ring-operations/review-do/testdata/do_test.go"
	if err := check.TestInPackage("container/ring", "TestGoLeanRingDoReview", fixture); err != nil {
		log.Fatal(err)
	}
}
