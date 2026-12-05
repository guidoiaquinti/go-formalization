package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/hash/fnv/reset/review/testdata/reset_test.go"
	if err := check.TestInPackage("hash/fnv", "TestGoLeanReviewReset", fixture); err != nil {
		log.Fatal(err)
	}
}
