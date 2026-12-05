package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const dir = "difftest/io/multi-reader-transfer/"
	if err := check.TestInPackage("io", "TestGoLeanMultiReaderTransferReview",
		dir+"testdata/export_test.go", dir+"review/testdata/export_test.go", dir+"review/testdata/transfer_test.go"); err != nil {
		log.Fatal(err)
	}
}
