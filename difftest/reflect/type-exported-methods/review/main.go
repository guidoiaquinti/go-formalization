package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const dir = "difftest/reflect/type-exported-methods/"
	if err := check.TestInPackage("reflect", "TestGoLeanReviewTypeExportedMethods",
		dir+"testdata/bridge_test.go", dir+"review/testdata/review_test.go"); err != nil {
		log.Fatal(err)
	}
}
