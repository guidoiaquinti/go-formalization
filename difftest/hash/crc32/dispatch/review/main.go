package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/hash/crc32/dispatch/review/testdata/dispatch_test.go"
	for _, test := range []string{
		"TestGoLeanCRC32ColdUpdateControl",
		"TestGoLeanCRC32ColdPrivateControl",
		"TestGoLeanCRC32ColdChecksumControl",
	} {
		if err := check.TestInPackage("hash/crc32", test, fixture); err != nil {
			log.Fatal(err)
		}
	}
}
