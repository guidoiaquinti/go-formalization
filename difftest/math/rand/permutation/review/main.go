package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/math/rand/permutation/review/testdata/permutation_test.go"
	if err := check.TestInPackage("math/rand", "TestGoLeanPermutationReview", "difftest/math/rand/permutation/review/testdata/export_test.go", fixture); err != nil {
		log.Fatal(err)
	}
}
