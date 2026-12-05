package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const base = "difftest/reflect/fnv1/"
	if err := check.TestInPackage("reflect", "TestGoLeanFNV1Review",
		base+"review/testdata/review_test.go", base+"testdata/bridge_test.go"); err != nil {
		log.Fatal(err)
	}
}
