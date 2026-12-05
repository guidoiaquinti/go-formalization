package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/encoding/hex/dump/review-writeclose/testdata/review_test.go"
	if err := check.TestInPackage("encoding/hex", "TestGoLeanDumperWriteCloseReview", fixture); err != nil {
		log.Fatal(err)
	}
}
