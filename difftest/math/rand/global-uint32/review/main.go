package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixtures = "difftest/math/rand/global-uint32/testdata/"
	if err := check.TestInPackage("math/rand", "TestGoLeanReviewGlobalUint32",
		fixtures+"bridge_test.go", fixtures+"source_test.go", fixtures+"review_test.go"); err != nil {
		log.Fatal(err)
	}
}
