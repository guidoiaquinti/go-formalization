package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/strconv/parse-integers/review/testdata/integers_test.go"
	if err := check.TestInPackage("strconv", "TestGoLeanReviewIntegers", fixture); err != nil {
		log.Fatal(err)
	}
}
