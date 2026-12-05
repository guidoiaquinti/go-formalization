package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/encoding/hex/streams/review/testdata/streams_test.go"
	if err := check.TestInPackage("encoding/hex", "TestGoLeanHexStreamsReview", fixture); err != nil {
		log.Fatal(err)
	}
}
