package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/encoding/xml/decoder-byte-review/testdata/byte_test.go"
	if err := check.TestInPackage("encoding/xml", "TestGoLeanDecoderByteReview", fixture); err != nil {
		log.Fatal(err)
	}
}
