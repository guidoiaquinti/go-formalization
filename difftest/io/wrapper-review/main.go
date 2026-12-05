package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const dir = "difftest/io/wrapper-review/testdata/"
	if err := check.TestInPackage("io", "TestGoLeanReviewWrappers", dir+"export_test.go", dir+"wrappers_test.go"); err != nil {
		log.Fatal(err)
	}
}
