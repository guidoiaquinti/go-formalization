package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/archive/zip/data-offset/testdata/control_test.go"
	if err := check.TestInPackage("archive/zip", "TestGoLeanDataOffsetReview", fixture); err != nil {
		log.Fatal(err)
	}
}
