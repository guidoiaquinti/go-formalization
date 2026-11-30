package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/archive/zip/open-raw/testdata/control_test.go"
	if err := check.TestInPackage("archive/zip", "TestGoLeanOpenRawReview", fixture); err != nil {
		log.Fatal(err)
	}
}
