package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/encoding/gob/is-sent/review/testdata/field_test.go"
	if err := check.TestInPackage("encoding/gob", "TestGoLeanIsSentReview", fixture); err != nil {
		log.Fatal(err)
	}
}
