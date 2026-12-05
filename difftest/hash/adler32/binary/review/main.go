package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/hash/adler32/binary/review/testdata/binary_test.go"
	if err := check.TestInPackage("hash/adler32", "TestGoLeanAdler32BinaryReview", fixture); err != nil {
		log.Fatal(err)
	}
}
