package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/io/pipe-endpoints-review/testdata/endpoints_test.go"
	const exports = "difftest/io/pipe-transfer/testdata/export_test.go"
	if err := check.TestInPackage("io", "TestGoLeanReviewPipeEndpoints", fixture, exports); err != nil {
		log.Fatal(err)
	}
}
