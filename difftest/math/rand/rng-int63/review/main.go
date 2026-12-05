package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const base = "difftest/math/rand/rng-int63/review/testdata/"
	if err := check.TestInPackage("math/rand", "TestGoLeanSourceInt63Review",
		base+"bridge_test.go", base+"int63_review_test.go"); err != nil {
		log.Fatal(err)
	}
}
