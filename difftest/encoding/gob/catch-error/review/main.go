package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/encoding/gob/catch-error/review/testdata/recovery_test.go"
	if err := check.TestInPackage("encoding/gob", "TestGoLeanCatchErrorReview", fixture); err != nil {
		log.Fatal(err)
	}
}
