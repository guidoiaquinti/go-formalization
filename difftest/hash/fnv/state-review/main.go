package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/hash/fnv/state-review/testdata/state_test.go"
	if err := check.TestInPackage("hash/fnv", "TestGoLeanFNVStateReview", fixture); err != nil {
		log.Fatal(err)
	}
}
