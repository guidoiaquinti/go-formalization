package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/go/doc/read-file/review/testdata/review_test.go"
	if err := check.TestInPackage("go/doc", "TestGoLeanReadFileReview", fixture); err != nil {
		log.Fatal(err)
	}
}
