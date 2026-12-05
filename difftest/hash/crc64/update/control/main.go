package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/hash/crc64/update/control/testdata/update_test.go"
	if err := check.TestInPackage("hash/crc64", "TestGoLeanCRC64UpdateControl", fixture); err != nil {
		log.Fatal(err)
	}
}
