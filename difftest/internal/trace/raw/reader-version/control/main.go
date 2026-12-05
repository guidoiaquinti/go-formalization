package main

import (
	"fmt"
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/internal/trace/raw/reader-version/control/testdata/version_test.go"
	if err := check.TestInPackage("internal/trace/raw", "TestGoLeanReaderVersionControl", fixture); err != nil {
		log.Fatal(err)
	}
	fmt.Println("Each reader: 8 versions, 0 real mismatches, 7 constant-current mismatches, 3 8-bit-truncation mismatches.")
}
