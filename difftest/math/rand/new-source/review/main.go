package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	if err := check.TestInPackage("math/rand", "TestGoLeanNewSourceReview", "difftest/math/rand/new-source/review/testdata/review_test.go", "difftest/math/rand/new-source/review/testdata/bridge_test.go"); err != nil {
		log.Fatal(err)
	}
}
