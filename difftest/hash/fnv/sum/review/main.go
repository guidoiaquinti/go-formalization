package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/hash/fnv/sum/review/testdata/sum_test.go"
	if err := check.TestInPackage("hash/fnv", "TestGoLeanFNVSumReview", fixture); err != nil {
		log.Fatal(err)
	}
}
