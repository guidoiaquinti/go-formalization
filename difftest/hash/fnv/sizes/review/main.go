package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/hash/fnv/sizes/review/testdata/sizes_test.go"
	if err := check.TestInPackage("hash/fnv", "TestGoLeanReviewSizes", fixture); err != nil {
		log.Fatal(err)
	}
}
