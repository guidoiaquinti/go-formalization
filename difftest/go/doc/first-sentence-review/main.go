package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/go/doc/first-sentence-review/testdata/sentence_test.go"
	if err := check.TestInPackage("go/doc", "TestGoLeanFirstSentenceReview", fixture); err != nil {
		log.Fatal(err)
	}
}
