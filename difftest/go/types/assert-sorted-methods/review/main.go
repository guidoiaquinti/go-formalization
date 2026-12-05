package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const file = "difftest/go/types/assert-sorted-methods/review/testdata/assert_sorted_methods_review_test.go"
	if err := check.TestInPackage("go/types", "TestGoLeanAssertSortedMethodsReview", file); err != nil {
		log.Fatal(err)
	}
}
