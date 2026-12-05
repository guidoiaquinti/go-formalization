package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const dir = "difftest/reflect/type-bits/"
	if err := check.TestInPackage("reflect", "TestGoLeanRtypeBitsReview",
		dir+"testdata/bridge_test.go", dir+"review/testdata/type_bits_review_test.go"); err != nil {
		log.Fatal(err)
	}
}
