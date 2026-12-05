package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	if err := check.TestInPackage("math/rand", "TestGoLeanV1AbsInt32Review",
		"difftest/math/rand/abs-int32/testdata/bridge_test.go",
		"difftest/math/rand/abs-int32/review/testdata/review_test.go"); err != nil {
		log.Fatal(err)
	}
}
