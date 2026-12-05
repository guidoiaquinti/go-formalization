package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/math/cmplx/tangent-helpers/review/testdata/helpers_test.go"
	if err := check.TestInPackage("math/cmplx", "TestGoLeanTangentIndependent", fixture); err != nil {
		log.Fatal(err)
	}
}
