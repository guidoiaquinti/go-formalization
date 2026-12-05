package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const directory = "difftest/hash/crc32/slicing-update/"
	if err := check.TestInPackage("hash/crc32", "TestGoLeanCRC32SlicingUpdateControl",
		directory+"testdata/update_test.go", directory+"control/testdata/update_test.go"); err != nil {
		log.Fatal(err)
	}
}
