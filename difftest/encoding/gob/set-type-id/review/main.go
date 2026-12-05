package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/encoding/gob/set-type-id/review/testdata/registration_test.go"
	if err := check.TestInPackage("encoding/gob", "TestGoLeanSetTypeIDReview", fixture); err != nil {
		log.Fatal(err)
	}
}
