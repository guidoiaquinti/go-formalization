package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/encoding/gob/gob-encoder-type-string/review/testdata/name_test.go"
	if err := check.TestInPackage("encoding/gob", "TestGoLeanGobEncoderNameReview", fixture); err != nil {
		log.Fatal(err)
	}
}
