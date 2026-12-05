package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/encoding/xml/decoder-position-review/testdata/position_test.go"
	if err := check.TestInPackage("encoding/xml", "TestGoLeanDecoderPositionReview", fixture); err != nil {
		log.Fatal(err)
	}
}
