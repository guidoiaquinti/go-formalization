package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/go/doc/comment/lexical-review/testdata/lexical_test.go"
	if err := check.TestInPackage("go/doc/comment", "TestGoLeanListLexicalReview", fixture); err != nil {
		log.Fatal(err)
	}
}
