package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/go/doc/is-test/testdata/is_test_review_test.go"
	if err := check.TestInPackage("go/doc", "TestGoLeanDocIsTestReview", fixture); err != nil {
		log.Fatal(err)
	}
}
