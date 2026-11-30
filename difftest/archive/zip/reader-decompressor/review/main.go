package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/archive/zip/reader-decompressor/testdata/control_test.go"
	for _, name := range []string{"TestGoLeanReaderDecompressorReview", "TestGoLeanPackageDecompressorReview"} {
		if err := check.TestInPackage("archive/zip", name, fixture); err != nil {
			log.Fatal(err)
		}
	}
}
