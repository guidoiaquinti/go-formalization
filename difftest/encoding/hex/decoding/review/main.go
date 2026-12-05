package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/encoding/hex/decoding/review/testdata/decoding_test.go"
	if err := check.TestInPackage("encoding/hex", "TestGoLeanHexDecodingReview", fixture); err != nil {
		log.Fatal(err)
	}
}
