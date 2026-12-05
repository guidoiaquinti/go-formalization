package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/go/doc/read-package/review/testdata/review_test.go"
	if err := check.TestInPackage("go/doc", "TestGoLeanReadPackageReview", fixture); err != nil {
		log.Fatal(err)
	}
}
