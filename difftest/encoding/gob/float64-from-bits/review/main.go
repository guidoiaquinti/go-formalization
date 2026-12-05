package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/encoding/gob/float64-from-bits/review/testdata/word_test.go"
	if err := check.TestInPackage("encoding/gob", "TestGoLeanFloat64FromBitsReview", fixture); err != nil {
		log.Fatal(err)
	}
}
