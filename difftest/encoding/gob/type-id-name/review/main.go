package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/encoding/gob/type-id-name/review/testdata/names_test.go"
	if err := check.TestInPackage("encoding/gob", "TestGoLeanTypeIDNameReview", fixture); err != nil {
		log.Fatal(err)
	}
}
