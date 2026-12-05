package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/hash/fnv/marshal/review/testdata/marshal_test.go"
	if err := check.TestInPackage("hash/fnv", "TestGoLeanFNVMarshalReview", fixture); err != nil {
		log.Fatal(err)
	}
}
