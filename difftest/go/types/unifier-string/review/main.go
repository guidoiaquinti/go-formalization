package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/go/types/unifier-string/review/testdata/order_test.go"
	if err := check.TestInPackage("go/types", "TestGoLeanUnifierStringReview", fixture); err != nil {
		log.Fatal(err)
	}
}
