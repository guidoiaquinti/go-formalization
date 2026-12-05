package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/hash/crc32/new-clone/review/testdata/new_clone_test.go"
	if err := check.TestInPackage("hash/crc32", "TestGoLeanCRC32NewCloneControl", fixture); err != nil {
		log.Fatal(err)
	}
}
