package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/encoding/gob/lookup-type-info/review/testdata/priority_test.go"
	if err := check.TestInPackage("encoding/gob", "TestGoLeanLookupTypeInfoReview", fixture); err != nil {
		log.Fatal(err)
	}
}
