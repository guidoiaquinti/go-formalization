package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/go/doc/read-func/review/testdata/review_test.go"
	if err := check.TestInPackage("go/doc", "TestGoLeanReadFuncReview", fixture); err != nil {
		log.Fatal(err)
	}
}
