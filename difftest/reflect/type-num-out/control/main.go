package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const dir = "difftest/reflect/type-num-out/"
	if err := check.TestInPackage("reflect", "TestGoLeanNumOutReview",
		dir+"testdata/bridge_test.go", dir+"control/testdata/review_test.go"); err != nil {
		log.Fatal(err)
	}
}
