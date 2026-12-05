package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const dir = "difftest/math/rand/int-range/review/testdata/"
	if err := check.TestInPackage("math/rand", "TestGoLeanIntRangeReview", dir+"export_test.go", dir+"int_range_test.go"); err != nil {
		log.Fatal(err)
	}
}
