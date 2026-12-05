package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const dir = "difftest/reflect/type-method/"
	if err := check.TestInPackage("reflect", "TestGoLeanReviewTypeMethod",
		dir+"testdata/bridge_test.go", dir+"review/testdata/review_test.go"); err != nil {
		log.Fatal(err)
	}
}
