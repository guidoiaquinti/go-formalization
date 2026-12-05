package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/text/template/parse/pipe-node/review/testdata/review_test.go"
	if err := check.TestInPackage("text/template/parse", "TestGoLeanPipeNodeReview", fixture); err != nil {
		log.Fatal(err)
	}
}
