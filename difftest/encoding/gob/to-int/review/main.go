package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/encoding/gob/to-int/review/testdata/signed_word_test.go"
	if err := check.TestInPackage("encoding/gob", "TestGoLeanToIntReview", fixture); err != nil {
		log.Fatal(err)
	}
}
