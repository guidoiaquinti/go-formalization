package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/encoding/gob/new-gob-encoder-type/review/testdata/registration_test.go"
	if err := check.TestInPackage("encoding/gob", "TestGoLeanNewGobEncoderTypeReview", fixture); err != nil {
		log.Fatal(err)
	}
}
