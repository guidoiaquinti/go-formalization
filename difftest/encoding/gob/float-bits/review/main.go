package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/encoding/gob/float-bits/review/testdata/reversal_test.go"
	if err := check.TestInPackage("encoding/gob", "TestGoLeanFloatBitsReview", fixture); err != nil {
		log.Fatal(err)
	}
}
