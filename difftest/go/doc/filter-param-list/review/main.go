package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/go/doc/filter-param-list/review/testdata/review_test.go"
	if err := check.TestInPackage("go/doc", "TestGoLeanFilterParamListReview", fixture); err != nil {
		log.Fatal(err)
	}
}
