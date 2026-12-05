package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/encoding/gob/alloc-value/review/testdata/storage_test.go"
	if err := check.TestInPackage("encoding/gob", "TestGoLeanAllocValueReview", fixture); err != nil {
		log.Fatal(err)
	}
}
