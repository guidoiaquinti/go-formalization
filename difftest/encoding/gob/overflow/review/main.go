package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/encoding/gob/overflow/review/testdata/message_test.go"
	if err := check.TestInPackage("encoding/gob", "TestGoLeanOverflowReview", fixture); err != nil {
		log.Fatal(err)
	}
}
