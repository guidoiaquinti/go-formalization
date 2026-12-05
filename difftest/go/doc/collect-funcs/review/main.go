package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/go/doc/collect-funcs/review/testdata/review_test.go"
	if err := check.TestInPackage("go/doc", "TestGoLeanCollectFuncsReview", fixture); err != nil {
		log.Fatal(err)
	}
}
