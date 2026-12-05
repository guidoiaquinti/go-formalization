package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/go/doc/comment/indent-review/testdata/indent_test.go"
	if err := check.TestInPackage("go/doc/comment", "TestGoLeanIndentReview", fixture); err != nil {
		log.Fatal(err)
	}
}
