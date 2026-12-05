package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/encoding/gob/wire-type-string/review/testdata/precedence_test.go"
	if err := check.TestInPackage("encoding/gob", "TestGoLeanWireTypePrecedenceReview", fixture); err != nil {
		log.Fatal(err)
	}
}
