package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const test = "difftest/go/types/func-string/review/testdata/review_test.go"
	if err := check.TestInPackage("go/types", "TestGoLeanReviewFuncString", test); err != nil {
		log.Fatal(err)
	}
}
