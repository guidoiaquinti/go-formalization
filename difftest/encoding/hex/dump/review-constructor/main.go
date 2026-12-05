package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/encoding/hex/dump/review-constructor/testdata/layout_test.go"
	if err := check.TestInPackage("encoding/hex", "TestGoLeanHexDumpReview", fixture); err != nil {
		log.Fatal(err)
	}
}
