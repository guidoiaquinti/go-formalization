package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/hash/adler32/update/review/testdata/update_test.go"
	if err := check.TestInPackage("hash/adler32", "TestGoLeanAdler32UpdateReview", fixture); err != nil {
		log.Fatal(err)
	}
}
