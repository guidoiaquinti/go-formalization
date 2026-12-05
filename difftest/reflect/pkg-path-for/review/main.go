package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const dir = "difftest/reflect/pkg-path-for/"
	if err := check.TestInPackage("reflect", "TestGoLeanReviewPkgPathFor",
		dir+"testdata/bridge_for_test.go",
		"difftest/reflect/type-pkg-path/testdata/bridge_test.go",
		dir+"review/testdata/review_test.go"); err != nil {
		log.Fatal(err)
	}
}
