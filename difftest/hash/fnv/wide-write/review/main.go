package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/hash/fnv/wide-write/review/testdata/wide_write_test.go"
	if err := check.TestInPackage("hash/fnv", "TestGoLeanFNVWideWriteReview", fixture); err != nil {
		log.Fatal(err)
	}
}
