package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/go/doc/comment/lookup-review/testdata/lookup_test.go"
	if err := check.TestInPackage("go/doc/comment", "TestGoLeanLookupReview", fixture); err != nil {
		log.Fatal(err)
	}
}
