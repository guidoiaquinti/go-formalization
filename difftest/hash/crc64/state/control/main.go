package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/hash/crc64/state/control/testdata/state_test.go"
	if err := check.TestInPackage("hash/crc64", "TestGoLeanCRC64StateControl", fixture); err != nil {
		log.Fatal(err)
	}
}
