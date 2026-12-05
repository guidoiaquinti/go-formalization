package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/internal/stringslite/hasprefix/review/testdata/stringslite_test.go"
	if err := check.TestInPackage("internal/stringslite", "TestGoLeanStringsLiteReview", fixture); err != nil {
		log.Fatal(err)
	}
}
