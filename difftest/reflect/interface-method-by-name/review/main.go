package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const dir = "difftest/reflect/interface-method-by-name/"
	if err := check.TestInPackage("reflect", "TestGoLeanReviewInterfaceMethodByName",
		dir+"testdata/bridge_by_name_test.go", dir+"review/testdata/review_test.go"); err != nil {
		log.Fatal(err)
	}
}
