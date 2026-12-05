package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	if err := check.TestInPackage("go/build/constraint", "TestGoLeanReviewBuildDirectives",
		"difftest/go/build/constraint/directive-review/testdata/review_test.go"); err != nil {
		log.Fatal(err)
	}
}
