package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const dir = "difftest/reflect/can-range-func/"
	if err := check.TestInPackage("reflect", "TestGoLeanCanRangeFuncReview",
		dir+"testdata/export_test.go", dir+"review/testdata/can_range_func_review_test.go"); err != nil {
		log.Fatal(err)
	}
}
