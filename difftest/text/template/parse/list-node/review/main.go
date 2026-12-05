package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/text/template/parse/list-node/review/testdata/review_test.go"
	if err := check.TestInPackage("text/template/parse", "TestGoLeanListNodeReview", fixture); err != nil {
		log.Fatal(err)
	}
}
