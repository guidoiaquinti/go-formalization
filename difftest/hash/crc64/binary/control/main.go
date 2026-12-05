package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/hash/crc64/binary/control/testdata/binary_test.go"
	if err := check.TestInPackage("hash/crc64", "TestGoLeanCRC64BinaryControl", fixture); err != nil {
		log.Fatal(err)
	}
}
