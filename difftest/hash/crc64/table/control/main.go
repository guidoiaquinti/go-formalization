package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/hash/crc64/table/control/testdata/table_test.go"
	if err := check.TestInPackage("hash/crc64", "TestGoLeanCRC64TableControl", fixture); err != nil {
		log.Fatal(err)
	}
}
