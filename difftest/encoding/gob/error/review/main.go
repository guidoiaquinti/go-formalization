package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/encoding/gob/error/review/testdata/panic_test.go"
	if err := check.TestInPackage("encoding/gob", "TestGoLeanErrorWrapperReview", fixture); err != nil {
		log.Fatal(err)
	}
}
