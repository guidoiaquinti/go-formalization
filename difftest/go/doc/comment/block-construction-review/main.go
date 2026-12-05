package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/go/doc/comment/block-construction-review/testdata/block_test.go"
	if err := check.TestInPackage("go/doc/comment", "TestGoLeanDocBlockReview", fixture); err != nil {
		log.Fatal(err)
	}
}
