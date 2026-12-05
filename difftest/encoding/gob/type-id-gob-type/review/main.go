package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/encoding/gob/type-id-gob-type/review/testdata/sentinel_test.go"
	if err := check.TestInPackage("encoding/gob", "TestGoLeanTypeIDGobTypeReview", fixture); err != nil {
		log.Fatal(err)
	}
}
