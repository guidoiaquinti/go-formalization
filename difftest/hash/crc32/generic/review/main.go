package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/hash/crc32/generic/review/testdata/generic_test.go"
	if err := check.TestInPackage("hash/crc32", "TestGoLeanCRC32GenericReview", fixture); err != nil {
		log.Fatal(err)
	}
}
